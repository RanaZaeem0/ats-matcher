package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"ats-matcher/internal/analyzer"
	"ats-matcher/internal/model"
	"ats-matcher/internal/report"
	"ats-matcher/internal/strategy"
	"ats-matcher/internal/tokenizer"
)

// Handler is the Vercel Go Serverless Function entrypoint for /api/analyze.
func Handler(w http.ResponseWriter, r *http.Request) {
	setCORSHeaders(w)

	switch r.Method {
	case http.MethodOptions:
		w.WriteHeader(http.StatusNoContent)
		return
	case http.MethodGet:
		handleHealth(w)
		return
	case http.MethodPost:
		handleAnalyze(w, r)
		return
	default:
		writeError(w, http.StatusMethodNotAllowed, &model.AppError{
			Code:       "METHOD_NOT_ALLOWED",
			Message:    fmt.Sprintf("HTTP method %s is not supported", r.Method),
			Details:    "Use GET for health check or POST to analyze a resume.",
			StatusCode: http.StatusMethodNotAllowed,
		})
	}
}

func handleHealth(w http.ResponseWriter) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "ok",
		"service": "ats-matcher",
		"roles":   model.ValidRoles(),
		"rules": []string{
			"keyword_density",
			"skill_gap",
			"action_verbs_impact",
			"format_structure",
		},
		"maxPayloadBytes": model.MaxPayloadBytes,
		"minWordCount":    model.MinWordCount,
	})
}

func handleAnalyze(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	req, appErr := parseAndValidateRequest(w, r)
	if appErr != nil {
		writeError(w, appErr.StatusCode, appErr)
		return
	}

	strat, err := strategy.GetStrategy(req.Role)
	if err != nil {
		writeError(w, http.StatusBadRequest, model.NewBadRequestError(
			"INVALID_ROLE",
			"Unsupported target role profile.",
			fmt.Sprintf("Supported roles: %v", model.ValidRoles()),
			err,
		))
		return
	}

	resumeDoc := tokenizer.Parse(req.ResumeText)
	if resumeDoc.WordCount < model.MinWordCount {
		writeError(w, http.StatusBadRequest, model.NewBadRequestError(
			"RESUME_TOO_SHORT",
			fmt.Sprintf("Resume must contain at least %d meaningful words.", model.MinWordCount),
			fmt.Sprintf("Received %d word(s).", resumeDoc.WordCount),
			model.ErrMinWordCount,
		))
		return
	}

	jdDoc := tokenizer.Parse(req.JobDescription)
	if jdDoc.WordCount < model.MinWordCount {
		writeError(w, http.StatusBadRequest, model.NewBadRequestError(
			"JD_TOO_SHORT",
			fmt.Sprintf("Job description must contain at least %d meaningful words.", model.MinWordCount),
			fmt.Sprintf("Received %d word(s).", jdDoc.WordCount),
			model.ErrMinWordCount,
		))
		return
	}

	pipeline := analyzer.NewDefaultPipeline()
	results, err := pipeline.RunAll(r.Context(), resumeDoc, jdDoc)
	if err != nil {
		writeError(w, http.StatusInternalServerError, &model.AppError{
			Code:       "PIPELINE_FAILURE",
			Message:    "Failed to execute ATS analysis pipeline.",
			Details:    err.Error(),
			StatusCode: http.StatusInternalServerError,
			Err:        err,
		})
		return
	}

	elapsedMs := time.Since(start).Milliseconds()
	atsReport, err := report.NewATSReportBuilder(req.Role).
		WithRuleResults(results).
		WithWeightedScore(strat).
		WithMissingKeywords().
		WithActionChecklist().
		WithProcessingTime(elapsedMs).
		Build()
	if err != nil {
		writeError(w, http.StatusInternalServerError, &model.AppError{
			Code:       "REPORT_BUILD_FAILURE",
			Message:    "Failed to assemble ATS report.",
			Details:    err.Error(),
			StatusCode: http.StatusInternalServerError,
			Err:        err,
		})
		return
	}

	writeJSON(w, http.StatusOK, atsReport)
}

func parseAndValidateRequest(w http.ResponseWriter, r *http.Request) (model.AnalyzeRequest, *model.AppError) {
	if r.Body == nil {
		return model.AnalyzeRequest{}, model.NewBadRequestError(
			"EMPTY_BODY",
			"Request body cannot be empty.",
			"Send a JSON payload with resumeText, jobDescription, and role.",
			model.ErrInvalidJSON,
		)
	}

	limited := http.MaxBytesReader(w, r.Body, model.MaxPayloadBytes)
	defer limited.Close()

	bodyBytes, err := io.ReadAll(limited)
	if err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			return model.AnalyzeRequest{}, model.NewBadRequestError(
				"PAYLOAD_TOO_LARGE",
				fmt.Sprintf("Request payload exceeds maximum limit of %d KB.", model.MaxPayloadBytes/1024),
				"Shorten the resume or job description text and try again.",
				model.ErrPayloadTooLarge,
			)
		}
		return model.AnalyzeRequest{}, model.NewBadRequestError(
			"READ_ERROR",
			"Unable to read request body.",
			err.Error(),
			err,
		)
	}

	if len(strings.TrimSpace(string(bodyBytes))) == 0 {
		return model.AnalyzeRequest{}, model.NewBadRequestError(
			"EMPTY_BODY",
			"Request body cannot be empty.",
			"Send a JSON payload with resumeText, jobDescription, and role.",
			model.ErrInvalidJSON,
		)
	}

	var req model.AnalyzeRequest
	if err := json.Unmarshal(bodyBytes, &req); err != nil {
		return model.AnalyzeRequest{}, model.NewBadRequestError(
			"INVALID_JSON",
			"Malformed JSON payload.",
			err.Error(),
			model.ErrInvalidJSON,
		)
	}

	if strings.TrimSpace(req.ResumeText) == "" {
		return model.AnalyzeRequest{}, model.NewBadRequestError(
			"EMPTY_RESUME",
			"Resume text is required.",
			"Paste your resume text before running analysis.",
			model.ErrEmptyResume,
		)
	}

	if strings.TrimSpace(req.JobDescription) == "" {
		return model.AnalyzeRequest{}, model.NewBadRequestError(
			"EMPTY_JOB_DESCRIPTION",
			"Job description text is required.",
			"Paste the target job description before running analysis.",
			model.ErrEmptyJobDescription,
		)
	}

	if strings.TrimSpace(string(req.Role)) == "" || !model.IsValidRole(req.Role) {
		return model.AnalyzeRequest{}, model.NewBadRequestError(
			"INVALID_ROLE",
			"A valid target role profile is required.",
			fmt.Sprintf("Supported roles: %v", model.ValidRoles()),
			model.ErrInvalidRole,
		)
	}

	return req, nil
}

func setCORSHeaders(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
}

func writeError(w http.ResponseWriter, status int, appErr *model.AppError) {
	writeJSON(w, status, map[string]any{
		"error": appErr,
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

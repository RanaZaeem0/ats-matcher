package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"ats-matcher/pkg/analysis"
	"ats-matcher/pkg/model"
	"ats-matcher/pkg/tokenizer"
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
	req, appErr := parseAndValidateRequest(w, r)
	if appErr != nil {
		writeError(w, appErr.StatusCode, appErr)
		return
	}

	atsReport, err := analysis.AnalyzeText(r.Context(), req.Role, req.ResumeText, req.JobDescription)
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

	writeJSON(w, http.StatusOK, atsReport)
}

// readJSONBody enforces the payload limit and decodes the body into out.
func readJSONBody(w http.ResponseWriter, r *http.Request, out any) *model.AppError {
	if r.Body == nil {
		return model.NewBadRequestError(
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
			return model.NewBadRequestError(
				"PAYLOAD_TOO_LARGE",
				fmt.Sprintf("Request payload exceeds maximum limit of %d KB.", model.MaxPayloadBytes/1024),
				"Shorten the resume or job description text and try again.",
				model.ErrPayloadTooLarge,
			)
		}
		return model.NewBadRequestError(
			"READ_ERROR",
			"Unable to read request body.",
			err.Error(),
			err,
		)
	}

	if len(strings.TrimSpace(string(bodyBytes))) == 0 {
		return model.NewBadRequestError(
			"EMPTY_BODY",
			"Request body cannot be empty.",
			"Send a JSON payload with resumeText, jobDescription, and role.",
			model.ErrInvalidJSON,
		)
	}

	if err := json.Unmarshal(bodyBytes, out); err != nil {
		return model.NewBadRequestError(
			"INVALID_JSON",
			"Malformed JSON payload.",
			err.Error(),
			model.ErrInvalidJSON,
		)
	}
	return nil
}

// validateAnalysisInputs checks the shared resume/JD/role constraints.
func validateAnalysisInputs(resumeText, jobDescription string, role model.RoleProfile) *model.AppError {
	if strings.TrimSpace(resumeText) == "" {
		return model.NewBadRequestError(
			"EMPTY_RESUME",
			"Resume text is required.",
			"Paste your resume text before running analysis.",
			model.ErrEmptyResume,
		)
	}

	if strings.TrimSpace(jobDescription) == "" {
		return model.NewBadRequestError(
			"EMPTY_JOB_DESCRIPTION",
			"Job description text is required.",
			"Paste the target job description before running analysis.",
			model.ErrEmptyJobDescription,
		)
	}

	if strings.TrimSpace(string(role)) == "" || !model.IsValidRole(role) {
		return model.NewBadRequestError(
			"INVALID_ROLE",
			"A valid target role profile is required.",
			fmt.Sprintf("Supported roles: %v", model.ValidRoles()),
			model.ErrInvalidRole,
		)
	}

	resumeDoc := tokenizer.Parse(resumeText)
	if resumeDoc.WordCount < model.MinWordCount {
		return model.NewBadRequestError(
			"RESUME_TOO_SHORT",
			fmt.Sprintf("Resume must contain at least %d meaningful words.", model.MinWordCount),
			fmt.Sprintf("Received %d word(s).", resumeDoc.WordCount),
			model.ErrMinWordCount,
		)
	}

	if jdDoc := tokenizer.Parse(jobDescription); jdDoc.WordCount < model.MinWordCount {
		return model.NewBadRequestError(
			"JD_TOO_SHORT",
			fmt.Sprintf("Job description must contain at least %d meaningful words.", model.MinWordCount),
			fmt.Sprintf("Received %d word(s).", jdDoc.WordCount),
			model.ErrMinWordCount,
		)
	}

	return nil
}

func parseAndValidateRequest(w http.ResponseWriter, r *http.Request) (model.AnalyzeRequest, *model.AppError) {
	var req model.AnalyzeRequest
	if appErr := readJSONBody(w, r, &req); appErr != nil {
		return model.AnalyzeRequest{}, appErr
	}
	if appErr := validateAnalysisInputs(req.ResumeText, req.JobDescription, req.Role); appErr != nil {
		return model.AnalyzeRequest{}, appErr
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

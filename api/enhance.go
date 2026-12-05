package handler

import (
	"errors"
	"fmt"
	"net/http"

	"ats-matcher/pkg/llm"
	"ats-matcher/pkg/model"
	"ats-matcher/pkg/optimizer"
)

// EnhanceHandler is the Vercel Go Serverless Function entrypoint for /api/enhance.
// It scores the resume, then rewrites it against the job description until the ATS
// score improves or the target is reached.
func EnhanceHandler(w http.ResponseWriter, r *http.Request) {
	setCORSHeaders(w)

	switch r.Method {
	case http.MethodOptions:
		w.WriteHeader(http.StatusNoContent)
		return
	case http.MethodGet:
		client := llm.NewClientFromEnv()
		writeJSON(w, http.StatusOK, map[string]any{
			"status":        "ok",
			"service":       "ats-matcher-enhancer",
			"provider":      client.ProviderName(),
			"model":         client.Model(),
			"configured":    client.Configured(),
			"endpoint":      "POST /api/enhance",
			"defaultTarget": optimizer.DefaultTargetScore,
			"maxIterations": optimizer.DefaultMaxIterations,
		})
		return
	case http.MethodPost:
		handleEnhance(w, r)
		return
	default:
		writeError(w, http.StatusMethodNotAllowed, &model.AppError{
			Code:       "METHOD_NOT_ALLOWED",
			Message:    fmt.Sprintf("HTTP method %s is not supported", r.Method),
			Details:    "Use GET for health check or POST to enhance a resume.",
			StatusCode: http.StatusMethodNotAllowed,
		})
	}
}

func handleEnhance(w http.ResponseWriter, r *http.Request) {
	var req model.EnhanceRequest
	if appErr := readJSONBody(w, r, &req); appErr != nil {
		writeError(w, appErr.StatusCode, appErr)
		return
	}
	if appErr := validateAnalysisInputs(req.ResumeText, req.JobDescription, req.Role); appErr != nil {
		writeError(w, appErr.StatusCode, appErr)
		return
	}

	client := llm.NewClientFromEnv()
	if !client.Configured() {
		writeError(w, http.StatusServiceUnavailable, &model.AppError{
			Code:       "LLM_NOT_CONFIGURED",
			Message:    "Resume rewriting is not configured.",
			Details:    "Set COMMAND_CODE_API_KEY in the environment (.env locally, project env on Vercel).",
			StatusCode: http.StatusServiceUnavailable,
			Err:        llm.ErrNotConfigured,
		})
		return
	}

	report, err := optimizer.New(client).Enhance(r.Context(), req)
	if err != nil {
		status := http.StatusBadGateway
		code := "ENHANCE_FAILED"
		var apiErr *llm.APIError
		if errors.As(err, &apiErr) {
			switch apiErr.Status {
			case http.StatusUnauthorized:
				status, code = http.StatusServiceUnavailable, "LLM_AUTH_FAILED"
			case http.StatusTooManyRequests:
				status, code = http.StatusTooManyRequests, "LLM_RATE_LIMITED"
			case http.StatusForbidden:
				status, code = http.StatusForbidden, "LLM_FORBIDDEN"
			}
		}
		writeError(w, status, &model.AppError{
			Code:       code,
			Message:    "Failed to rewrite the resume.",
			Details:    err.Error(),
			StatusCode: status,
			Err:        err,
		})
		return
	}

	writeJSON(w, http.StatusOK, report)
}

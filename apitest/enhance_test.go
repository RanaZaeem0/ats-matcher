package apitest

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	handler "ats-matcher/api"
)

func TestEnhanceHandler_Health(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/enhance", nil)
	rec := httptest.NewRecorder()
	handler.EnhanceHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"status":"ok"`) {
		t.Fatalf("unexpected body: %s", rec.Body.String())
	}
}

func TestEnhanceHandler_Validation(t *testing.T) {
	cases := []struct {
		name     string
		body     string
		wantCode string
	}{
		{"empty body", "", "EMPTY_BODY"},
		{"bad json", "{not-json", "INVALID_JSON"},
		{"empty resume", `{"resumeText":"   ","jobDescription":"go kubernetes engineer role","role":"SoftwareEngineering"}`, "EMPTY_RESUME"},
		{"empty jd", `{"resumeText":"go kubernetes engineer experience summary","jobDescription":"","role":"SoftwareEngineering"}`, "EMPTY_JOB_DESCRIPTION"},
		{"invalid role", `{"resumeText":"go kubernetes engineer experience summary","jobDescription":"go kubernetes engineer role","role":"Unknown"}`, "INVALID_ROLE"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/enhance", strings.NewReader(tc.body))
			rec := httptest.NewRecorder()
			handler.EnhanceHandler(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400; body=%s", rec.Code, rec.Body.String())
			}
			if !strings.Contains(rec.Body.String(), tc.wantCode) {
				t.Fatalf("expected error code %s in body: %s", tc.wantCode, rec.Body.String())
			}
		})
	}
}

func TestEnhanceHandler_NotConfigured(t *testing.T) {
	t.Setenv("GEMINI_API_KEY", "")
	t.Setenv("GOOGLE_API_KEY", "")

	body := `{"resumeText":"Go kubernetes backend engineer with docker experience and rest apis","jobDescription":"Looking for a Backend Engineer skilled in Go, Kubernetes, Docker","role":"SoftwareEngineering"}`
	req := httptest.NewRequest(http.MethodPost, "/api/enhance", strings.NewReader(body))
	rec := httptest.NewRecorder()
	handler.EnhanceHandler(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503; body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "LLM_NOT_CONFIGURED") {
		t.Fatalf("expected LLM_NOT_CONFIGURED in body: %s", rec.Body.String())
	}
}

func TestEnhanceHandler_MethodNotAllowed(t *testing.T) {
	req := httptest.NewRequest(http.MethodPut, "/api/enhance", strings.NewReader("{}"))
	rec := httptest.NewRecorder()
	handler.EnhanceHandler(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rec.Code)
	}
}

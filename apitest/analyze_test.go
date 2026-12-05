package apitest

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	handler "ats-matcher/api"
	"ats-matcher/pkg/model"
)

func TestHandler_HealthAndAnalyzeValidation(t *testing.T) {
	t.Run("GET health check", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/analyze", nil)
		rec := httptest.NewRecorder()
		handler.Handler(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if !strings.Contains(rec.Body.String(), `"status":"ok"`) {
			t.Fatalf("unexpected body: %s", rec.Body.String())
		}
	})

	t.Run("POST valid analysis", func(t *testing.T) {
		payload := model.AnalyzeRequest{
			ResumeText: `dev@example.com | https://github.com/dev
Summary
Experienced Go and Kubernetes backend engineer building scalable REST APIs.
Experience
- Architected distributed Go services handling 5000 rps and reduced p99 latency by 40%.
- Automated Docker and CI/CD pipelines on AWS.
Skills
Go, Kubernetes, Docker, PostgreSQL, AWS, REST
Education
B.S. Computer Science`,
			JobDescription: "Looking for a Backend Engineer skilled in Go, Kubernetes, Docker, PostgreSQL, AWS, and REST microservices.",
			Role:           model.RoleSoftwareEngineering,
		}
		body, _ := json.Marshal(payload)
		req := httptest.NewRequest(http.MethodPost, "/api/analyze", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.Handler(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200; body=%s", rec.Code, rec.Body.String())
		}
		var rep model.ATSReport
		if err := json.Unmarshal(rec.Body.Bytes(), &rep); err != nil {
			t.Fatalf("failed to decode ATSReport: %v", err)
		}
		if rep.OverallScore <= 0 || len(rep.RuleResults) != 4 {
			t.Fatalf("unexpected report: score=%.1f rules=%d", rep.OverallScore, len(rep.RuleResults))
		}
	})

	t.Run("POST invalid inputs return 400", func(t *testing.T) {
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
			{"too short resume", `{"resumeText":"Go dev","jobDescription":"Looking for Go Kubernetes backend engineer","role":"SoftwareEngineering"}`, "RESUME_TOO_SHORT"},
			{"oversized payload", `{"resumeText":"` + strings.Repeat("golang ", 9000) + `","jobDescription":"go engineer needed","role":"SoftwareEngineering"}`, "PAYLOAD_TOO_LARGE"},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				req := httptest.NewRequest(http.MethodPost, "/api/analyze", strings.NewReader(tc.body))
				rec := httptest.NewRecorder()
				handler.Handler(rec, req)

				if rec.Code != http.StatusBadRequest {
					t.Fatalf("status = %d, want 400; body=%s", rec.Code, rec.Body.String())
				}
				if !strings.Contains(rec.Body.String(), tc.wantCode) {
					t.Fatalf("expected error code %s in body: %s", tc.wantCode, rec.Body.String())
				}
			})
		}
	})
}

package analyzer

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"ats-matcher/internal/model"
	"ats-matcher/internal/tokenizer"
)

func TestKeywordRule_TableDriven(t *testing.T) {
	rule := NewKeywordRule()

	tests := []struct {
		name         string
		resume       string
		jd           string
		minScore     float64
		maxScore     float64
		wantMatched  bool
		wantWarnings bool
	}{
		{
			name:        "empty resume and jd",
			resume:      "",
			jd:          "",
			minScore:    0,
			maxScore:    0,
			wantMatched: false,
		},
		{
			name:        "exact and fuzzy matches",
			resume:      "Engineered scalable microservices with Kubernetes, PostgreSQL databases, and distributed caching pipelines.",
			jd:          "Seeking engineer experienced in microservice architecture, kubernetes, postgresql database, and caching pipeline.",
			minScore:    60,
			maxScore:    100,
			wantMatched: true,
		},
		{
			name:        "special characters c++ c# node.js preserved",
			resume:      "Developed low-latency engineering engines in C++, backend services in C# and Node.js with CI/CD automation background.",
			jd:          "Looking for C++, C#, Node.js, and CI/CD engineering background.",
			minScore:    90,
			maxScore:    100,
			wantMatched: true,
		},
		{
			name:         "duplicate keyword stuffing penalty",
			resume:       "kubernetes kubernetes kubernetes kubernetes kubernetes kubernetes kubernetes kubernetes kubernetes kubernetes kubernetes kubernetes kubernetes kubernetes kubernetes kubernetes kubernetes kubernetes kubernetes kubernetes kubernetes kubernetes kubernetes kubernetes kubernetes kubernetes kubernetes kubernetes kubernetes kubernetes kubernetes",
			jd:           "kubernetes docker",
			minScore:     0,
			maxScore:     90,
			wantMatched:  true,
			wantWarnings: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resDoc := tokenizer.Parse(tc.resume)
			jdDoc := tokenizer.Parse(tc.jd)
			got, err := rule.Analyze(context.Background(), resDoc, jdDoc)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.Score < tc.minScore || got.Score > tc.maxScore {
				t.Fatalf("score %.2f outside expected range [%.2f, %.2f]", got.Score, tc.minScore, tc.maxScore)
			}
			if tc.wantMatched && len(got.Matched) == 0 {
				t.Fatalf("expected matched keywords, got none")
			}
			if tc.wantWarnings && len(got.Warnings) == 0 {
				t.Fatalf("expected warnings, got none")
			}
		})
	}
}

func TestSkillGapRule_TableDriven(t *testing.T) {
	rule := NewSkillGapRule()

	tests := []struct {
		name        string
		resume      string
		jd          string
		wantMissing []string
		minScore    float64
		maxScore    float64
	}{
		{
			name:        "alias matching golang k8s postgres",
			resume:      "Built REST APIs in Golang deployed on k8s with Postgres and Docker.",
			jd:          "Must know Go, Kubernetes, PostgreSQL, Docker, and REST.",
			wantMissing: nil,
			minScore:    99,
			maxScore:    100,
		},
		{
			name:        "missing skills detected",
			resume:      "Developed React and TypeScript dashboards.",
			jd:          "Requires React, TypeScript, Go, AWS, and Terraform.",
			wantMissing: []string{"AWS", "Go", "Terraform"},
			minScore:    35,
			maxScore:    45,
		},
		{
			name:        "no catalogued skills in jd fallback",
			resume:      "Go Python Docker",
			jd:          "Collaborate closely with stakeholders on strategic priorities.",
			wantMissing: nil,
			minScore:    75,
			maxScore:    75,
		},
		{
			name:        "word boundary prevents false positive go in google",
			resume:      "Used Google Workspace and Figma for design.",
			jd:          "Requires Go programming.",
			wantMissing: []string{"Go"},
			minScore:    0,
			maxScore:    10,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resDoc := tokenizer.Parse(tc.resume)
			jdDoc := tokenizer.Parse(tc.jd)
			got, err := rule.Analyze(context.Background(), resDoc, jdDoc)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.Score < tc.minScore || got.Score > tc.maxScore {
				t.Fatalf("score %.2f outside [%.2f, %.2f] (matched=%v missing=%v)", got.Score, tc.minScore, tc.maxScore, got.Matched, got.Missing)
			}
			if len(got.Missing) != len(tc.wantMissing) {
				t.Fatalf("missing skills = %v, want %v", got.Missing, tc.wantMissing)
			}
			for i := range tc.wantMissing {
				if got.Missing[i] != tc.wantMissing[i] {
					t.Fatalf("missing[%d] = %q, want %q", i, got.Missing[i], tc.wantMissing[i])
				}
			}
		})
	}
}

func TestActionVerbRule_TableDriven(t *testing.T) {
	rule := NewActionVerbRule()

	tests := []struct {
		name         string
		resume       string
		minScore     float64
		maxScore     float64
		wantWarnings bool
	}{
		{
			name:         "empty resume",
			resume:       "",
			minScore:     0,
			maxScore:     0,
			wantWarnings: true,
		},
		{
			name: "strong quantified bullets",
			resume: `- Architected distributed Go ingestion pipeline reducing p99 latency by 42%.
- Automated CI/CD workflows saving $85k annually across 120 engineers.
- Spearheaded PostgreSQL sharding supporting 15000 rps at 99.9% uptime.`,
			minScore:     85,
			maxScore:     100,
			wantWarnings: false,
		},
		{
			name: "weak passive bullets flagged",
			resume: `- Responsible for managing backend server deployments.
- Worked on frontend bug fixes and assisted with releases.
- Duties included attending sprint meetings.`,
			minScore:     0,
			maxScore:     30,
			wantWarnings: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resDoc := tokenizer.Parse(tc.resume)
			got, err := rule.Analyze(context.Background(), resDoc, tokenizer.Document{})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.Score < tc.minScore || got.Score > tc.maxScore {
				t.Fatalf("score %.2f outside [%.2f, %.2f]", got.Score, tc.minScore, tc.maxScore)
			}
			if tc.wantWarnings && len(got.Warnings) == 0 {
				t.Fatalf("expected weak bullet warnings, got none")
			}
			if !tc.wantWarnings && len(got.Warnings) > 0 {
				t.Fatalf("unexpected warnings: %v", got.Warnings)
			}
		})
	}
}

func TestFormatRule_TableDriven(t *testing.T) {
	rule := NewFormatRule()

	wellFormatted := `Alex Rivera
alex.rivera@example.com | (555) 123-4567 | https://github.com/arivera

Summary
Senior backend engineer building resilient Go and Kubernetes platforms.

Experience
- Architected microservice gateways handling 20k requests per second.
- Reduced database query latency by 45% through composite indexing.
- Mentored 6 engineers across three product squads.

Skills
Go, Kubernetes, PostgreSQL, Docker, AWS, Terraform, CI/CD

Education
B.S. in Computer Science, State University`

	// Pad to >= 180 words for optimal length check.
	longEnough := wellFormatted + "\n- " + "Delivered fault tolerant distributed systems, observability dashboards, automated integration suites, cloud cost optimization initiatives, API security hardening, and cross-functional technical design reviews across global production environments over five consecutive quarters while maintaining strict service level agreements and mentoring junior developers through architecture onboarding."

	tests := []struct {
		name     string
		resume   string
		minScore float64
		maxScore float64
	}{
		{
			name:     "empty resume",
			resume:   "",
			minScore: 0,
			maxScore: 0,
		},
		{
			name:     "missing sections and contact info",
			resume:   "I am a software developer who writes code every day for applications.",
			minScore: 0,
			maxScore: 30,
		},
		{
			name:     "complete ats friendly structure",
			resume:   longEnough,
			minScore: 80,
			maxScore: 100,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resDoc := tokenizer.Parse(tc.resume)
			got, err := rule.Analyze(context.Background(), resDoc, tokenizer.Document{})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.Score < tc.minScore || got.Score > tc.maxScore {
				t.Fatalf("score %.2f outside [%.2f, %.2f] (warnings=%v)", got.Score, tc.minScore, tc.maxScore, got.Warnings)
			}
		})
	}
}

// stubAnalyzer aids deterministic testing of partial failures, panics, and timeouts.
type stubAnalyzer struct {
	name  string
	delay time.Duration
	score float64
	err   error
	panic bool
}

func (s stubAnalyzer) Name() string { return s.name }

func (s stubAnalyzer) Analyze(ctx context.Context, _, _ tokenizer.Document) (model.RuleResult, error) {
	if s.panic {
		panic("simulated plugin crash")
	}
	if s.delay > 0 {
		select {
		case <-time.After(s.delay):
		case <-ctx.Done():
			return model.RuleResult{RuleName: s.name}, ctx.Err()
		}
	}
	if s.err != nil {
		return model.RuleResult{RuleName: s.name, Category: model.CategoryKeywords}, s.err
	}
	return model.RuleResult{
		RuleName: s.name,
		Category: model.CategoryKeywords,
		Score:    s.score,
	}, nil
}

func TestConcurrentPipeline_PartialFailureAndPanicRecovery(t *testing.T) {
	pipeline := NewConcurrentPipeline(
		200*time.Millisecond,
		stubAnalyzer{name: "ok_rule", score: 88},
		stubAnalyzer{name: "error_rule", err: errors.New("boom")},
		stubAnalyzer{name: "panic_rule", panic: true},
		stubAnalyzer{name: "slow_rule", delay: 2 * time.Second, score: 50},
	)

	results, err := pipeline.RunAll(context.Background(), tokenizer.Parse("go docker"), tokenizer.Parse("go docker"))
	if err != nil {
		t.Fatalf("expected partial success without top-level error, got %v", err)
	}
	if len(results) != 4 {
		t.Fatalf("expected 4 results, got %d", len(results))
	}
	if results[0].Score != 88 || results[0].Error != "" {
		t.Fatalf("expected ok_rule to succeed with 88, got %+v", results[0])
	}
	if results[1].Error == "" {
		t.Fatalf("expected error_rule to record error")
	}
	if results[2].Error == "" {
		t.Fatalf("expected panic_rule to recover and record error")
	}
	if results[3].Error == "" {
		t.Fatalf("expected slow_rule to time out and record error")
	}
}

func TestConcurrentPipeline_RaceStress(t *testing.T) {
	pipeline := NewDefaultPipeline()
	resume := tokenizer.Parse(`
		jane.doe@example.com | https://github.com/janedoe
		Summary
		Software Engineer experienced in Go, Kubernetes, Docker, PostgreSQL, React, TypeScript, and CI/CD.
		Experience
		- Architected Go microservices handling 10k requests per second with 99.9% uptime.
		- Automated CI/CD pipelines using GitHub Actions reducing deploy time by 50%.
		- Optimized PostgreSQL queries lowering p95 latency by 35%.
		Skills
		Go, TypeScript, React, Docker, Kubernetes, PostgreSQL, AWS, Terraform
		Education
		B.S. Computer Science
	`)
	jd := tokenizer.Parse(`
		Seeking a Software Engineer proficient in Go, Kubernetes, Docker, PostgreSQL, AWS, and CI/CD.
		Must design scalable microservices, automated tests, and low-latency APIs.
	`)

	const workers = 32
	var wg sync.WaitGroup
	errCh := make(chan error, workers)

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			results, err := pipeline.RunAll(context.Background(), resume, jd)
			if err != nil {
				errCh <- fmt.Errorf("worker %d failed: %w", id, err)
				return
			}
			if len(results) != 4 {
				errCh <- fmt.Errorf("worker %d got %d results, want 4", id, len(results))
			}
		}(i)
	}

	wg.Wait()
	close(errCh)

	for err := range errCh {
		t.Fatal(err)
	}
}

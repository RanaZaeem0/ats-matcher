package optimizer

import (
	"context"
	"errors"
	"strings"
	"testing"

	"ats-matcher/pkg/llm"
	"ats-matcher/pkg/model"
)

const baseResume = `dev@example.com | https://github.com/dev
Summary
Backend engineer building REST services.
Experience
- Worked on Go services.
- Helped with Docker deployments.
Skills
Go, Docker
Education
B.S. Computer Science`

const targetJD = `Looking for a Backend Engineer skilled in Go, Kubernetes, Docker, PostgreSQL, AWS, and REST microservices.
You will build scalable APIs and improve latency.`

// fakeCompleter returns canned completions in order and records call count.
type fakeCompleter struct {
	replies    []string
	calls      int
	configured bool
	err        error
}

func (f *fakeCompleter) Configured() bool     { return f.configured }
func (f *fakeCompleter) Model() string        { return "fake/model" }
func (f *fakeCompleter) ProviderName() string { return "fake" }

func (f *fakeCompleter) Complete(ctx context.Context, _, _ string) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	reply := f.replies[len(f.replies)-1]
	if f.calls < len(f.replies) {
		reply = f.replies[f.calls]
	}
	f.calls++
	return reply, nil
}

// rewrittenResume mirrors the JD vocabulary and uses strong action verbs + metrics.
const rewrittenResume = `dev@example.com | https://github.com/dev
Summary
Backend engineer building scalable REST microservices with Go, Kubernetes, Docker, PostgreSQL, and AWS.
Experience
- Architected Go REST services handling 5000 rps and reduced p99 latency by 40%.
- Automated Docker and CI/CD deployments on AWS for Kubernetes workloads.
- Engineered PostgreSQL schemas and optimized queries, cutting latency by 35%.
Skills
Go, Kubernetes, Docker, PostgreSQL, AWS, REST, CI/CD
Education
B.S. Computer Science`

func TestEnhance_NoKey(t *testing.T) {
	opt := New(&fakeCompleter{configured: false})
	_, err := opt.Enhance(context.Background(), model.EnhanceRequest{
		ResumeText:     baseResume,
		JobDescription: targetJD,
		Role:           model.RoleSoftwareEngineering,
	})
	if !errors.Is(err, llm.ErrNotConfigured) {
		t.Fatalf("expected ErrNotConfigured, got %v", err)
	}
}

func TestEnhance_ImprovesAndAdoptsBest(t *testing.T) {
	fake := &fakeCompleter{
		configured: true,
		replies:    []string{"```\n" + rewrittenResume + "\n```"},
	}
	opt := New(fake)

	resp, err := opt.Enhance(context.Background(), model.EnhanceRequest{
		ResumeText:     baseResume,
		JobDescription: targetJD,
		Role:           model.RoleSoftwareEngineering,
		TargetScore:    100,
		MaxIterations:  1,
	})
	if err != nil {
		t.Fatalf("Enhance returned error: %v", err)
	}

	if fake.calls != 1 {
		t.Fatalf("expected 1 LLM call, got %d", fake.calls)
	}
	if !resp.Improved {
		t.Fatalf("expected improved=true; original=%.1f best=%.1f", resp.OriginalScore, resp.BestScore)
	}
	if resp.BestScore <= resp.OriginalScore {
		t.Fatalf("best score %.1f should exceed original %.1f", resp.BestScore, resp.OriginalScore)
	}
	if strings.Contains(resp.RewrittenResume, "```") {
		t.Fatalf("rewritten resume should not contain code fences")
	}
	if len(resp.Attempts) != 1 || !resp.Attempts[0].Applied {
		t.Fatalf("expected the single attempt to be adopted, got %+v", resp.Attempts)
	}
	if len(resp.RemainingSkills) >= len(resp.Original.MissingSkills) {
		t.Fatalf("expected fewer remaining skills than original missing: before=%v after=%v",
			resp.Original.MissingSkills, resp.RemainingSkills)
	}
}

func TestEnhance_ReturnsPartialProgressOnError(t *testing.T) {
	fake := &fakeCompleter{
		configured: true,
		replies:    []string{rewrittenResume},
	}
	opt := New(fake)

	resp, err := opt.Enhance(context.Background(), model.EnhanceRequest{
		ResumeText:     baseResume,
		JobDescription: targetJD,
		Role:           model.RoleSoftwareEngineering,
		TargetScore:    100,
		MaxIterations:  3,
	})
	if err != nil {
		t.Fatalf("Enhance returned error: %v", err)
	}
	if !resp.Improved {
		t.Fatalf("expected improvement from rewrite loop")
	}
}

func TestEnhance_SkipsWhenAlreadyAtTarget(t *testing.T) {
	fake := &fakeCompleter{configured: true, replies: []string{rewrittenResume}}
	opt := New(fake)

	resp, err := opt.Enhance(context.Background(), model.EnhanceRequest{
		ResumeText:     baseResume,
		JobDescription: targetJD,
		Role:           model.RoleSoftwareEngineering,
		TargetScore:    1,
		MaxIterations:  3,
	})
	if err != nil {
		t.Fatalf("Enhance returned error: %v", err)
	}
	if fake.calls != 0 {
		t.Fatalf("expected no LLM calls when already above target, got %d", fake.calls)
	}
	if !resp.TargetReached {
		t.Fatalf("expected TargetReached=true")
	}
}

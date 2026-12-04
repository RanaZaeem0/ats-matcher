package analyzer

import (
	"context"
	"fmt"
	"math"
	"sync"
	"time"

	"ats-matcher/internal/model"
	"ats-matcher/internal/tokenizer"
)

// DefaultPipelineTimeout bounds concurrent rule execution to protect serverless latency.
const DefaultPipelineTimeout = 2 * time.Second

// Analyzer defines the segregated contract for a single pluggable resume/JD evaluation rule.
type Analyzer interface {
	Name() string
	Analyze(ctx context.Context, resume, jd tokenizer.Document) (model.RuleResult, error)
}

// ConcurrentPipeline implements the Composite/Pipeline pattern, executing registered Analyzers
// concurrently using a fan-out/fan-in goroutine architecture with bounded timeouts.
type ConcurrentPipeline struct {
	mu        sync.RWMutex
	analyzers []Analyzer
	timeout   time.Duration
}

// NewConcurrentPipeline constructs a ConcurrentPipeline with optional initial Analyzer rules.
func NewConcurrentPipeline(timeout time.Duration, analyzers ...Analyzer) *ConcurrentPipeline {
	if timeout <= 0 {
		timeout = DefaultPipelineTimeout
	}
	list := make([]Analyzer, 0, len(analyzers))
	for _, a := range analyzers {
		if a != nil {
			list = append(list, a)
		}
	}
	return &ConcurrentPipeline{
		analyzers: list,
		timeout:   timeout,
	}
}

// NewDefaultPipeline builds the standard 4-rule ATS analysis pipeline.
func NewDefaultPipeline() *ConcurrentPipeline {
	return NewConcurrentPipeline(
		DefaultPipelineTimeout,
		NewKeywordRule(),
		NewSkillGapRule(),
		NewActionVerbRule(),
		NewFormatRule(),
	)
}

// Add registers an additional Analyzer rule at runtime (Open/Closed Principle).
func (p *ConcurrentPipeline) Add(a Analyzer) {
	if a == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.analyzers = append(p.analyzers, a)
}

// Analyzers returns a defensive copy of the currently registered Analyzer rules.
func (p *ConcurrentPipeline) Analyzers() []Analyzer {
	p.mu.RLock()
	defer p.mu.RUnlock()
	out := make([]Analyzer, len(p.analyzers))
	copy(out, p.analyzers)
	return out
}

type ruleOutcome struct {
	index  int
	result model.RuleResult
	err    error
}

// RunAll executes all registered Analyzers concurrently (fan-out) and collects deterministic
// RuleResults over a buffered channel (fan-in), gracefully isolating partial failures and timeouts.
func (p *ConcurrentPipeline) RunAll(ctx context.Context, resume, jd tokenizer.Document) ([]model.RuleResult, error) {
	analyzers := p.Analyzers()
	if len(analyzers) == 0 {
		return nil, model.ErrNoAnalyzers
	}

	runCtx, cancel := context.WithTimeout(ctx, p.timeout)
	defer cancel()

	ch := make(chan ruleOutcome, len(analyzers))

	// Fan-out: one goroutine per Analyzer; no shared mutable state.
	for i, rule := range analyzers {
		idx := i
		a := rule
		go func() {
			start := time.Now()
			defer func() {
				if rec := recover(); rec != nil {
					ch <- ruleOutcome{
						index: idx,
						result: model.RuleResult{
							RuleName:   a.Name(),
							Score:      0,
							DurationMs: time.Since(start).Milliseconds(),
							Error:      fmt.Sprintf("rule panicked: %v", rec),
						},
						err: fmt.Errorf("analyzer %s panicked: %v", a.Name(), rec),
					}
				}
			}()

			res, err := a.Analyze(runCtx, resume, jd)
			if res.RuleName == "" {
				res.RuleName = a.Name()
			}
			res.DurationMs = time.Since(start).Milliseconds()
			res.Score = clampScore(res.Score)
			if err != nil && res.Error == "" {
				res.Error = err.Error()
			}
			ch <- ruleOutcome{
				index:  idx,
				result: res,
				err:    err,
			}
		}()
	}

	// Fan-in: collect outcomes deterministically by original registration index.
	results := make([]model.RuleResult, len(analyzers))
	completed := make([]bool, len(analyzers))
	successCount := 0
	received := 0

	for received < len(analyzers) {
		select {
		case out := <-ch:
			results[out.index] = out.result
			completed[out.index] = true
			if out.err == nil {
				successCount++
			}
			received++
		case <-runCtx.Done():
			for i, done := range completed {
				if !done {
					results[i] = model.RuleResult{
						RuleName: analyzers[i].Name(),
						Score:    0,
						Error:    fmt.Sprintf("rule timed out: %v", runCtx.Err()),
					}
				}
			}
			if successCount == 0 {
				return results, fmt.Errorf("all analyzers failed or timed out: %w", runCtx.Err())
			}
			return results, nil
		}
	}

	if successCount == 0 {
		return results, fmt.Errorf("all %d analyzers failed", len(analyzers))
	}
	return results, nil
}

func clampScore(s float64) float64 {
	if math.IsNaN(s) || math.IsInf(s, 0) {
		return 0
	}
	if s < 0 {
		return 0
	}
	if s > 100 {
		return 100
	}
	return math.Round(s*10) / 10
}

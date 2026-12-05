package optimizer

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"ats-matcher/pkg/analysis"
	"ats-matcher/pkg/llm"
	"ats-matcher/pkg/model"
)

// Defaults for the resume optimization loop.
const (
	DefaultTargetScore   = 85.0
	DefaultMaxIterations = 2
	// A candidate must beat the incumbent by at least this much to replace it.
	minImprovementDelta = 0.1
)

const systemPrompt = `You are an expert technical resume writer and ATS optimization specialist.
Rewrite the candidate's resume so it better matches the target job description and scores higher on an
Applicant Tracking System (ATS), WITHOUT fabricating experience, employers, dates, or credentials.
Rules:
- Preserve every real fact, role, company, date, and metric from the original resume.
- Mirror the job description's exact terminology naturally in the summary, skills, and bullets.
- Where genuine evidence exists, surface the missing hard skills and keywords provided.
- If a requested skill is not evidenced in the original, list it only under a "Core Skills" line as a
  skill to emphasize for this role; never invent a role or accomplishment using it.
- Start experience bullets with strong action verbs and include quantified impact where the original has it.
- Keep plain text ATS-friendly structure: contact line, Summary, Experience (with "- " bullets), Skills, Education.
- Return ONLY the rewritten resume as plain text. No markdown code fences, no commentary, no preamble.`

// Optimizer raises a resume's ATS score against a job description using a Command Code model.
type Optimizer struct {
	client Completer
}

// Completer is the minimal LLM contract the optimizer needs, satisfied by *llm.Client.
type Completer interface {
	Configured() bool
	Model() string
	ProviderName() string
	Complete(ctx context.Context, system, user string) (string, error)
}

// New constructs an Optimizer backed by the supplied LLM completer.
func New(client Completer) *Optimizer {
	return &Optimizer{client: client}
}

// EnhanceRequest mirrors the HTTP DTO so the optimizer owns parsing/normalization of inputs.
func (o *Optimizer) Enhance(ctx context.Context, req model.EnhanceRequest) (model.EnhanceResponse, error) {
	if o == nil || o.client == nil {
		return model.EnhanceResponse{}, errors.New("optimizer is not configured")
	}
	if !o.client.Configured() {
		return model.EnhanceResponse{}, llm.ErrNotConfigured
	}

	target := req.TargetScore
	if target <= 0 {
		target = DefaultTargetScore
	}
	maxIter := req.MaxIterations
	if maxIter <= 0 {
		maxIter = DefaultMaxIterations
	}

	start := time.Now()

	original, err := analysis.AnalyzeText(ctx, req.Role, req.ResumeText, req.JobDescription)
	if err != nil {
		return model.EnhanceResponse{}, fmt.Errorf("analyze original resume: %w", err)
	}

	resp := model.EnhanceResponse{
		OriginalScore:     original.OverallScore,
		OriginalGrade:     original.Grade,
		BestScore:         original.OverallScore,
		BestGrade:         original.Grade,
		TargetScore:       target,
		Model:             o.client.Model(),
		Provider:          o.client.ProviderName(),
		RewrittenResume:   req.ResumeText,
		Original:          original,
		Best:              original,
		Attempts:          make([]model.EnhanceAttempt, 0, maxIter),
		RemainingSkills:   original.MissingSkills,
		RemainingKeywords: original.MissingKeywords,
	}

	if original.OverallScore >= target {
		resp.TargetReached = true
		resp.ProcessingTimeMs = time.Since(start).Milliseconds()
		return resp, nil
	}

	bestResume := req.ResumeText
	bestReport := original
	iterations := 0

	for i := 1; i <= maxIter; i++ {
		iterations = i

		prompt := buildPrompt(req.ResumeText, req.JobDescription, bestReport, target)
		raw, err := o.client.Complete(ctx, systemPrompt, prompt)
		if err != nil {
			// Surface partial progress: return the best draft so far with the error.
			resp.Iterations = i - 1
			resp.ProcessingTimeMs = time.Since(start).Milliseconds()
			resp.RemainingSkills = bestReport.MissingSkills
			resp.RemainingKeywords = bestReport.MissingKeywords
			if bestReport.OverallScore > original.OverallScore {
				resp.Improved = true
				resp.BestScore = bestReport.OverallScore
				resp.BestGrade = bestReport.Grade
				resp.Best = bestReport
				resp.RewrittenResume = bestResume
				return resp, nil
			}
			return model.EnhanceResponse{}, err
		}

		candidate := sanitizeResume(raw)
		if strings.TrimSpace(candidate) == "" {
			continue
		}

		candidateReport, err := analysis.AnalyzeText(ctx, req.Role, candidate, req.JobDescription)
		if err != nil {
			continue
		}

		resp.Attempts = append(resp.Attempts, model.EnhanceAttempt{
			Iteration:    i,
			OverallScore: candidateReport.OverallScore,
			Grade:        candidateReport.Grade,
			ResumeText:   candidate,
			Report:       candidateReport,
		})

		if candidateReport.OverallScore > bestReport.OverallScore+minImprovementDelta {
			bestReport = candidateReport
			bestResume = candidate
		}
		if bestReport.OverallScore >= target {
			break
		}
	}

	resp.Iterations = iterations
	resp.BestScore = bestReport.OverallScore
	resp.BestGrade = bestReport.Grade
	resp.Best = bestReport
	resp.RewrittenResume = bestResume
	resp.RemainingSkills = bestReport.MissingSkills
	resp.RemainingKeywords = bestReport.MissingKeywords
	resp.Improved = bestReport.OverallScore > original.OverallScore
	resp.TargetReached = bestReport.OverallScore >= target
	resp.ProcessingTimeMs = time.Since(start).Milliseconds()

	// Flag the single best-scoring attempt that was adopted (first one wins ties).
	appliedIdx := -1
	for idx := range resp.Attempts {
		if resp.Attempts[idx].ResumeText == bestResume {
			appliedIdx = idx
			break
		}
	}
	for idx := range resp.Attempts {
		resp.Attempts[idx].Applied = idx == appliedIdx
	}

	return resp, nil
}

func buildPrompt(resume, jd string, rep model.ATSReport, target float64) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Target ATS score: %.0f / 100. Current score: %.1f (%s).\n\n", target, rep.OverallScore, rep.Grade))
	sb.WriteString("### TARGET JOB DESCRIPTION\n")
	sb.WriteString(jd)
	sb.WriteString("\n\n### CURRENT RESUME\n")
	sb.WriteString(resume)
	sb.WriteString("\n\n### GAPS TO CLOSE\n")
	if len(rep.MissingSkills) > 0 {
		sb.WriteString("- Missing hard skills: " + strings.Join(rep.MissingSkills, ", ") + "\n")
	}
	if len(rep.MissingKeywords) > 0 {
		sb.WriteString("- Missing keywords: " + strings.Join(rep.MissingKeywords, ", ") + "\n")
	}
	if len(rep.WeakBulletWarnings) > 0 {
		sb.WriteString("- Weak bullets to strengthen:\n")
		for _, w := range rep.WeakBulletWarnings {
			sb.WriteString("  - " + w + "\n")
		}
	}
	if len(rep.Checklist) > 0 {
		sb.WriteString("- Rewrite checklist:\n")
		for _, item := range rep.Checklist {
			sb.WriteString(fmt.Sprintf("  - [%s] %s: %s\n", item.Priority, item.Title, item.Description))
		}
	}
	sb.WriteString("\nRewrite the resume now and return only the full plain-text resume.")
	return sb.String()
}

// sanitizeResume strips common LLM wrapping (code fences, preambles) from the returned resume.
func sanitizeResume(raw string) string {
	out := strings.TrimSpace(raw)
	if strings.HasPrefix(out, "```") {
		out = strings.TrimPrefix(out, "```")
		if idx := strings.Index(out, "\n"); idx >= 0 {
			out = out[idx+1:]
		}
		out = strings.TrimSuffix(strings.TrimSpace(out), "```")
	}
	return strings.TrimSpace(out)
}

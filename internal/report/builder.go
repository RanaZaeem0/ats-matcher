package report

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"ats-matcher/internal/model"
	"ats-matcher/internal/strategy"
)

// ATSReportBuilder implements the Builder Pattern to construct a structured ATSReport step-by-step.
type ATSReportBuilder struct {
	report   model.ATSReport
	strategy strategy.WeightStrategy
	err      error
}

// NewATSReportBuilder initializes a new builder for the given target RoleProfile.
func NewATSReportBuilder(role model.RoleProfile) *ATSReportBuilder {
	return &ATSReportBuilder{
		report: model.ATSReport{
			Role:               role,
			Weights:            map[string]float64{},
			CategoryScores:     map[string]float64{},
			MatchedKeywords:    []string{},
			MissingKeywords:    []string{},
			MatchedSkills:      []string{},
			MissingSkills:      []string{},
			WeakBulletWarnings: []string{},
			FormatWarnings:     []string{},
			Checklist:          []model.ChecklistItem{},
			AnalyzedAt:         time.Now().UTC().Format(time.RFC3339),
		},
	}
}

// WithRuleResults attaches raw concurrent RuleResult outputs to the report.
func (b *ATSReportBuilder) WithRuleResults(results []model.RuleResult) *ATSReportBuilder {
	if b.err != nil {
		return b
	}
	copied := make([]model.RuleResult, len(results))
	copy(copied, results)
	b.report.RuleResults = copied
	return b
}

// WithWeightedScore applies the supplied WeightStrategy across all RuleResults to compute the overall 0-100 score.
func (b *ATSReportBuilder) WithWeightedScore(strat strategy.WeightStrategy) *ATSReportBuilder {
	if b.err != nil {
		return b
	}
	if strat == nil {
		b.err = fmt.Errorf("weight strategy cannot be nil")
		return b
	}
	b.strategy = strat
	weights := strat.Weights()
	b.report.Weights = weights

	totalWeighted := 0.0
	activeWeightSum := 0.0

	for i := range b.report.RuleResults {
		res := &b.report.RuleResults[i]
		w := weights[res.Category]
		res.Weight = w
		res.WeightedScore = math.Round(res.Score*w*10) / 10
		b.report.CategoryScores[res.Category] = math.Round(res.Score*10) / 10
		if res.Error == "" {
			totalWeighted += res.Score * w
			activeWeightSum += w
		}
	}

	overall := 0.0
	if activeWeightSum > 0 {
		// Normalize if a partial failure caused one rule's weight to be excluded.
		overall = totalWeighted / activeWeightSum
	}
	b.report.OverallScore = math.Round(overall*10) / 10
	b.report.Grade = scoreToGrade(b.report.OverallScore)
	return b
}

// WithMissingKeywords extracts matched/missing keywords, skills, weak bullets, and formatting warnings.
func (b *ATSReportBuilder) WithMissingKeywords() *ATSReportBuilder {
	if b.err != nil {
		return b
	}
	for _, res := range b.report.RuleResults {
		switch res.Category {
		case model.CategoryKeywords:
			b.report.MatchedKeywords = appendUnique(b.report.MatchedKeywords, res.Matched...)
			b.report.MissingKeywords = appendUnique(b.report.MissingKeywords, res.Missing...)
		case model.CategoryHardSkills:
			b.report.MatchedSkills = appendUnique(b.report.MatchedSkills, res.Matched...)
			b.report.MissingSkills = appendUnique(b.report.MissingSkills, res.Missing...)
		case model.CategoryActionVerbs:
			b.report.WeakBulletWarnings = appendUnique(b.report.WeakBulletWarnings, res.Warnings...)
		case model.CategoryFormatting:
			b.report.FormatWarnings = appendUnique(b.report.FormatWarnings, res.Warnings...)
		}
	}
	return b
}

// WithActionChecklist synthesizes prioritized, actionable rewrite items from gaps and warnings.
func (b *ATSReportBuilder) WithActionChecklist() *ATSReportBuilder {
	if b.err != nil {
		return b
	}

	items := make([]model.ChecklistItem, 0)
	seq := 1
	nextID := func() string {
		id := fmt.Sprintf("chk-%02d", seq)
		seq++
		return id
	}

	if len(b.report.MissingSkills) > 0 {
		limit := minInt(len(b.report.MissingSkills), 6)
		items = append(items, model.ChecklistItem{
			ID:          nextID(),
			Category:    model.CategoryHardSkills,
			Priority:    "high",
			Title:       fmt.Sprintf("Add %d missing hard skill(s) to Skills & Experience", len(b.report.MissingSkills)),
			Description: fmt.Sprintf("Incorporate truthful proficiency or project evidence for: %s.", strings.Join(b.report.MissingSkills[:limit], ", ")),
		})
	}

	if len(b.report.MissingKeywords) > 0 {
		limit := minInt(len(b.report.MissingKeywords), 8)
		items = append(items, model.ChecklistItem{
			ID:          nextID(),
			Category:    model.CategoryKeywords,
			Priority:    "high",
			Title:       "Mirror core job-description terminology",
			Description: fmt.Sprintf("Naturally weave high-signal JD terms into your summary and bullets: %s.", strings.Join(b.report.MissingKeywords[:limit], ", ")),
		})
	}

	for _, warn := range b.report.WeakBulletWarnings {
		items = append(items, model.ChecklistItem{
			ID:          nextID(),
			Category:    model.CategoryActionVerbs,
			Priority:    "medium",
			Title:       "Rewrite passive bullet with strong action verb & metric",
			Description: warn,
		})
	}

	if b.report.CategoryScores[model.CategoryActionVerbs] < 70 && len(b.report.WeakBulletWarnings) == 0 {
		items = append(items, model.ChecklistItem{
			ID:          nextID(),
			Category:    model.CategoryActionVerbs,
			Priority:    "medium",
			Title:       "Quantify engineering/product outcomes",
			Description: "Add measurable results (%, $, latency, throughput, user growth) to at least half of your experience bullets.",
		})
	}

	for _, warn := range b.report.FormatWarnings {
		items = append(items, model.ChecklistItem{
			ID:          nextID(),
			Category:    model.CategoryFormatting,
			Priority:    "low",
			Title:       "Resolve ATS formatting hygiene warning",
			Description: warn,
		})
	}

	if len(items) == 0 {
		items = append(items, model.ChecklistItem{
			ID:          nextID(),
			Category:    model.CategoryFormatting,
			Priority:    "low",
			Title:       "Strong ATS alignment achieved",
			Description: "Tailor your top 2-line summary specifically to the company's mission before submitting.",
			Completed:   true,
		})
	}

	b.report.Checklist = items
	return b
}

// WithProcessingTime records total pipeline execution latency in milliseconds.
func (b *ATSReportBuilder) WithProcessingTime(ms int64) *ATSReportBuilder {
	if b.err != nil {
		return b
	}
	b.report.ProcessingTimeMs = ms
	return b
}

// Build finalizes the report, generates the exportable Markdown checklist, and returns the immutable ATSReport.
func (b *ATSReportBuilder) Build() (model.ATSReport, error) {
	if b.err != nil {
		return model.ATSReport{}, b.err
	}
	b.report.MarkdownReport = b.renderMarkdown()
	return b.report, nil
}

func (b *ATSReportBuilder) renderMarkdown() string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# ATS Match Report — %s\n\n", b.report.Role))
	sb.WriteString(fmt.Sprintf("- **Overall Match Score:** %.1f / 100 (%s)\n", b.report.OverallScore, b.report.Grade))
	sb.WriteString(fmt.Sprintf("- **Analyzed At:** %s\n", b.report.AnalyzedAt))
	sb.WriteString(fmt.Sprintf("- **Pipeline Latency:** %d ms\n\n", b.report.ProcessingTimeMs))

	sb.WriteString("## Category Breakdown\n\n")
	cats := make([]string, 0, len(b.report.CategoryScores))
	for c := range b.report.CategoryScores {
		cats = append(cats, c)
	}
	sort.Strings(cats)
	for _, c := range cats {
		w := b.report.Weights[c] * 100
		sb.WriteString(fmt.Sprintf("- **%s** (Weight %.0f%%): %.1f / 100\n", c, w, b.report.CategoryScores[c]))
	}

	sb.WriteString("\n## Skill & Keyword Gaps\n\n")
	if len(b.report.MissingSkills) > 0 {
		sb.WriteString(fmt.Sprintf("- **Missing Hard Skills:** %s\n", strings.Join(b.report.MissingSkills, ", ")))
	} else {
		sb.WriteString("- **Missing Hard Skills:** None detected\n")
	}
	if len(b.report.MissingKeywords) > 0 {
		sb.WriteString(fmt.Sprintf("- **Missing Keywords:** %s\n", strings.Join(b.report.MissingKeywords, ", ")))
	} else {
		sb.WriteString("- **Missing Keywords:** None detected\n")
	}

	sb.WriteString("\n## Actionable Rewrite Checklist\n\n")
	for _, item := range b.report.Checklist {
		box := "[ ]"
		if item.Completed {
			box = "[x]"
		}
		sb.WriteString(fmt.Sprintf("- %s **[%s]** %s — %s\n", box, strings.ToUpper(item.Priority), item.Title, item.Description))
	}

	return sb.String()
}

func scoreToGrade(score float64) string {
	switch {
	case score >= 85:
		return "Excellent Match"
	case score >= 70:
		return "Strong Match"
	case score >= 55:
		return "Moderate Match"
	default:
		return "Needs Tailoring"
	}
}

func appendUnique(dst []string, items ...string) []string {
	seen := make(map[string]struct{}, len(dst))
	for _, d := range dst {
		seen[d] = struct{}{}
	}
	for _, it := range items {
		if _, ok := seen[it]; !ok {
			seen[it] = struct{}{}
			dst = append(dst, it)
		}
	}
	return dst
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

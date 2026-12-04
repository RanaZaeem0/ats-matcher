package report

import (
	"math"
	"strings"
	"testing"

	"ats-matcher/internal/model"
	"ats-matcher/internal/strategy"
)

func TestATSReportBuilder_BuildsWeightedReportAndMarkdown(t *testing.T) {
	strat, err := strategy.GetStrategy(model.RoleSoftwareEngineering)
	if err != nil {
		t.Fatalf("unexpected strategy error: %v", err)
	}

	results := []model.RuleResult{
		{
			RuleName: "skill_gap",
			Category: model.CategoryHardSkills,
			Score:    80,
			Matched:  []string{"Go", "Docker"},
			Missing:  []string{"Kubernetes"},
		},
		{
			RuleName: "keyword_density",
			Category: model.CategoryKeywords,
			Score:    70,
			Matched:  []string{"microservices"},
			Missing:  []string{"observability"},
		},
		{
			RuleName: "action_verbs_impact",
			Category: model.CategoryActionVerbs,
			Score:    90,
			Warnings: []string{"Line 8 uses weak phrase \"worked on\": - Worked on docs"},
		},
		{
			RuleName: "format_structure",
			Category: model.CategoryFormatting,
			Score:    100,
		},
	}

	// Expected SWE weighted score: 80*0.40 + 70*0.30 + 90*0.20 + 100*0.10 = 32 + 21 + 18 + 10 = 81.0
	rep, err := NewATSReportBuilder(model.RoleSoftwareEngineering).
		WithRuleResults(results).
		WithWeightedScore(strat).
		WithMissingKeywords().
		WithActionChecklist().
		WithProcessingTime(4).
		Build()
	if err != nil {
		t.Fatalf("unexpected build error: %v", err)
	}

	if math.Abs(rep.OverallScore-81.0) > 1e-6 {
		t.Fatalf("OverallScore = %.2f, want 81.0", rep.OverallScore)
	}
	if rep.Grade != "Strong Match" {
		t.Fatalf("Grade = %q, want Strong Match", rep.Grade)
	}
	if len(rep.MissingSkills) != 1 || rep.MissingSkills[0] != "Kubernetes" {
		t.Fatalf("unexpected MissingSkills: %v", rep.MissingSkills)
	}
	if len(rep.Checklist) < 3 {
		t.Fatalf("expected at least 3 checklist items, got %d", len(rep.Checklist))
	}
	if !strings.Contains(rep.MarkdownReport, "# ATS Match Report") || !strings.Contains(rep.MarkdownReport, "Kubernetes") {
		t.Fatalf("MarkdownReport missing expected sections:\n%s", rep.MarkdownReport)
	}
}

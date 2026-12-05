package analysis

import (
	"context"
	"time"

	"ats-matcher/pkg/analyzer"
	"ats-matcher/pkg/model"
	"ats-matcher/pkg/report"
	"ats-matcher/pkg/strategy"
	"ats-matcher/pkg/tokenizer"
)

// AnalyzeDocuments runs the concurrent rule pipeline and assembles a weighted ATS report
// for pre-tokenized resume and job-description documents.
func AnalyzeDocuments(ctx context.Context, role model.RoleProfile, resume, jd tokenizer.Document) (model.ATSReport, error) {
	strat, err := strategy.GetStrategy(role)
	if err != nil {
		return model.ATSReport{}, err
	}

	start := time.Now()
	results, err := analyzer.NewDefaultPipeline().RunAll(ctx, resume, jd)
	if err != nil {
		return model.ATSReport{}, err
	}

	atsReport, err := report.NewATSReportBuilder(role).
		WithRuleResults(results).
		WithWeightedScore(strat).
		WithMissingKeywords().
		WithActionChecklist().
		WithProcessingTime(time.Since(start).Milliseconds()).
		Build()
	if err != nil {
		return model.ATSReport{}, err
	}
	return atsReport, nil
}

// AnalyzeText tokenizes raw resume/job-description text and returns the ATS report.
func AnalyzeText(ctx context.Context, role model.RoleProfile, resumeText, jdText string) (model.ATSReport, error) {
	return AnalyzeDocuments(ctx, role, tokenizer.Parse(resumeText), tokenizer.Parse(jdText))
}

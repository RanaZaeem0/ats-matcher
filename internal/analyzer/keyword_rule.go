package analyzer

import (
	"context"
	"fmt"
	"math"
	"sort"

	"ats-matcher/internal/model"
	"ats-matcher/internal/tokenizer"
)

// KeywordRule measures exact and fuzzy JD-to-resume keyword coverage and healthy keyword density.
type KeywordRule struct {
	MaxKeywords int
}

// NewKeywordRule constructs a KeywordRule with sensible default keyword extraction limits.
func NewKeywordRule() *KeywordRule {
	return &KeywordRule{MaxKeywords: 30}
}

func (r *KeywordRule) Name() string {
	return "keyword_density"
}

func (r *KeywordRule) Analyze(ctx context.Context, resume, jd tokenizer.Document) (model.RuleResult, error) {
	select {
	case <-ctx.Done():
		return model.RuleResult{RuleName: r.Name(), Category: model.CategoryKeywords}, ctx.Err()
	default:
	}

	result := model.RuleResult{
		RuleName: r.Name(),
		Category: model.CategoryKeywords,
		Metadata: map[string]any{},
	}

	if jd.WordCount == 0 || len(jd.TokenFreq) == 0 {
		result.Score = 0
		result.Warnings = []string{"Job description contains no indexable keywords."}
		return result, nil
	}

	limit := r.MaxKeywords
	if limit <= 0 {
		limit = 30
	}
	targetKeywords := tokenizer.ExtractTopKeywords(jd, limit)
	if len(targetKeywords) == 0 {
		result.Score = 0
		return result, nil
	}

	resumeUniqueList := make([]string, 0, len(resume.UniqueTokens))
	for tok := range resume.UniqueTokens {
		resumeUniqueList = append(resumeUniqueList, tok)
	}
	sort.Strings(resumeUniqueList)

	var (
		matched      []string
		fuzzyMatched []string
		missing      []string
		totalWeight  float64
		earnedWeight float64
		hitCount     int
	)

	for _, kw := range targetKeywords {
		select {
		case <-ctx.Done():
			return result, ctx.Err()
		default:
		}

		// Give slightly higher importance to terms repeated in the JD.
		freq := jd.TokenFreq[kw]
		w := 1.0 + math.Min(float64(freq-1)*0.25, 1.0)
		totalWeight += w

		if count, ok := resume.TokenFreq[kw]; ok && count > 0 {
			matched = append(matched, kw)
			earnedWeight += w
			hitCount += count
			continue
		}

		if match, ok := tokenizer.FuzzyMatch(kw, resumeUniqueList, 1); ok {
			matched = append(matched, fmt.Sprintf("%s (~%s)", kw, match))
			fuzzyMatched = append(fuzzyMatched, kw)
			earnedWeight += w * 0.85
			hitCount += resume.TokenFreq[match]
			continue
		}

		missing = append(missing, kw)
	}

	coverageScore := 0.0
	if totalWeight > 0 {
		coverageScore = (earnedWeight / totalWeight) * 100.0
	}

	// Calculate healthy keyword density relative to total resume words (ideal ~ 4% - 14%).
	densityPct := 0.0
	if resume.WordCount > 0 {
		densityPct = (float64(hitCount) / float64(resume.WordCount)) * 100.0
	}

	var warnings []string
	var suggestions []string

	// Guard against keyword stuffing (> 25% of all words being repeated JD keywords).
	finalScore := coverageScore
	if densityPct > 25.0 && resume.WordCount > 30 {
		finalScore = math.Max(0, coverageScore-12.0)
		warnings = append(warnings, fmt.Sprintf("High keyword repetition detected (%.1f%% density); avoid keyword stuffing.", densityPct))
	} else if coverageScore < 50.0 {
		suggestions = append(suggestions, "Mirror more domain terminology directly from the job description in your summary and experience bullets.")
	}

	// Check bigram alignment for multi-word concepts.
	bigramHits := 0
	for bg := range jd.BigramSet {
		if _, ok := resume.BigramSet[bg]; ok {
			bigramHits++
		}
	}
	if bigramHits > 0 && finalScore < 98 {
		// Small bonus (up to +5) for exact multi-word phrase alignment.
		bonus := math.Min(float64(bigramHits)*0.75, 5.0)
		finalScore = math.Min(100.0, finalScore+bonus)
	}

	if len(missing) > 0 {
		capMissing := len(missing)
		if capMissing > 5 {
			capMissing = 5
		}
		suggestions = append(suggestions, fmt.Sprintf("Consider weaving top missing keywords into relevant accomplishments: %v", missing[:capMissing]))
	}

	result.Score = clampScore(finalScore)
	result.Matched = matched
	result.Missing = missing
	result.Warnings = warnings
	result.Suggestions = suggestions
	result.Metadata = map[string]any{
		"totalTargetKeywords": len(targetKeywords),
		"exactMatches":        len(matched) - len(fuzzyMatched),
		"fuzzyMatches":        len(fuzzyMatched),
		"bigramMatches":       bigramHits,
		"densityPercent":      math.Round(densityPct*10) / 10,
	}

	return result, nil
}

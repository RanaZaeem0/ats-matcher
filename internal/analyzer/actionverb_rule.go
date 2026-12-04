package analyzer

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"ats-matcher/internal/model"
	"ats-matcher/internal/tokenizer"
)

// ActionVerbRule evaluates resume bullet strength, active vs. passive phrasing, and quantified impact metrics.
type ActionVerbRule struct {
	strongVerbs map[string]struct{}
	weakPhrases []string
}

var metricRegex = regexp.MustCompile(`(?i)(\b\d+(\.\d+)?%|\$\d+[\d,.]*[kmb]?|\b\d+(\.\d+)?x\b|\b\d{2,}[+]?\s*(ms|s|sec|users|requests|rps|qps|engineers|clients|customers|hours|days|pipelines|models|endpoints)\b)`)

// NewActionVerbRule constructs an ActionVerbRule with curated strong action verbs and weak phrase detectors.
func NewActionVerbRule() *ActionVerbRule {
	strong := []string{
		"accelerated", "achieved", "architected", "automated", "built", "championed",
		"consolidated", "created", "decreased", "delivered", "deployed", "designed",
		"developed", "directed", "drove", "eliminated", "engineered", "established",
		"executed", "expanded", "generated", "grew", "implemented", "improved",
		"increased", "initiated", "launched", "led", "mentored", "migrated",
		"modernized", "negotiated", "optimized", "orchestrated", "owned", "pioneered",
		"prioritized", "reduced", "reengineered", "refactored", "resolved", "scaled",
		"shipped", "simplified", "spearheaded", "standardized", "streamlined", "transformed",
	}
	strongSet := make(map[string]struct{}, len(strong))
	for _, v := range strong {
		strongSet[v] = struct{}{}
	}

	weak := []string{
		"responsible for",
		"helped with",
		"worked on",
		"assisted with",
		"duties included",
		"tasked with",
		"participated in",
		"involved in",
		"handled",
		"tried to",
	}

	return &ActionVerbRule{
		strongVerbs: strongSet,
		weakPhrases: weak,
	}
}

func (r *ActionVerbRule) Name() string {
	return "action_verbs_impact"
}

func (r *ActionVerbRule) Analyze(ctx context.Context, resume, _ tokenizer.Document) (model.RuleResult, error) {
	select {
	case <-ctx.Done():
		return model.RuleResult{RuleName: r.Name(), Category: model.CategoryActionVerbs}, ctx.Err()
	default:
	}

	result := model.RuleResult{
		RuleName: r.Name(),
		Category: model.CategoryActionVerbs,
		Metadata: map[string]any{},
	}

	if len(resume.Lines) == 0 {
		result.Score = 0
		result.Warnings = []string{"No experience lines found to evaluate action verbs or impact metrics."}
		return result, nil
	}

	var (
		bulletCount     int
		strongVerbHits  int
		quantifiedCount int
		weakLines       []string
		matchedVerbs    []string
		seenStrong      = make(map[string]struct{})
	)

	for i, line := range resume.Lines {
		select {
		case <-ctx.Done():
			return result, ctx.Err()
		default:
		}

		lower := strings.ToLower(strings.TrimSpace(line))
		isBullet := strings.HasPrefix(lower, "-") || strings.HasPrefix(lower, "*") || strings.HasPrefix(lower, "•")
		clean := strings.TrimSpace(strings.TrimLeft(lower, "-*•0123456789.) "))
		if clean == "" {
			continue
		}

		// Evaluate bullets and substantive achievement sentences (>= 4 words).
		words := strings.Fields(clean)
		if !isBullet && len(words) < 5 {
			continue
		}
		bulletCount++

		firstWord := tokenizer.NormalizeToken(words[0])
		if _, ok := r.strongVerbs[firstWord]; ok {
			strongVerbHits++
			if _, dup := seenStrong[firstWord]; !dup {
				seenStrong[firstWord] = struct{}{}
				matchedVerbs = append(matchedVerbs, firstWord)
			}
		} else {
			// Also reward strong verbs appearing near the start of a line.
			for _, w := range words {
				norm := tokenizer.NormalizeToken(w)
				if _, ok := r.strongVerbs[norm]; ok {
					strongVerbHits++
					if _, dup := seenStrong[norm]; !dup {
						seenStrong[norm] = struct{}{}
						matchedVerbs = append(matchedVerbs, norm)
					}
					break
				}
			}
		}

		if metricRegex.MatchString(line) {
			quantifiedCount++
		}

		for _, wp := range r.weakPhrases {
			if strings.Contains(clean, wp) {
				snippet := strings.TrimSpace(line)
				if len(snippet) > 90 {
					snippet = snippet[:87] + "..."
				}
				weakLines = append(weakLines, fmt.Sprintf("Line %d uses weak phrase %q: %s", i+1, wp, snippet))
				break
			}
		}
	}

	if bulletCount == 0 {
		result.Score = 30
		result.Warnings = []string{"Resume lacks structured accomplishment bullets; use '- ' bullets starting with strong action verbs."}
		return result, nil
	}

	strongRatio := float64(strongVerbHits) / float64(bulletCount)
	quantRatio := float64(quantifiedCount) / float64(bulletCount)
	weakPenalty := float64(len(weakLines)) * 10.0

	// Weighted internal formula: 55% strong action verb usage + 45% quantified impact, minus weak phrase penalty.
	rawScore := (strongRatio * 55.0) + (quantRatio * 45.0) - weakPenalty
	// Reward strong resumes where at least half the bullets are quantified.
	if quantRatio >= 0.5 && strongRatio >= 0.7 && len(weakLines) == 0 {
		rawScore = mathMax(rawScore, 90.0)
	}

	var suggestions []string
	if quantRatio < 0.4 {
		suggestions = append(suggestions, "Quantify more accomplishments with concrete metrics (e.g., latency reduced by 35%, $120k saved, 99.9% uptime).")
	}
	if len(weakLines) > 0 {
		suggestions = append(suggestions, "Replace passive openers like 'Responsible for' or 'Worked on' with ownership verbs (Architected, Engineered, Led, Optimized).")
	}

	result.Score = clampScore(rawScore)
	result.Matched = matchedVerbs
	result.Warnings = weakLines
	result.Suggestions = suggestions
	result.Metadata = map[string]any{
		"evaluatedLines":     bulletCount,
		"strongVerbLines":    strongVerbHits,
		"quantifiedLines":    quantifiedCount,
		"weakPhraseWarnings": len(weakLines),
	}

	return result, nil
}

func mathMax(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

package analyzer

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"ats-matcher/internal/model"
	"ats-matcher/internal/tokenizer"
)

// FormatRule verifies ATS structural hygiene: contact info, standard section headers, length, and bullet structure.
type FormatRule struct{}

var (
	emailRegex = regexp.MustCompile(`[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}`)
	phoneRegex = regexp.MustCompile(`(\+?\d{1,3}[\s.-]?)?\(?\d{3}\)?[\s.-]?\d{3}[\s.-]?\d{4}`)
	urlRegex   = regexp.MustCompile(`(?i)(linkedin\.com|github\.com|https?://)`)
	htmlRegex  = regexp.MustCompile(`<[a-zA-Z][^>]*>`)
)

// NewFormatRule constructs a FormatRule analyzer.
func NewFormatRule() *FormatRule {
	return &FormatRule{}
}

func (r *FormatRule) Name() string {
	return "format_structure"
}

func (r *FormatRule) Analyze(ctx context.Context, resume, _ tokenizer.Document) (model.RuleResult, error) {
	select {
	case <-ctx.Done():
		return model.RuleResult{RuleName: r.Name(), Category: model.CategoryFormatting}, ctx.Err()
	default:
	}

	result := model.RuleResult{
		RuleName: r.Name(),
		Category: model.CategoryFormatting,
		Metadata: map[string]any{},
	}

	if resume.WordCount == 0 {
		result.Score = 0
		result.Warnings = []string{"Resume is empty."}
		return result, nil
	}

	score := 0.0
	var matched []string
	var missing []string
	var warnings []string
	var suggestions []string

	// 1. Contact Info (25 points)
	hasEmail := emailRegex.MatchString(resume.RawText)
	hasPhoneOrLink := phoneRegex.MatchString(resume.RawText) || urlRegex.MatchString(resume.RawText)
	if hasEmail {
		score += 15
		matched = append(matched, "email")
	} else {
		missing = append(missing, "email")
		warnings = append(warnings, "No email address detected in resume header.")
	}
	if hasPhoneOrLink {
		score += 10
		matched = append(matched, "phone/profile-link")
	} else {
		missing = append(missing, "phone/profile-link")
		suggestions = append(suggestions, "Include a phone number, LinkedIn, or GitHub URL in the contact section.")
	}

	// 2. Standard ATS Section Headers (40 points: 10 pts each for Experience, Skills, Education, Summary/Projects)
	sectionChecks := []struct {
		label    string
		keywords []string
	}{
		{"Experience Section", []string{"experience", "work history", "employment"}},
		{"Skills Section", []string{"skills", "technical skills", "competencies", "technologies"}},
		{"Education Section", []string{"education", "academic", "degree", "university"}},
		{"Summary or Projects Section", []string{"summary", "profile", "objective", "projects"}},
	}

	for _, sec := range sectionChecks {
		if hasSectionHeader(resume.Lines, sec.keywords) {
			score += 10
			matched = append(matched, sec.label)
		} else {
			missing = append(missing, sec.label)
			warnings = append(warnings, fmt.Sprintf("Missing standard ATS section header: %s.", sec.label))
		}
	}

	// 3. Word Count / Length Hygiene (20 points)
	switch {
	case resume.WordCount >= 180 && resume.WordCount <= 1100:
		score += 20
		matched = append(matched, "optimal-length")
	case resume.WordCount >= 80 && resume.WordCount < 180:
		score += 12
		warnings = append(warnings, fmt.Sprintf("Resume is concise (%d words); consider expanding impact details toward 250–800 words.", resume.WordCount))
	case resume.WordCount > 1100 && resume.WordCount <= 1600:
		score += 12
		warnings = append(warnings, fmt.Sprintf("Resume is fairly long (%d words); trim older or low-impact details.", resume.WordCount))
	default:
		score += 5
		warnings = append(warnings, fmt.Sprintf("Resume length (%d words) falls outside typical ATS sweet spot (180–1100 words).", resume.WordCount))
	}

	// 4. Scannability / Bullet Structure & Clean Text (15 points)
	bulletLines := 0
	for _, line := range resume.Lines {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "-") || strings.HasPrefix(t, "*") || strings.HasPrefix(t, "•") {
			bulletLines++
		}
	}
	if bulletLines >= 3 {
		score += 10
		matched = append(matched, "bullet-formatting")
	} else {
		warnings = append(warnings, "Use bullet points (- or •) for achievements instead of dense paragraphs.")
	}

	if !htmlRegex.MatchString(resume.RawText) {
		score += 5
	} else {
		warnings = append(warnings, "Raw HTML tags detected; ATS parsers prefer clean plain text or standard PDF text.")
	}

	if len(warnings) > 0 && len(suggestions) == 0 {
		suggestions = append(suggestions, "Use clear standard headings (Summary, Experience, Skills, Education) and clean bullet points for reliable ATS parsing.")
	}

	result.Score = clampScore(score)
	result.Matched = matched
	result.Missing = missing
	result.Warnings = warnings
	result.Suggestions = suggestions
	result.Metadata = map[string]any{
		"wordCount":   resume.WordCount,
		"lineCount":   len(resume.Lines),
		"bulletLines": bulletLines,
		"hasEmail":    hasEmail,
	}

	return result, nil
}

func hasSectionHeader(lines []string, candidates []string) bool {
	for _, line := range lines {
		clean := strings.ToLower(strings.TrimSpace(line))
		clean = strings.Trim(clean, "#:*-_= ")
		if len(clean) == 0 || len(clean) > 45 {
			continue
		}
		for _, cand := range candidates {
			if clean == cand || strings.HasPrefix(clean, cand+" ") || strings.HasSuffix(clean, " "+cand) {
				return true
			}
		}
	}
	return false
}

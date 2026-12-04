package analyzer

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"ats-matcher/internal/model"
	"ats-matcher/internal/tokenizer"
)

// SkillGapRule identifies technical/domain hard skills required by the JD and compares them against the resume.
type SkillGapRule struct {
	catalog map[string]string // normalized skill phrase -> canonical display label
	aliases map[string]string // alias token/phrase -> canonical lowercase key
}

// NewSkillGapRule creates a SkillGapRule pre-populated with a curated multi-role technical & product skill taxonomy.
func NewSkillGapRule() *SkillGapRule {
	skills := []string{
		// Languages & Core Engineering
		"Go", "Python", "Java", "TypeScript", "JavaScript", "C++", "C#", "Rust", "SQL", "R", "Scala", "Ruby", "Swift", "Kotlin",
		// Web & APIs
		"React", "Next.js", "Vue", "Angular", "Node.js", "Tailwind CSS", "HTML", "CSS", "REST", "GraphQL", "gRPC", "WebSockets", "Microservices",
		// Cloud, Infra & DevOps
		"AWS", "GCP", "Azure", "Docker", "Kubernetes", "Terraform", "CI/CD", "GitHub Actions", "Linux", "Nginx", "Vercel", "Prometheus", "Grafana",
		// Databases & Messaging
		"PostgreSQL", "MySQL", "MongoDB", "Redis", "Elasticsearch", "Kafka", "RabbitMQ", "DynamoDB", "Snowflake", "BigQuery",
		// Data Science & ML
		"Machine Learning", "Deep Learning", "NLP", "LLM", "PyTorch", "TensorFlow", "Scikit-learn", "Pandas", "NumPy", "Spark", "Airflow", "dbt", "Statistics", "Feature Engineering", "MLOps",
		// Product, Analytics & Practices
		"A/B Testing", "Product Strategy", "Roadmapping", "OKRs", "Agile", "Scrum", "Jira", "Figma", "Mixpanel", "Amplitude", "Tableau", "Looker", "Power BI", "Unit Testing", "TDD", "Git", "System Design",
	}

	catalog := make(map[string]string, len(skills))
	for _, label := range skills {
		catalog[strings.ToLower(label)] = label
	}

	aliases := map[string]string{
		"golang":          "go",
		"ts":              "typescript",
		"js":              "javascript",
		"reactjs":         "react",
		"react.js":        "react",
		"nextjs":          "next.js",
		"nodejs":          "node.js",
		"tailwind":        "tailwind css",
		"tailwindcss":     "tailwind css",
		"k8s":             "kubernetes",
		"postgres":        "postgresql",
		"mongo":           "mongodb",
		"cicd":            "ci/cd",
		"ml":              "machine learning",
		"llms":            "llm",
		"sklearn":         "scikit-learn",
		"powerbi":         "power bi",
		"ab testing":      "a/b testing",
		"roadmap":         "roadmapping",
		"okr":             "okrs",
		"microservices":   "microservices",
		"microservice":    "microservices",
		"restful":         "rest",
		"unit tests":      "unit testing",
		"automated tests": "unit testing",
	}

	return &SkillGapRule{
		catalog: catalog,
		aliases: aliases,
	}
}

func (r *SkillGapRule) Name() string {
	return "skill_gap"
}

func (r *SkillGapRule) Analyze(ctx context.Context, resume, jd tokenizer.Document) (model.RuleResult, error) {
	select {
	case <-ctx.Done():
		return model.RuleResult{RuleName: r.Name(), Category: model.CategoryHardSkills}, ctx.Err()
	default:
	}

	jdSkills := r.extractSkills(jd)
	resumeSkills := r.extractSkills(resume)

	result := model.RuleResult{
		RuleName: r.Name(),
		Category: model.CategoryHardSkills,
		Metadata: map[string]any{},
	}

	if len(jdSkills) == 0 {
		// Graceful fallback when JD is high-level without explicit catalogued hard skills.
		result.Score = 75.0
		result.Matched = sortedLabels(resumeSkills)
		result.Suggestions = []string{"No specific technical tools detected in the job description; ensure core domain competencies are clearly listed."}
		result.Metadata["jdSkillsDetected"] = 0
		result.Metadata["resumeSkillsDetected"] = len(resumeSkills)
		return result, nil
	}

	var matched []string
	var missing []string
	for key, label := range jdSkills {
		if _, ok := resumeSkills[key]; ok {
			matched = append(matched, label)
		} else {
			missing = append(missing, label)
		}
	}
	sort.Strings(matched)
	sort.Strings(missing)

	score := (float64(len(matched)) / float64(len(jdSkills))) * 100.0

	var warnings []string
	var suggestions []string
	if len(missing) > 0 {
		warnings = append(warnings, fmt.Sprintf("Missing %d of %d hard skills requested in the job description.", len(missing), len(jdSkills)))
		suggestions = append(suggestions, fmt.Sprintf("Add verified experience or projects demonstrating: %s.", strings.Join(missing, ", ")))
	}

	result.Score = clampScore(score)
	result.Matched = matched
	result.Missing = missing
	result.Warnings = warnings
	result.Suggestions = suggestions
	result.Metadata = map[string]any{
		"jdSkillsDetected":     len(jdSkills),
		"resumeSkillsDetected": len(resumeSkills),
		"matchedCount":         len(matched),
		"missingCount":         len(missing),
	}

	return result, nil
}

func (r *SkillGapRule) extractSkills(doc tokenizer.Document) map[string]string {
	found := make(map[string]string)

	// 1. Check single tokens & aliases.
	for tok := range doc.UniqueTokens {
		if canonical, ok := r.aliases[tok]; ok {
			if label, exists := r.catalog[canonical]; exists {
				found[canonical] = label
			}
			continue
		}
		if label, ok := r.catalog[tok]; ok {
			found[tok] = label
		}
	}

	// 2. Check bigrams & multi-word phrases against normalized text.
	for bg := range doc.BigramSet {
		if canonical, ok := r.aliases[bg]; ok {
			if label, exists := r.catalog[canonical]; exists {
				found[canonical] = label
			}
			continue
		}
		if label, ok := r.catalog[bg]; ok {
			found[bg] = label
		}
	}

	// 3. Check multi-word catalog keys (like "tailwind css", "a/b testing", "feature engineering").
	for key, label := range r.catalog {
		if strings.Contains(key, " ") || strings.Contains(key, "/") || strings.Contains(key, ".") {
			if containsPhrase(doc.NormalizedText, key) {
				found[key] = label
			}
		}
	}
	for alias, canonical := range r.aliases {
		if strings.Contains(alias, " ") || strings.Contains(alias, "/") || strings.Contains(alias, ".") {
			if containsPhrase(doc.NormalizedText, alias) {
				if label, exists := r.catalog[canonical]; exists {
					found[canonical] = label
				}
			}
		}
	}

	return found
}

func containsPhrase(haystack, phrase string) bool {
	if haystack == "" || phrase == "" {
		return false
	}
	idx := strings.Index(haystack, phrase)
	if idx < 0 {
		return false
	}
	// Ensure word boundary around phrase to avoid partial substring hits (e.g., "go" inside "google").
	beforeOK := idx == 0 || isBoundary(haystack[idx-1])
	afterIdx := idx + len(phrase)
	afterOK := afterIdx == len(haystack) || isBoundary(haystack[afterIdx])
	return beforeOK && afterOK
}

func isBoundary(b byte) bool {
	return b == ' ' || b == ',' || b == ';' || b == ':' || b == '(' || b == ')' || b == '/' || b == '\n' || b == '\t'
}

func sortedLabels(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for _, v := range m {
		out = append(out, v)
	}
	sort.Strings(out)
	return out
}

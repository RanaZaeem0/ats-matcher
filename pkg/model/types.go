package model

import (
	"errors"
	"fmt"
	"net/http"
)

// RoleProfile represents the target job family used to weight ATS scoring rules.
type RoleProfile string

const (
	RoleSoftwareEngineering RoleProfile = "SoftwareEngineering"
	RoleDataScience         RoleProfile = "DataScience"
	RoleProductManagement   RoleProfile = "ProductManagement"
)

// Canonical scoring category keys shared between Analyzers, WeightStrategy, and ReportBuilder.
const (
	CategoryHardSkills  = "hard_skills"
	CategoryKeywords    = "keywords"
	CategoryActionVerbs = "action_verbs"
	CategoryFormatting  = "formatting"
)

// Validation constants for defensive API input handling.
const (
	MaxPayloadBytes = 50 * 1024 // 50 KB
	MinWordCount    = 5
)

// Sentinel errors for domain-level validation and pipeline failures.
var (
	ErrEmptyResume         = errors.New("resume text cannot be empty")
	ErrEmptyJobDescription = errors.New("job description cannot be empty")
	ErrInvalidRole         = errors.New("invalid role profile")
	ErrPayloadTooLarge     = errors.New("request payload exceeds 50KB limit")
	ErrMinWordCount        = errors.New("input does not meet minimum word count")
	ErrInvalidJSON         = errors.New("invalid JSON request body")
	ErrNoAnalyzers         = errors.New("no analyzers registered in pipeline")
)

// AppError provides structured HTTP error metadata with machine-readable codes.
type AppError struct {
	Code       string `json:"code"`
	Message    string `json:"message"`
	Details    string `json:"details,omitempty"`
	StatusCode int    `json:"-"`
	Err        error  `json:"-"`
}

func (e *AppError) Error() string {
	if e.Details != "" {
		return fmt.Sprintf("%s: %s (%s)", e.Code, e.Message, e.Details)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *AppError) Unwrap() error {
	return e.Err
}

// NewBadRequestError constructs a structured 400 Bad Request AppError.
func NewBadRequestError(code, message, details string, cause error) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		Details:    details,
		StatusCode: http.StatusBadRequest,
		Err:        cause,
	}
}

// ValidRoles returns all supported role profiles in display order.
func ValidRoles() []RoleProfile {
	return []RoleProfile{
		RoleSoftwareEngineering,
		RoleDataScience,
		RoleProductManagement,
	}
}

// IsValidRole checks whether the supplied role matches a supported RoleProfile.
func IsValidRole(role RoleProfile) bool {
	switch role {
	case RoleSoftwareEngineering, RoleDataScience, RoleProductManagement:
		return true
	default:
		return false
	}
}

// AnalyzeRequest is the inbound JSON DTO for POST /api/analyze.
type AnalyzeRequest struct {
	ResumeText     string      `json:"resumeText"`
	JobDescription string      `json:"jobDescription"`
	Role           RoleProfile `json:"role"`
}

// RuleResult holds the normalized output from a single pluggable Analyzer.
type RuleResult struct {
	RuleName      string         `json:"ruleName"`
	Category      string         `json:"category"`
	Score         float64        `json:"score"`
	Weight        float64        `json:"weight"`
	WeightedScore float64        `json:"weightedScore"`
	Matched       []string       `json:"matched,omitempty"`
	Missing       []string       `json:"missing,omitempty"`
	Warnings      []string       `json:"warnings,omitempty"`
	Suggestions   []string       `json:"suggestions,omitempty"`
	Metadata      map[string]any `json:"metadata,omitempty"`
	DurationMs    int64          `json:"durationMs"`
	Error         string         `json:"error,omitempty"`
}

// ChecklistItem represents one concrete rewrite or improvement action for the candidate.
type ChecklistItem struct {
	ID          string `json:"id"`
	Category    string `json:"category"`
	Priority    string `json:"priority"` // "high", "medium", "low"
	Title       string `json:"title"`
	Description string `json:"description"`
	Completed   bool   `json:"completed"`
}

// ATSReport is the final aggregated response constructed by ATSReportBuilder.
type ATSReport struct {
	OverallScore       float64            `json:"overallScore"`
	Grade              string             `json:"grade"`
	Role               RoleProfile        `json:"role"`
	Weights            map[string]float64 `json:"weights"`
	CategoryScores     map[string]float64 `json:"categoryScores"`
	RuleResults        []RuleResult       `json:"ruleResults"`
	MatchedKeywords    []string           `json:"matchedKeywords"`
	MissingKeywords    []string           `json:"missingKeywords"`
	MatchedSkills      []string           `json:"matchedSkills"`
	MissingSkills      []string           `json:"missingSkills"`
	WeakBulletWarnings []string           `json:"weakBulletWarnings"`
	FormatWarnings     []string           `json:"formatWarnings"`
	Checklist          []ChecklistItem    `json:"checklist"`
	MarkdownReport     string             `json:"markdownReport"`
	AnalyzedAt         string             `json:"analyzedAt"`
	ProcessingTimeMs   int64              `json:"processingTimeMs"`
}

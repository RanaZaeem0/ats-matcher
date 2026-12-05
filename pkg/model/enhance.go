package model

// EnhanceRequest is the inbound JSON DTO for POST /api/enhance.
type EnhanceRequest struct {
	ResumeText     string      `json:"resumeText"`
	JobDescription string      `json:"jobDescription"`
	Role           RoleProfile `json:"role"`
	TargetScore    float64     `json:"targetScore,omitempty"`
	MaxIterations  int         `json:"maxIterations,omitempty"`
}

// EnhanceAttempt captures one scored draft produced during the optimization loop.
type EnhanceAttempt struct {
	Iteration    int       `json:"iteration"`
	OverallScore float64   `json:"overallScore"`
	Grade        string    `json:"grade"`
	ResumeText   string    `json:"resumeText"`
	Applied      bool      `json:"applied"`
	Report       ATSReport `json:"report"`
}

// EnhanceResponse is the payload returned by POST /api/enhance.
type EnhanceResponse struct {
	OriginalScore     float64          `json:"originalScore"`
	OriginalGrade     string           `json:"originalGrade"`
	BestScore         float64          `json:"bestScore"`
	BestGrade         string           `json:"bestGrade"`
	Improved          bool             `json:"improved"`
	TargetScore       float64          `json:"targetScore"`
	TargetReached     bool             `json:"targetReached"`
	Iterations        int              `json:"iterations"`
	Model             string           `json:"model"`
	Provider          string           `json:"provider"`
	RewrittenResume   string           `json:"rewrittenResume"`
	RemainingSkills   []string         `json:"remainingSkills"`
	RemainingKeywords []string         `json:"remainingKeywords"`
	Attempts          []EnhanceAttempt `json:"attempts"`
	Original          ATSReport        `json:"original"`
	Best              ATSReport        `json:"best"`
	ProcessingTimeMs  int64            `json:"processingTimeMs"`
}

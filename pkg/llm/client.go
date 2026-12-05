package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// geminiBaseURL is Gemini's OpenAI-compatible root; the client appends
// /chat/completions, giving .../v1beta/openai/chat/completions.
const geminiBaseURL = "https://generativelanguage.googleapis.com/v1beta/openai"

// defaultModel balances rewrite quality against latency.
const defaultModel = "gemini-3.6-flash"

const (
	defaultTimeout     = 110 * time.Second
	maxResponseBytes   = 2 << 20 // 2 MB
	defaultMaxTokens   = 4096
	defaultTemperature = 0.25
)

// Config configures an OpenAI-compatible Gemini chat client.
type Config struct {
	APIKey      string
	BaseURL     string
	Model       string
	MaxTokens   int
	Temperature float64
	Timeout     time.Duration
}

// ConfigFromEnv reads credentials and overrides from the process environment.
func ConfigFromEnv() Config {
	cfg := Config{
		APIKey:      firstNonEmpty(os.Getenv("GEMINI_API_KEY"), os.Getenv("GOOGLE_API_KEY")),
		BaseURL:     firstNonEmpty(os.Getenv("GEMINI_API_BASE_URL"), geminiBaseURL),
		Model:       firstNonEmpty(os.Getenv("GEMINI_MODEL"), defaultModel),
		MaxTokens:   defaultMaxTokens,
		Temperature: defaultTemperature,
		Timeout:     defaultTimeout,
	}

	// A placeholder key is worse than none: it fails auth confusingly.
	if !isRealKey(cfg.APIKey) {
		cfg.APIKey = ""
	}
	return cfg
}

var placeholderMarkers = []string{
	"youractual", "your_key", "yourkey", "your-api-key", "yourapikey",
	"placeholder", "changeme", "replaceme", "replace-me", "example",
	"dummy", "xxxx",
}

// isRealKey reports whether a configured value looks like a genuine credential
// rather than a template value copied from a sample file.
func isRealKey(key string) bool {
	k := strings.ToLower(strings.TrimSpace(key))
	if k == "" {
		return false
	}
	for _, marker := range placeholderMarkers {
		if strings.Contains(k, marker) {
			return false
		}
	}
	return true
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

// ErrNotConfigured is returned when no API key is available.
var ErrNotConfigured = errors.New("GEMINI_API_KEY is not configured")

// APIError carries the upstream HTTP status and message for clean handler mapping.
type APIError struct {
	Status  int
	Code    string
	Message string
}

func (e *APIError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("gemini api %d (%s): %s", e.Status, e.Code, e.Message)
	}
	return fmt.Sprintf("gemini api %d: %s", e.Status, e.Message)
}

// Client is a minimal OpenAI-compatible chat client for Gemini.
type Client struct {
	cfg        Config
	httpClient *http.Client
}

// NewClient constructs a Client, falling back to sane defaults for blank fields.
func NewClient(cfg Config) *Client {
	if cfg.BaseURL == "" {
		cfg.BaseURL = geminiBaseURL
	}
	cfg.BaseURL = strings.TrimRight(cfg.BaseURL, "/")
	if cfg.Model == "" {
		cfg.Model = defaultModel
	}
	if cfg.MaxTokens <= 0 {
		cfg.MaxTokens = defaultMaxTokens
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = defaultTimeout
	}
	return &Client{
		cfg:        cfg,
		httpClient: &http.Client{Timeout: cfg.Timeout},
	}
}

// NewClientFromEnv constructs a Client from environment configuration.
func NewClientFromEnv() *Client {
	return NewClient(ConfigFromEnv())
}

// Configured reports whether an API key is available to make requests.
func (c *Client) Configured() bool {
	return strings.TrimSpace(c.cfg.APIKey) != ""
}

// Model returns the resolved model id.
func (c *Client) Model() string {
	return c.cfg.Model
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model       string        `json:"model"`
	Messages    []chatMessage `json:"messages"`
	Temperature float64       `json:"temperature"`
	MaxTokens   int           `json:"max_tokens"`
}

type chatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
		Type    string `json:"type"`
		Code    string `json:"code"`
	} `json:"error"`
}

// Complete sends a single system+user turn and returns the assistant's text.
func (c *Client) Complete(ctx context.Context, system, user string) (string, error) {
	if !c.Configured() {
		return "", ErrNotConfigured
	}

	body, err := json.Marshal(chatRequest{
		Model: c.cfg.Model,
		Messages: []chatMessage{
			{Role: "system", Content: system},
			{Role: "user", Content: user},
		},
		Temperature: c.cfg.Temperature,
		MaxTokens:   c.cfg.MaxTokens,
	})
	if err != nil {
		return "", fmt.Errorf("encode chat request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.BaseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("build chat request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("call gemini api: %w", err)
	}
	defer resp.Body.Close()

	limited := io.LimitReader(resp.Body, maxResponseBytes)
	payload, err := io.ReadAll(limited)
	if err != nil {
		return "", fmt.Errorf("read gemini response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", decodeAPIError(resp.StatusCode, payload)
	}

	var out chatResponse
	if err := json.Unmarshal(payload, &out); err != nil {
		return "", fmt.Errorf("decode gemini response: %w", err)
	}
	if out.Error != nil && out.Error.Message != "" {
		return "", &APIError{Status: resp.StatusCode, Code: out.Error.Code, Message: out.Error.Message}
	}
	if len(out.Choices) == 0 {
		return "", errors.New("gemini api returned no choices")
	}

	content := strings.TrimSpace(out.Choices[0].Message.Content)
	if content == "" {
		return "", errors.New("gemini api returned an empty completion")
	}
	return content, nil
}

// decodeAPIError understands Gemini's array envelope (a one-element array with a
// numeric code and string status) as well as the standard object envelope.
func decodeAPIError(status int, payload []byte) error {
	type errDetail struct {
		Message string          `json:"message"`
		Type    string          `json:"type"`
		Code    json.RawMessage `json:"code"`
		Status  string          `json:"status"`
	}

	apiErr := &APIError{Status: status, Message: http.StatusText(status)}

	// Try an object envelope first, then Gemini's array envelope.
	var obj struct {
		Error *errDetail `json:"error"`
	}
	var detail *errDetail
	if err := json.Unmarshal(payload, &obj); err == nil && obj.Error != nil {
		detail = obj.Error
	} else {
		var arr []struct {
			Error *errDetail `json:"error"`
		}
		if err := json.Unmarshal(payload, &arr); err == nil && len(arr) > 0 {
			detail = arr[0].Error
		}
	}

	if detail != nil {
		if detail.Message != "" {
			apiErr.Message = detail.Message
		}
		apiErr.Code = firstNonEmpty(detail.Type, detail.Status, jsonScalarString(detail.Code))
		return apiErr
	}

	// Unrecognised shape: keep a trimmed body so the cause is not lost.
	if snippet := strings.TrimSpace(string(payload)); snippet != "" {
		if len(snippet) > 300 {
			snippet = snippet[:300] + "..."
		}
		apiErr.Message = snippet
	}
	return apiErr
}

// jsonScalarString renders a JSON string or number as a plain string.
func jsonScalarString(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return s
	}
	return strings.Trim(string(raw), `"`)
}

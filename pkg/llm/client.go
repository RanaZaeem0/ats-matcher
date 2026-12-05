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

// Provider selects the upstream API wire/endpoint family.
type Provider string

const (
	// ProviderCommandCode is the Command Code Provider API (OpenAI-compatible).
	ProviderCommandCode Provider = "commandcode"
	// ProviderGemini is Google Gemini's OpenAI-compatible endpoint.
	ProviderGemini Provider = "gemini"
)

// DefaultBaseURL points at the Command Code Provider API, which speaks the OpenAI
// Chat Completions wire format.
const DefaultBaseURL = "https://api.commandcode.ai/provider/v1"

// GeminiBaseURL is Gemini's OpenAI-compatible root; the client appends
// /chat/completions, giving .../v1beta/openai/chat/completions.
const GeminiBaseURL = "https://generativelanguage.googleapis.com/v1beta/openai"

// DefaultModel is a fast, low-cost model that keeps resume rewriting affordable.
const DefaultModel = "deepseek/deepseek-v4.1-flash"

// DefaultGeminiModel balances rewrite quality against latency on the free/paid Gemini tiers.
const DefaultGeminiModel = "gemini-3.6-flash"

const (
	defaultTimeout     = 110 * time.Second
	maxResponseBytes   = 2 << 20 // 2 MB
	defaultMaxTokens   = 4096
	defaultTemperature = 0.25
)

// Config configures an OpenAI-compatible chat client.
type Config struct {
	Provider    Provider
	APIKey      string
	BaseURL     string
	Model       string
	MaxTokens   int
	Temperature float64
	Timeout     time.Duration
}

// ConfigFromEnv reads credentials and overrides from the process environment.
// It prefers an explicit GEMINI_API_KEY, otherwise falls back to
// COMMAND_CODE_API_KEY. Gemini keys are recognised by their "AQ." prefix so a
// pasted Gemini key still routes to Gemini.
func ConfigFromEnv() Config {
	geminiKey := firstNonEmpty(os.Getenv("GEMINI_API_KEY"), os.Getenv("GOOGLE_API_KEY"))
	cmdKey := os.Getenv("COMMAND_CODE_API_KEY")

	cfg := Config{
		MaxTokens:   defaultMaxTokens,
		Temperature: defaultTemperature,
		Timeout:     defaultTimeout,
	}

	switch {
	case isRealKey(geminiKey):
		cfg.Provider = ProviderGemini
		cfg.APIKey = strings.TrimSpace(geminiKey)
	case isGeminiKey(cmdKey) && isRealKey(cmdKey):
		cfg.Provider = ProviderGemini
		cfg.APIKey = strings.TrimSpace(cmdKey)
	default:
		cfg.Provider = ProviderCommandCode
		cfg.APIKey = strings.TrimSpace(cmdKey)
	}

	explicitProvider := strings.TrimSpace(os.Getenv("LLM_PROVIDER"))
	if explicitProvider != "" {
		cfg.Provider = Provider(strings.ToLower(explicitProvider))
	}

	if cfg.Provider == ProviderGemini {
		// A placeholder key is worse than none: it fails auth confusingly.
		if !isRealKey(cfg.APIKey) {
			cfg.APIKey = ""
		}
		cfg.BaseURL = firstNonEmpty(os.Getenv("GEMINI_API_BASE_URL"), GeminiBaseURL)
		cfg.Model = firstNonEmpty(os.Getenv("GEMINI_MODEL"), DefaultGeminiModel)
	} else {
		cfg.BaseURL = firstNonEmpty(os.Getenv("COMMAND_CODE_API_BASE_URL"), DefaultBaseURL)
		cfg.Model = firstNonEmpty(os.Getenv("COMMAND_CODE_MODEL"), DefaultModel)
	}

	cfg.BaseURL = strings.TrimSpace(cfg.BaseURL)
	cfg.Model = strings.TrimSpace(cfg.Model)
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

func isGeminiKey(key string) bool {
	k := strings.TrimSpace(key)
	return strings.HasPrefix(k, "AQ.") || strings.HasPrefix(k, "AIza")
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
var ErrNotConfigured = errors.New("no LLM API key is configured")

// APIError carries the upstream HTTP status and message for clean handler mapping.
type APIError struct {
	Status  int
	Code    string
	Message string
}

func (e *APIError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("LLM api %d (%s): %s", e.Status, e.Code, e.Message)
	}
	return fmt.Sprintf("LLM api %d: %s", e.Status, e.Message)
}

// Client is a minimal OpenAI-compatible chat client for Gemini or Command Code.
type Client struct {
	cfg        Config
	httpClient *http.Client
}

// NewClient constructs a Client, falling back to sane defaults for blank fields.
func NewClient(cfg Config) *Client {
	if cfg.Provider == "" {
		cfg.Provider = ProviderCommandCode
	}
	if cfg.BaseURL == "" {
		if cfg.Provider == ProviderGemini {
			cfg.BaseURL = GeminiBaseURL
		} else {
			cfg.BaseURL = DefaultBaseURL
		}
	}
	cfg.BaseURL = strings.TrimRight(cfg.BaseURL, "/")
	if cfg.Model == "" {
		if cfg.Provider == ProviderGemini {
			cfg.Model = DefaultGeminiModel
		} else {
			cfg.Model = DefaultModel
		}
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

// ProviderName returns the resolved provider id ("commandcode" or "gemini").
func (c *Client) ProviderName() string {
	return string(c.cfg.Provider)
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
	// Gemini's OpenAI-compatible endpoint also accepts its native API-key header;
	// sending both keeps a plain Gemini key working without a Bearer dependency.
	if c.cfg.Provider == ProviderGemini {
		req.Header.Set("x-goog-api-key", c.cfg.APIKey)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("call LLM api: %w", err)
	}
	defer resp.Body.Close()

	limited := io.LimitReader(resp.Body, maxResponseBytes)
	payload, err := io.ReadAll(limited)
	if err != nil {
		return "", fmt.Errorf("read LLM response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", decodeAPIError(resp.StatusCode, payload)
	}

	var out chatResponse
	if err := json.Unmarshal(payload, &out); err != nil {
		return "", fmt.Errorf("decode LLM response: %w", err)
	}
	if out.Error != nil && out.Error.Message != "" {
		return "", &APIError{Status: resp.StatusCode, Code: out.Error.Code, Message: out.Error.Message}
	}
	if len(out.Choices) == 0 {
		return "", errors.New("LLM api returned no choices")
	}

	content := strings.TrimSpace(out.Choices[0].Message.Content)
	if content == "" {
		return "", errors.New("LLM api returned an empty completion")
	}
	return content, nil
}

// decodeAPIError understands both OpenAI-style envelopes (`{"error":{...}}`) and
// Gemini-style ones (a one-element array with a numeric code + string status).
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

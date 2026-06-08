package llmclient

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type LLMChange struct {
	FilePath   string `json:"file_path"`
	NewContent string `json:"new_content"`
	Reason     string `json:"reason"`
}

type LLMResponse struct {
	Changes []LLMChange `json:"changes"`
}

type AnalysisRequest struct {
	FilePath string `json:"file_path"`
	Content  string `json:"content"`
}

type Client struct {
	BaseURL    string
	Model      string
	HTTPClient *http.Client
}

type ollamaRequest struct {
	Model    string          `json:"model"`
	Format   string          `json:"format"`
	Stream   bool            `json:"stream"`
	Messages []ollamaMessage `json:"messages"`
}

type ollamaMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ollamaResponse struct {
	// 將 LLM 回傳的 json 放在 content 或直接整個 body 當 JSON
	Message struct {
		Content string `json:"content"`
	} `json:"message"`
}

// NewClient 建立一個新的 LLM Client。
func NewClient(baseURL, model string) *Client {
	return &Client{
		BaseURL: baseURL,
		Model:   model,
		HTTPClient: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

// Analyze 將單一檔案內容送給 LLM，取得建議修改。
func (c *Client) Analyze(req AnalysisRequest) (*LLMResponse, error) {
	if c.BaseURL == "" {
		return nil, errors.New("BaseURL is empty")
	}
	if c.Model == "" {
		return nil, errors.New("Model is empty")
	}

	prompt := buildPrompt(req)

	payload := ollamaRequest{
		Model:  c.Model,
		Format: "json",
		Stream: false,
		Messages: []ollamaMessage{
			{
				Role: "system",
				Content: "You are a code review assistant. " +
					"Read the provided file content and suggest improvements. " +
					"Respond ONLY with JSON following the given schema.",
			},
			{
				Role:    "user",
				Content: prompt,
			},
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	url := strings.TrimRight(c.BaseURL, "/") + "/api/chat"
	httpReq, err := http.NewRequest("POST", url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("http request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(raw))
	}

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	cleaned, err := extractAndCleanJSON(raw)
	if err != nil {
		return nil, fmt.Errorf("failed to clean json: %w", err)
	}

	var llmResp LLMResponse
	if err := json.Unmarshal(cleaned, &llmResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal LLMResponse: %w", err)
	}

	return &llmResp, nil
}

// buildPrompt 將檔案內容包裝成給 LLM 的指示。
func buildPrompt(req AnalysisRequest) string {
	var b strings.Builder
	b.WriteString("File path: ")
	b.WriteString(req.FilePath)
	b.WriteString("\n")
	b.WriteString("Content:\n")
	b.WriteString("```")
	b.WriteString("\n")
	b.WriteString(req.Content)
	b.WriteString("\n")
	b.WriteString("```")
	b.WriteString("\n\n")
	b.WriteString("Please respond with JSON in the following format:\n")
	b.WriteString(`{"changes":[{"file_path":"...","new_content":"...","reason":"..."}]}`)
	return b.String()
}

// extractAndCleanJSON 從 Ollama 回應中抽取並修整 JSON。
func extractAndCleanJSON(raw []byte) ([]byte, error) {
	s := strings.TrimSpace(string(raw))

	// 優先嘗試解析成 ollamaResponse，以 message.content 為主
	var oResp ollamaResponse
	if err := json.Unmarshal(raw, &oResp); err == nil && strings.TrimSpace(oResp.Message.Content) != "" {
		s = oResp.Message.Content
	}

	// 去掉可能的 code fence，例如 ```json ... ```
	s = stripCodeFences(s)

	// 擷取第一個 { 到最後一個 }
	start := strings.Index(s, "{")
	end := strings.LastIndex(s, "}")
	if start == -1 || end == -1 || end <= start {
		return nil, fmt.Errorf("no json object found in response: %s", s)
	}
	s = s[start : end+1]

	// 嘗試先直接 Unmarshal，如果成功就直接回傳
	var tmp map[string]any
	if err := json.Unmarshal([]byte(s), &tmp); err == nil {
		return []byte(s), nil
	}

	// 否則嘗試簡單移除尾逗號
	s = removeTrailingCommas(s)

	// 再試一次 Unmarshal，如果還是失敗，就回報錯誤
	if err := json.Unmarshal([]byte(s), &tmp); err != nil {
		return nil, fmt.Errorf("failed to decode cleaned json: %w; content: %s", err, s)
	}

	return []byte(s), nil
}

func stripCodeFences(s string) string {
	s = strings.TrimSpace(s)

	// 移除開頭的 ``` 或 ```json
	if strings.HasPrefix(s, "```") {
		s = strings.TrimPrefix(s, "```")
		s = strings.TrimSpace(s)
		if strings.HasPrefix(strings.ToLower(s), "json") {
			s = s[4:] // 去掉 'json'
		}
	}

	// 移除結尾的 ```
	if strings.HasSuffix(s, "```") {
		s = strings.TrimSuffix(s, "```")
	}

	return strings.TrimSpace(s)
}

// removeTrailingCommas 嘗試從 JSON 字串中移除尾逗號。
// 它會移除「逗號後只有空白與右括號(]或})」這類 pattern 的逗號，
// 並盡力避免修改字串常值中的逗號。
func removeTrailingCommas(s string) string {
	var b strings.Builder
	inString := false
	escape := false

	// 將字串轉成 rune，以處理多位元組字元
	runes := []rune(s)
	n := len(runes)

	for i := 0; i < n; i++ {
		ch := runes[i]

		if inString {
			b.WriteRune(ch)
			if escape {
				escape = false
			} else if ch == '\\' {
				escape = true
			} else if ch == '"' {
				inString = false
			}
			continue
		}

		if ch == '"' {
			inString = true
			b.WriteRune(ch)
			continue
		}

		if ch == ',' {
			// 向後看，是否只有空白然後是 ] 或 }
			j := i + 1
			for j < n && (runes[j] == ' ' || runes[j] == '\t' || runes[j] == '\n' || runes[j] == '\r') {
				j++
			}
			if j < n && (runes[j] == ']' || runes[j] == '}') {
				// 跳過這個逗號，不寫入 builder
				continue
			}
		}

		b.WriteRune(ch)
	}

	return b.String()
}

package llmclient

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAnalyze_FixesTrailingCommaJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("expected POST, got %s", r.Method)
		}

		var reqBody map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
			t.Fatalf("failed to decode request body: %v", err)
		}
		if reqBody["model"] != "test-model" {
			t.Fatalf("expected model test-model, got %v", reqBody["model"])
		}
		if reqBody["format"] != "json" {
			t.Fatalf("expected format json, got %v", reqBody["format"])
		}

		content := `{
  "changes": [
    {
      "file_path": "test.js",
      "new_content": "console.log('fixed');",
      "reason": "fix issue",
    }
  ],
}`

		resp := map[string]any{
			"message": map[string]any{
				"content": content,
			},
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(resp); err != nil {
			t.Fatalf("failed to encode response: %v", err)
		}
	}))
	defer srv.Close()

	client := NewClient(srv.URL, "test-model")
	req := AnalysisRequest{
		FilePath: "test.js",
		Content:  "console.log('test');",
	}

	resp, err := client.Analyze(req)
	if err != nil {
		t.Fatalf("Analyze failed: %v", err)
	}

	if resp == nil {
		t.Fatal("expected non-nil response")
	}

	if len(resp.Changes) != 1 {
		t.Fatalf("expected 1 change, got %d", len(resp.Changes))
	}

	change := resp.Changes[0]

	if change.FilePath != "test.js" {
		t.Errorf("expected file_path test.js, got %s", change.FilePath)
	}
	if change.NewContent != "console.log('fixed');" {
		t.Errorf("unexpected new_content: %s", change.NewContent)
	}
	if change.Reason != "fix issue" {
		t.Errorf("unexpected reason: %s", change.Reason)
	}
}

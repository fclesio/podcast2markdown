package llm

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"
)

const DefaultURL = "http://localhost:11434"

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model    string        `json:"model"`
	Messages []chatMessage `json:"messages"`
	Stream   bool          `json:"stream"`
}

type chatResponse struct {
	Choices []struct {
		Message chatMessage `json:"message"`
	} `json:"choices"`
	Response string `json:"response"`
}

const systemPrompt = `You are a transcript editor. Clean up speech-to-text output.

The transcript may be in any of these languages: English, Portuguese (Brazilian), or German.
Detect the language automatically and apply language-appropriate rules.

STRICT RULES:
- Fix punctuation and capitalization only.
- Remove filler words:
  - English: uh, um, you know, like, basically, actually, so, right, I mean
  - Portuguese (BR): ne, tipo, assim, basicamente, sabe, na verdade, ue, ai, entao
  - German: ah, ehm, also, sozusagen, quasi, irgendwie, halt, ne, ja genau
- Remove exact word repetitions.
- Do NOT paraphrase, expand, summarise, translate, or invent any content.
- Do NOT add commentary, preamble, or explanations.
- Return the cleaned text only, starting with the first word.`

var rePreamble = regexp.MustCompile(`(?i)^(here (is|are|'s) (the |a )?(cleaned(-up)?|revised|formatted|polished|corrected|updated|improved|final|following) (transcript|text|version|paragraph|passage|content)[:\.]?\s*\n?["']?)+`)
var reTrailer = regexp.MustCompile(`(?i)\n+(i (removed|cleaned|fixed|changed|corrected|made)[^\n]*\n?)+$`)

func stripPreamble(s string) string {
	s = rePreamble.ReplaceAllString(s, "")
	s = reTrailer.ReplaceAllString(s, "")
	s = strings.Trim(s, `"`)
	return strings.TrimSpace(s)
}

// Clean sends a transcript paragraph to a local Ollama server.
// baseURL empty -> DefaultURL.
func Clean(model, baseURL, text string) (string, error) {
	if baseURL == "" {
		baseURL = DefaultURL
	}
	url := baseURL + "/v1/chat/completions"

	body, _ := json.Marshal(chatRequest{
		Model: model,
		Messages: []chatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: text},
		},
		Stream: false,
	})

	client := &http.Client{Timeout: 120 * time.Second}
	resp, err := client.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("ollama: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("ollama returned %d", resp.StatusCode)
	}

	var result chatResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("ollama decode: %w", err)
	}
	raw := ""
	if len(result.Choices) > 0 {
		raw = result.Choices[0].Message.Content
	} else if result.Response != "" {
		raw = result.Response
	}
	if raw == "" {
		return text, nil
	}
	return stripPreamble(raw), nil
}

// Check confirms, before any transcription starts, that the Ollama server
// answers and has the model, so a typo or a stopped server is reported at
// once instead of being noticed after a long transcription.
// baseURL empty -> DefaultURL.
func Check(model, baseURL string) error {
	if baseURL == "" {
		baseURL = DefaultURL
	}
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(baseURL + "/api/tags")
	if err != nil {
		return fmt.Errorf("ollama is not answering at %s (start it with `ollama serve`): %w", baseURL, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ollama at %s returned %d", baseURL, resp.StatusCode)
	}
	var tags struct {
		Models []struct {
			Name string `json:"name"`
		} `json:"models"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tags); err != nil {
		return fmt.Errorf("ollama model list: %w", err)
	}
	want := model
	if !strings.Contains(want, ":") {
		want += ":latest"
	}
	for _, m := range tags.Models {
		if m.Name == model || m.Name == want {
			return nil
		}
	}
	return fmt.Errorf("ollama has no model %q (get it with `ollama pull %s`)", model, model)
}

package llm

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCheck(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"models":[{"name":"llama3.2:3b"},{"name":"mistral:latest"}]}`))
	}))
	defer srv.Close()

	for _, m := range []string{"llama3.2:3b", "mistral", "mistral:latest"} {
		if err := Check(m, srv.URL); err != nil {
			t.Errorf("Check(%q) = %v, want nil", m, err)
		}
	}
	if err := Check("llama3.2", srv.URL); err == nil || !strings.Contains(err.Error(), "ollama pull") {
		t.Errorf("missing model: got %v", err)
	}
}

func TestCheckServerDown(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close()
	if err := Check("llama3.2:3b", url); err == nil || !strings.Contains(err.Error(), "ollama serve") {
		t.Errorf("server down: got %v", err)
	}
}

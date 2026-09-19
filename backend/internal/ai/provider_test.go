package ai

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestDoPostUsesConfiguredTimeoutClient(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(50 * time.Millisecond)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	originalClient := httpClient
	httpClient = &http.Client{Timeout: 10 * time.Millisecond}
	t.Cleanup(func() { httpClient = originalClient })

	var result map[string]bool
	err := doPost(server.URL, "test-key", map[string]string{"message": "hello"}, &result)
	if err == nil {
		t.Fatal("doPost should time out when the configured HTTP client deadline expires")
	}
	if !strings.Contains(err.Error(), "Client.Timeout") {
		t.Fatalf("doPost error = %v, want client timeout error", err)
	}
}

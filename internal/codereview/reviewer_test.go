package codereview

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCollectDiffRequiresChanges(t *testing.T) {
	_, err := CollectDiff(DiffOptions{Staged: true})
	if err == nil {
		t.Fatal("expected error when no staged changes exist")
	}
	if !strings.Contains(err.Error(), "no changes found") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestReviewerReview(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"choices":[{"message":{"role":"assistant","content":"## Summary\nLooks good.\n\n## Verdict\nAPPROVE"}}]
		}`))
	}))
	defer server.Close()

	reviewer := NewReviewer(Config{
		BaseURL: server.URL,
		Model:   "test-model",
	})

	review, err := reviewer.Review(context.Background(), "Branch: master", "+func main() {}")
	if err != nil {
		t.Fatalf("Review returned error: %v", err)
	}
	if !strings.Contains(review, "APPROVE") {
		t.Fatalf("unexpected review: %q", review)
	}
}

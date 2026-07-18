package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/dguajardo/tour-go/internal/codereview"
)

func main() {
	var (
		staged   = flag.Bool("staged", false, "review staged changes only")
		baseRef  = flag.String("base", "", "base ref for diff (e.g. origin/master)")
		headRef  = flag.String("head", "", "head ref for diff (default: HEAD)")
		files    = flag.String("files", "", "comma-separated file paths to review")
		model    = flag.String("model", envOr("CODE_REVIEW_MODEL", "llama3.2"), "model name")
		baseURL  = flag.String("api-url", envOr("CODE_REVIEW_API_URL", "http://localhost:11434"), "OpenAI-compatible API base URL")
		apiKey   = flag.String("api-key", envOr("CODE_REVIEW_API_KEY", ""), "API key (optional for local Ollama)")
		timeout  = flag.Duration("timeout", 2*time.Minute, "request timeout")
		noCtx    = flag.Bool("no-context", false, "skip branch and commit context")
	)
	flag.Parse()

	fileList := splitCSV(*files)

	diff, err := codereview.CollectDiff(codereview.DiffOptions{
		Staged:  *staged,
		BaseRef: *baseRef,
		HeadRef: *headRef,
		Files:   fileList,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "codereview: %v\n", err)
		os.Exit(1)
	}

	repoContext := "Not provided."
	if !*noCtx {
		ctxText, ctxErr := codereview.RepoContext()
		if ctxErr != nil {
			fmt.Fprintf(os.Stderr, "codereview: warning: %v\n", ctxErr)
		} else {
			repoContext = ctxText
		}
	}

	reviewer := codereview.NewReviewer(codereview.Config{
		BaseURL: *baseURL,
		APIKey:  *apiKey,
		Model:   *model,
		Timeout: *timeout,
	})

	review, err := reviewer.Review(context.Background(), repoContext, diff)
	if err != nil {
		fmt.Fprintf(os.Stderr, "codereview: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(review)
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func splitCSV(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

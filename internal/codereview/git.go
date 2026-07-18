package codereview

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// DiffOptions controls which changes are collected from git.
type DiffOptions struct {
	Staged   bool
	BaseRef  string
	HeadRef  string
	Files    []string
	MaxBytes int
}

// CollectDiff returns a unified diff for the requested scope.
func CollectDiff(opts DiffOptions) (string, error) {
	args := []string{"diff", "--no-color"}

	if opts.Staged {
		args = append(args, "--cached")
	} else if opts.BaseRef != "" {
		head := opts.HeadRef
		if head == "" {
			head = "HEAD"
		}
		args = append(args, fmt.Sprintf("%s...%s", opts.BaseRef, head))
	}

	args = append(args, opts.Files...)

	out, err := exec.Command("git", args...).Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return "", fmt.Errorf("git diff failed: %s", strings.TrimSpace(string(exitErr.Stderr)))
		}
		return "", fmt.Errorf("git diff failed: %w", err)
	}

	diff := strings.TrimSpace(string(out))
	if diff == "" {
		return "", fmt.Errorf("no changes found for review")
	}

	maxBytes := opts.MaxBytes
	if maxBytes <= 0 {
		maxBytes = 120_000
	}
	if len(diff) > maxBytes {
		diff = diff[:maxBytes] + "\n\n... diff truncated for model context limit ..."
	}

	return diff, nil
}

// RepoContext returns branch and recent commit metadata for the review prompt.
func RepoContext() (string, error) {
	var buf bytes.Buffer

	branch, err := exec.Command("git", "rev-parse", "--abbrev-ref", "HEAD").Output()
	if err != nil {
		return "", fmt.Errorf("read current branch: %w", err)
	}

	logOut, err := exec.Command("git", "log", "-5", "--oneline").Output()
	if err != nil {
		return "", fmt.Errorf("read recent commits: %w", err)
	}

	buf.WriteString("Branch: ")
	buf.WriteString(strings.TrimSpace(string(branch)))
	buf.WriteString("\nRecent commits:\n")
	buf.WriteString(strings.TrimSpace(string(logOut)))

	return buf.String(), nil
}

package auth

import (
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

var (
	accountRegex = regexp.MustCompile(`account\s+([A-Za-z0-9_.-]+)`)
	scopeRegex   = regexp.MustCompile(`'([^']+)'`)
)

// Status describes the local gh CLI authentication state. Token is never
// included: it stays inside the backend process.
type Status struct {
	Authenticated   bool     `json:"authenticated"`
	Account         string   `json:"account"`
	Scopes          []string `json:"scopes"`
	ScopesKnown     bool     `json:"scopesKnown"`
	HasProjectScope bool     `json:"hasProjectScope"`
	Error           string   `json:"error,omitempty"`
}

// Runner abstracts gh CLI execution for tests.
type Runner func(ctx context.Context, args ...string) ([]byte, error)

func execRunner(ctx context.Context, args ...string) ([]byte, error) {
	cctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(cctx, "gh", args...)
	hideWindow(cmd)
	return cmd.CombinedOutput()
}

// LoadStatus inspects `gh auth status` using the real gh CLI.
func LoadStatus() Status {
	return loadStatus(context.Background(), execRunner)
}

func loadStatus(ctx context.Context, run Runner) Status {
	out, err := run(ctx, "auth", "status")
	text := string(out)
	st := ParseStatus(text)
	if err != nil && !st.Authenticated {
		st.Error = strings.TrimSpace(text)
		if st.Error == "" {
			st.Error = err.Error()
		}
	}
	return st
}

// ParseStatus parses the output of `gh auth status`.
func ParseStatus(text string) Status {
	st := Status{Scopes: []string{}}
	normalized := strings.ReplaceAll(text, "\r\n", "\n")

	if m := accountRegex.FindStringSubmatch(normalized); len(m) == 2 {
		st.Authenticated = true
		st.Account = m[1]
	}
	if !st.Authenticated && strings.Contains(normalized, "Logged in to") {
		st.Authenticated = true
	}

	for _, line := range strings.Split(normalized, "\n") {
		idx := strings.Index(line, "Token scopes:")
		if idx < 0 {
			continue
		}
		st.ScopesKnown = true
		rest := line[idx+len("Token scopes:"):]
		for _, m := range scopeRegex.FindAllStringSubmatch(rest, -1) {
			scope := strings.TrimSpace(m[1])
			if scope != "" {
				st.Scopes = append(st.Scopes, scope)
			}
		}
		st.HasProjectScope = hasProjectScope(st.Scopes)
	}

	return st
}

func hasProjectScope(scopes []string) bool {
	for _, s := range scopes {
		if s == "read:project" || s == "project" {
			return true
		}
	}
	return false
}

// Token returns the current gh CLI token. It must never be sent to the frontend.
func Token() (string, error) {
	return token(context.Background(), execRunner)
}

func token(ctx context.Context, run Runner) (string, error) {
	out, err := run(ctx, "auth", "token")
	if err != nil {
		return "", fmt.Errorf("gh auth token failed: %w: %s", err, strings.TrimSpace(string(out)))
	}
	tok := strings.TrimSpace(string(out))
	if tok == "" {
		return "", fmt.Errorf("gh auth token returned an empty token")
	}
	return tok, nil
}

package gh

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const defaultEndpoint = "https://api.github.com/graphql"
const defaultAPIBase = "https://api.github.com"

// GraphQLError is a single error entry returned by the GitHub GraphQL API.
type GraphQLError struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

// APIError aggregates GraphQL errors and/or an HTTP status code.
type APIError struct {
	Errors     []GraphQLError
	StatusCode int
}

func (e *APIError) Error() string {
	msgs := make([]string, 0, len(e.Errors))
	for _, er := range e.Errors {
		if er.Message != "" {
			msgs = append(msgs, er.Message)
		}
	}
	if len(msgs) == 0 {
		return fmt.Sprintf("github graphql error (status %d)", e.StatusCode)
	}
	return strings.Join(msgs, "; ")
}

// IsScopeError reports whether the failure is caused by missing token scopes
// (specifically read:project for Projects v2).
func (e *APIError) IsScopeError() bool {
	for _, er := range e.Errors {
		if er.Type == "INSUFFICIENT_SCOPES" || strings.Contains(er.Message, "read:project") {
			return true
		}
	}
	return false
}

// IsRateLimit reports whether the failure looks like an API rate limit.
func (e *APIError) IsRateLimit() bool {
	if e.StatusCode == http.StatusTooManyRequests {
		return true
	}
	if e.StatusCode == http.StatusForbidden {
		for _, er := range e.Errors {
			if strings.Contains(strings.ToLower(er.Message), "rate limit") {
				return true
			}
		}
	}
	for _, er := range e.Errors {
		m := strings.ToLower(er.Message)
		if strings.Contains(m, "rate limit") {
			return true
		}
	}
	return false
}

// Client is a minimal GitHub GraphQL v4 client.
type Client struct {
	token    string
	endpoint string
	apiBase  string
	http     *http.Client
}

// NewClient creates a GitHub client using the given token.
func NewClient(token string) *Client {
	return &Client{
		token:    token,
		endpoint: defaultEndpoint,
		apiBase:  defaultAPIBase,
		http:     &http.Client{Timeout: 60 * time.Second},
	}
}

type gqlEnvelope struct {
	Data   json.RawMessage `json:"data"`
	Errors []GraphQLError  `json:"errors"`
}

// Do executes a GraphQL query and decodes `data` into out.
func (c *Client) Do(ctx context.Context, query string, vars map[string]any, out any) error {
	if vars == nil {
		vars = map[string]any{}
	}
	payload, err := json.Marshal(map[string]any{"query": query, "variables": vars})
	if err != nil {
		return fmt.Errorf("encode graphql request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("build graphql request: %w", err)
	}
	req.Header.Set("Authorization", "bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "gh-dash-desktop")

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("github graphql request: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return fmt.Errorf("read graphql response: %w", err)
	}

	var env gqlEnvelope
	_ = json.Unmarshal(body, &env)
	if resp.StatusCode >= 400 || len(env.Errors) > 0 {
		return &APIError{Errors: env.Errors, StatusCode: resp.StatusCode}
	}
	if out != nil && len(env.Data) > 0 {
		if err := json.Unmarshal(env.Data, out); err != nil {
			return fmt.Errorf("decode graphql data: %w", err)
		}
	}
	return nil
}

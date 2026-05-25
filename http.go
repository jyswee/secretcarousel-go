package secretcarousel

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// doRequest executes an HTTP request and returns the raw response body.
// It maps non-2xx responses to typed errors.
func doRequest(ctx context.Context, httpClient *http.Client, method, reqURL string, headers map[string]string, body interface{}) ([]byte, error) {
	var bodyReader io.Reader
	if body != nil && (method == http.MethodPost || method == http.MethodPut) {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("secretcarousel: failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(data)
		headers["Content-Type"] = "application/json"
	}

	req, err := http.NewRequestWithContext(ctx, method, reqURL, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("secretcarousel: failed to create request: %w", err)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("secretcarousel: request failed: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("secretcarousel: failed to read response: %w", err)
	}

	if resp.StatusCode >= 400 {
		msg := extractErrorMessage(raw, resp.StatusCode)
		return nil, mapError(resp.StatusCode, raw, msg)
	}

	return raw, nil
}

// extractErrorMessage tries to pull a message from a JSON error body.
func extractErrorMessage(body []byte, statusCode int) string {
	var obj map[string]interface{}
	if err := json.Unmarshal(body, &obj); err == nil {
		if m, ok := obj["message"].(string); ok && m != "" {
			return m
		}
		if e, ok := obj["error"].(string); ok && e != "" {
			return e
		}
	}
	if s := strings.TrimSpace(string(body)); s != "" {
		return s
	}
	return fmt.Sprintf("HTTP %d", statusCode)
}

// buildURL constructs a full URL with optional query parameters.
func buildURL(base, path string, query map[string]string) string {
	u := base + path
	if len(query) == 0 {
		return u
	}
	params := url.Values{}
	for k, v := range query {
		if v != "" {
			params.Set(k, v)
		}
	}
	encoded := params.Encode()
	if encoded == "" {
		return u
	}
	return u + "?" + encoded
}

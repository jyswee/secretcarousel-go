package secretcarousel

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// Client is the SecretCarousel API client.
type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

// Option configures a Client.
type Option func(*Client)

// WithBaseURL sets the API base URL (default: http://localhost:6660).
func WithBaseURL(url string) Option {
	return func(c *Client) { c.baseURL = strings.TrimRight(url, "/") }
}

// WithHTTPClient sets a custom *http.Client.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) { c.httpClient = hc }
}

// NewClient creates a new SecretCarousel API client.
func NewClient(apiKey string, opts ...Option) *Client {
	c := &Client{
		apiKey:     apiKey,
		baseURL:    "http://localhost:6660",
		httpClient: http.DefaultClient,
	}
	for _, o := range opts {
		o(c)
	}
	return c
}

// request is the single internal HTTP path used by all public methods.
func (c *Client) request(ctx context.Context, method, path string, body interface{}, query map[string]string) ([]byte, error) {
	reqURL := buildURL(c.baseURL, path, query)
	headers := map[string]string{
		"X-API-Key": c.apiKey,
		"Accept":    "application/json",
	}
	return doRequest(ctx, c.httpClient, method, reqURL, headers, body)
}

// ─── Request / Response Types ───────────────────────────────────────────────

// Secret represents a secret returned by the API.
type Secret struct {
	ID          string `json:"_id"`
	Name        string `json:"name"`
	Value       string `json:"value,omitempty"`
	Environment string `json:"environment,omitempty"`
	Project     string `json:"project,omitempty"`
	CreatedAt   string `json:"createdAt,omitempty"`
	UpdatedAt   string `json:"updatedAt,omitempty"`
}

// SecretListResponse is the response from ListSecrets.
type SecretListResponse struct {
	Secrets []Secret `json:"secrets"`
	Total   int      `json:"total"`
}

// CreateSecretInput is the body for CreateSecret.
type CreateSecretInput struct {
	Name        string `json:"name"`
	Value       string `json:"value"`
	Environment string `json:"environment,omitempty"`
	Project     string `json:"project,omitempty"`
}

// UpdateSecretInput is the body for UpdateSecret.
type UpdateSecretInput struct {
	Name        string `json:"name,omitempty"`
	Value       string `json:"value,omitempty"`
	Environment string `json:"environment,omitempty"`
	Project     string `json:"project,omitempty"`
}

// PromoteInput is the body for PromoteSecrets.
type PromoteInput struct {
	SourceEnvironment string `json:"sourceEnvironment"`
	TargetEnvironment string `json:"targetEnvironment"`
	Project           string `json:"project,omitempty"`
}

// RotateOptions holds options for RotateSecret.
type RotateOptions struct {
	GenerateValue bool   `json:"generateValue,omitempty"`
	NewValue      string `json:"newValue,omitempty"`
	Length        int    `json:"length,omitempty"`
}

// RotationStatus is the response from GetRotationStatus.
type RotationStatus struct {
	SecretID      string `json:"secretId"`
	LastRotated   string `json:"lastRotated,omitempty"`
	RotationCount int    `json:"rotationCount"`
}

// AuditLog represents an audit log entry.
type AuditLog struct {
	ID           string `json:"_id"`
	Action       string `json:"action"`
	ResourceType string `json:"resourceType"`
	ResourceID   string `json:"resourceId,omitempty"`
	ActorType    string `json:"actorType,omitempty"`
	ActorID      string `json:"actorId,omitempty"`
	Timestamp    string `json:"timestamp,omitempty"`
}

// AuditLogResponse is the response from GetAuditLogs.
type AuditLogResponse struct {
	Logs  []AuditLog `json:"logs"`
	Total int        `json:"total"`
}

// CreateBackupInput is the body for CreateBackup.
type CreateBackupInput struct {
	Label string `json:"label,omitempty"`
}

// Backup represents a backup returned by the API.
type Backup struct {
	ID        string `json:"_id"`
	Filename  string `json:"filename"`
	CreatedAt string `json:"createdAt,omitempty"`
}

// BackupListResponse is the response from ListBackups.
type BackupListResponse struct {
	Backups []Backup `json:"backups"`
	Total   int      `json:"total"`
}

// ─── Secrets ────────────────────────────────────────────────────────────────

// ListSecrets retrieves secrets, optionally filtered by query parameters.
func (c *Client) ListSecrets(ctx context.Context, query map[string]string) (*SecretListResponse, error) {
	raw, err := c.request(ctx, http.MethodGet, "/api/v1/secrets", nil, query)
	if err != nil {
		return nil, err
	}
	var out SecretListResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("secretcarousel: failed to decode response: %w", err)
	}
	return &out, nil
}

// GetSecret retrieves a single secret by ID.
func (c *Client) GetSecret(ctx context.Context, id string) (*Secret, error) {
	raw, err := c.request(ctx, http.MethodGet, "/api/v1/secrets/"+id, nil, nil)
	if err != nil {
		return nil, err
	}
	var out Secret
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("secretcarousel: failed to decode response: %w", err)
	}
	return &out, nil
}

// CreateSecret creates a new secret.
func (c *Client) CreateSecret(ctx context.Context, input *CreateSecretInput) (*Secret, error) {
	raw, err := c.request(ctx, http.MethodPost, "/api/v1/secrets", input, nil)
	if err != nil {
		return nil, err
	}
	var out Secret
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("secretcarousel: failed to decode response: %w", err)
	}
	return &out, nil
}

// UpdateSecret updates an existing secret.
func (c *Client) UpdateSecret(ctx context.Context, id string, input *UpdateSecretInput) (*Secret, error) {
	raw, err := c.request(ctx, http.MethodPut, "/api/v1/secrets/"+id, input, nil)
	if err != nil {
		return nil, err
	}
	var out Secret
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("secretcarousel: failed to decode response: %w", err)
	}
	return &out, nil
}

// DeleteSecret deletes a secret by ID.
func (c *Client) DeleteSecret(ctx context.Context, id string) (json.RawMessage, error) {
	raw, err := c.request(ctx, http.MethodDelete, "/api/v1/secrets/"+id, nil, nil)
	if err != nil {
		return nil, err
	}
	return raw, nil
}

// ─── Export & Promotion ─────────────────────────────────────────────────────

// ExportEnv exports secrets as environment variables.
func (c *Client) ExportEnv(ctx context.Context, query map[string]string) (json.RawMessage, error) {
	raw, err := c.request(ctx, http.MethodGet, "/api/v1/secrets/export/env", nil, query)
	if err != nil {
		return nil, err
	}
	return raw, nil
}

// PromoteSecrets promotes secrets from one environment to another.
func (c *Client) PromoteSecrets(ctx context.Context, input *PromoteInput) (json.RawMessage, error) {
	raw, err := c.request(ctx, http.MethodPost, "/api/v1/secrets/promote", input, nil)
	if err != nil {
		return nil, err
	}
	return raw, nil
}

// ─── Rotation ───────────────────────────────────────────────────────────────

// RotateSecret triggers rotation for a secret.
func (c *Client) RotateSecret(ctx context.Context, id string, options *RotateOptions) (json.RawMessage, error) {
	body := map[string]interface{}{"options": options}
	raw, err := c.request(ctx, http.MethodPost, "/api/v1/rotation/secrets/"+id+"/rotate", body, nil)
	if err != nil {
		return nil, err
	}
	return raw, nil
}

// GetRotationStatus gets the rotation status for a secret.
func (c *Client) GetRotationStatus(ctx context.Context, id string) (*RotationStatus, error) {
	raw, err := c.request(ctx, http.MethodGet, "/api/v1/rotation/secrets/"+id+"/status", nil, nil)
	if err != nil {
		return nil, err
	}
	var out RotationStatus
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("secretcarousel: failed to decode response: %w", err)
	}
	return &out, nil
}

// ─── Audit ──────────────────────────────────────────────────────────────────

// GetAuditLogs retrieves audit log entries.
func (c *Client) GetAuditLogs(ctx context.Context, query map[string]string) (*AuditLogResponse, error) {
	raw, err := c.request(ctx, http.MethodGet, "/api/v1/audit/logs", nil, query)
	if err != nil {
		return nil, err
	}
	var out AuditLogResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("secretcarousel: failed to decode response: %w", err)
	}
	return &out, nil
}

// ExportAuditCSV exports audit logs in CSV format.
func (c *Client) ExportAuditCSV(ctx context.Context, query map[string]string) ([]byte, error) {
	q := make(map[string]string)
	for k, v := range query {
		q[k] = v
	}
	q["format"] = "csv"
	return c.request(ctx, http.MethodGet, "/api/v1/audit/export", nil, q)
}

// ─── Backups ────────────────────────────────────────────────────────────────

// CreateBackup creates a new backup.
func (c *Client) CreateBackup(ctx context.Context, input *CreateBackupInput) (*Backup, error) {
	raw, err := c.request(ctx, http.MethodPost, "/api/v1/backup", input, nil)
	if err != nil {
		return nil, err
	}
	var out Backup
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("secretcarousel: failed to decode response: %w", err)
	}
	return &out, nil
}

// ListBackups retrieves available backups.
func (c *Client) ListBackups(ctx context.Context, query map[string]string) (*BackupListResponse, error) {
	raw, err := c.request(ctx, http.MethodGet, "/api/v1/backup", nil, query)
	if err != nil {
		return nil, err
	}
	var out BackupListResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("secretcarousel: failed to decode response: %w", err)
	}
	return &out, nil
}

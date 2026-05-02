package nomad

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type Client struct {
	addr       string
	token      string
	httpClient *http.Client
}

type Plan struct {
	JobID       string
	ParsedJob   map[string]any
	PlanHash    string
	Raw         []byte
	ModifyIndex int
}

type RegisterResult struct {
	EvalID string
	Raw    []byte
}

func NewClient(addr, token string, httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	return &Client{addr: strings.TrimRight(addr, "/"), token: token, httpClient: httpClient}
}

func (c *Client) PlanJob(ctx context.Context, hcl string, namespace string) (Plan, error) {
	parsed, err := c.parseJob(ctx, hcl, namespace)
	if err != nil {
		return Plan{}, err
	}
	if err := c.validateJob(ctx, parsed, namespace); err != nil {
		return Plan{}, err
	}
	jobID, err := jobID(parsed)
	if err != nil {
		return Plan{}, err
	}
	rawPlan, err := c.planJob(ctx, jobID, parsed, namespace)
	if err != nil {
		return Plan{}, err
	}
	sum := sha256.Sum256(rawPlan)
	return Plan{JobID: jobID, ParsedJob: parsed, PlanHash: hex.EncodeToString(sum[:]), Raw: rawPlan}, nil
}

func (c *Client) RegisterJob(ctx context.Context, job map[string]any, namespace string) (RegisterResult, error) {
	raw, err := c.postJSON(ctx, "/v1/jobs", namespace, map[string]any{"Job": job})
	if err != nil {
		return RegisterResult{}, err
	}
	var result struct {
		EvalID string `json:"EvalID"`
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		return RegisterResult{}, fmt.Errorf("parse register response: %w", err)
	}
	return RegisterResult{EvalID: result.EvalID, Raw: raw}, nil
}

func (c *Client) parseJob(ctx context.Context, hcl string, namespace string) (map[string]any, error) {
	raw, err := c.postJSON(ctx, "/v1/jobs/parse", namespace, map[string]any{"JobHCL": hcl, "Canonicalize": true})
	if err != nil {
		return nil, err
	}
	var response struct {
		Job map[string]any `json:"Job"`
	}
	if err := json.Unmarshal(raw, &response); err != nil {
		return nil, fmt.Errorf("parse jobs/parse response: %w", err)
	}
	if len(response.Job) == 0 {
		return nil, fmt.Errorf("nomad parse returned empty job")
	}
	return response.Job, nil
}

func (c *Client) validateJob(ctx context.Context, job map[string]any, namespace string) error {
	_, err := c.postJSON(ctx, "/v1/validate/job", namespace, map[string]any{"Job": job})
	return err
}

func (c *Client) planJob(ctx context.Context, id string, job map[string]any, namespace string) ([]byte, error) {
	return c.postJSON(ctx, "/v1/job/"+id+"/plan", namespace, map[string]any{"Job": job, "Diff": true})
}

func (c *Client) postJSON(ctx context.Context, path string, namespace string, payload any) ([]byte, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal nomad request: %w", err)
	}
	url := c.addr + path
	if namespace != "" {
		url += "?namespace=" + namespace
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create nomad request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if c.token != "" {
		req.Header.Set("X-Nomad-Token", c.token)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("nomad http request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read nomad response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("nomad %s returned %s: %s", path, resp.Status, strings.TrimSpace(string(raw)))
	}
	return raw, nil
}

func jobID(job map[string]any) (string, error) {
	for _, key := range []string{"ID", "Name"} {
		if v, ok := job[key].(string); ok && v != "" {
			return v, nil
		}
	}
	return "", fmt.Errorf("parsed nomad job missing ID")
}

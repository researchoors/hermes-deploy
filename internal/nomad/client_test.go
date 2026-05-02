package nomad

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPlanJobUsesNomadHTTPAPISequence(t *testing.T) {
	var paths []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.Method+" "+r.URL.Path)
		if r.Header.Get("X-Nomad-Token") != "token" {
			t.Fatalf("missing Nomad token header")
		}
		switch r.URL.Path {
		case "/v1/jobs/parse":
			_ = json.NewEncoder(w).Encode(map[string]any{"Job": map[string]any{"ID": "gmeet-agent", "Name": "gmeet-agent"}})
		case "/v1/validate/job":
			_ = json.NewEncoder(w).Encode(map[string]any{"DriverConfigValidated": true})
		case "/v1/job/gmeet-agent/plan":
			_ = json.NewEncoder(w).Encode(map[string]any{"JobModifyIndex": 42, "Diff": map[string]any{"Type": "Edited"}})
		default:
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
	}))
	defer server.Close()

	client := NewClient(server.URL, "token", server.Client())
	plan, err := client.PlanJob(t.Context(), "job \"gmeet-agent\" {}", "default")
	if err != nil {
		t.Fatalf("PlanJob returned error: %v", err)
	}
	if plan.JobID != "gmeet-agent" {
		t.Fatalf("JobID = %q", plan.JobID)
	}
	want := []string{"POST /v1/jobs/parse", "POST /v1/validate/job", "POST /v1/job/gmeet-agent/plan"}
	if len(paths) != len(want) {
		t.Fatalf("paths = %#v", paths)
	}
	for i := range want {
		if paths[i] != want[i] {
			t.Fatalf("paths[%d] = %q, want %q", i, paths[i], want[i])
		}
	}
}

func TestRegisterJobPostsParsedJob(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/jobs" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"EvalID": "eval-1"})
	}))
	defer server.Close()

	client := NewClient(server.URL, "token", server.Client())
	result, err := client.RegisterJob(t.Context(), map[string]any{"ID": "gmeet-agent"}, "default")
	if err != nil {
		t.Fatalf("RegisterJob returned error: %v", err)
	}
	if result.EvalID != "eval-1" {
		t.Fatalf("EvalID = %q", result.EvalID)
	}
}

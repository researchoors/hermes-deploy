package approval

import (
	"testing"
	"time"
)

func TestNewRequestCapturesDeploySummary(t *testing.T) {
	now := time.Unix(1000, 0).UTC()
	req := NewRequest(Input{
		Service:      "gmeet-agent",
		Repository:   "researchoors/gmeet-conversation-pipeline",
		Version:      "v1.2.3",
		JobID:        "gmeet-agent",
		Risk:         "standard",
		PlanHash:     "abc123",
		Approvers:    []string{"ethan"},
		TTL:          30 * time.Minute,
		CreatedAt:    now,
		OperationRef: "pending/deploy.json",
	})

	if req.ID == "" {
		t.Fatal("approval request ID is empty")
	}
	if req.ExpiresAt != now.Add(30*time.Minute) {
		t.Fatalf("ExpiresAt = %s", req.ExpiresAt)
	}
	if req.ActionType != "nomad_deploy" {
		t.Fatalf("ActionType = %q", req.ActionType)
	}
	if req.Payload["service"] != "gmeet-agent" || req.Payload["version"] != "v1.2.3" {
		t.Fatalf("payload = %#v", req.Payload)
	}
}

func TestRequestExpired(t *testing.T) {
	req := Request{ExpiresAt: time.Unix(1000, 0).UTC()}
	if !req.Expired(time.Unix(1001, 0).UTC()) {
		t.Fatal("request should be expired")
	}
	if req.Expired(time.Unix(999, 0).UTC()) {
		t.Fatal("request should not be expired")
	}
}

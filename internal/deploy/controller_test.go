package deploy

import (
	"testing"
	"time"

	"github.com/researchoors/hermes-deploy/internal/github"
	"github.com/researchoors/hermes-deploy/internal/manifest"
	"github.com/researchoors/hermes-deploy/internal/nomad"
)

func TestBuildProposalIsDeterministicFromReleaseManifestAndPlan(t *testing.T) {
	event := github.ReleaseEvent{
		Repository: "researchoors/gmeet-conversation-pipeline",
		Tag:        "v1.2.3",
		SHA:        "abc123",
		Actor:      "bstnxbt",
	}
	m := manifest.Manifest{
		Service: "gmeet-agent",
		Runtime: "nomad",
		Nomad: manifest.Nomad{
			Controller: "researchoors-main",
			Namespace:  "default",
			JobFile:    ".hermes/deploy/nomad/gmeet-agent.nomad",
		},
		Approval: manifest.Approval{Risk: "standard", Approvers: []string{"ethan"}, TTLSeconds: 1800},
	}
	plan := nomad.Plan{JobID: "gmeet-agent", PlanHash: "planhash", Raw: []byte(`{"Diff":{"Type":"Edited"}}`)}

	proposal, err := BuildProposal(event, m, plan, time.Unix(1000, 0).UTC())
	if err != nil {
		t.Fatalf("BuildProposal returned error: %v", err)
	}
	if proposal.DeployRequest.Service != "gmeet-agent" {
		t.Fatalf("service = %q", proposal.DeployRequest.Service)
	}
	if proposal.Approval.ActionType != "nomad_deploy" {
		t.Fatalf("action = %q", proposal.Approval.ActionType)
	}
	if proposal.Approval.Payload["plan_hash"] != "planhash" {
		t.Fatalf("approval payload = %#v", proposal.Approval.Payload)
	}
}

func TestBuildProposalRejectsMismatchedRuntime(t *testing.T) {
	_, err := BuildProposal(
		github.ReleaseEvent{Repository: "researchoors/service", Tag: "v1"},
		manifest.Manifest{Runtime: "docker"},
		nomad.Plan{JobID: "job", PlanHash: "hash"},
		time.Now(),
	)
	if err == nil {
		t.Fatal("BuildProposal accepted non-nomad runtime")
	}
}

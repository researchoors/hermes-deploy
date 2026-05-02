package deploy

import (
	"fmt"
	"time"

	"github.com/researchoors/hermes-deploy/internal/approval"
	"github.com/researchoors/hermes-deploy/internal/github"
	"github.com/researchoors/hermes-deploy/internal/manifest"
	"github.com/researchoors/hermes-deploy/internal/nomad"
)

type DeployRequest struct {
	Service    string `json:"service"`
	Repository string `json:"repository"`
	Version    string `json:"version"`
	SHA        string `json:"sha"`
	Actor      string `json:"actor"`
	Controller string `json:"controller"`
	Namespace  string `json:"namespace"`
	JobFile    string `json:"job_file"`
	JobID      string `json:"job_id"`
	PlanHash   string `json:"plan_hash"`
}

type Proposal struct {
	DeployRequest DeployRequest    `json:"deploy_request"`
	Approval      approval.Request `json:"approval"`
	Plan          nomad.Plan       `json:"plan"`
}

func BuildProposal(event github.ReleaseEvent, m manifest.Manifest, plan nomad.Plan, now time.Time) (Proposal, error) {
	if m.Runtime != "nomad" {
		return Proposal{}, fmt.Errorf("unsupported runtime %q", m.Runtime)
	}
	if event.Repository == "" || event.Tag == "" {
		return Proposal{}, fmt.Errorf("release event missing repository or tag")
	}
	if plan.JobID == "" || plan.PlanHash == "" {
		return Proposal{}, fmt.Errorf("nomad plan missing job ID or hash")
	}
	request := DeployRequest{
		Service:    m.Service,
		Repository: event.Repository,
		Version:    event.Tag,
		SHA:        event.SHA,
		Actor:      event.Actor,
		Controller: m.Nomad.Controller,
		Namespace:  m.Nomad.Namespace,
		JobFile:    m.Nomad.JobFile,
		JobID:      plan.JobID,
		PlanHash:   plan.PlanHash,
	}
	approvalRequest := approval.NewRequest(approval.Input{
		Service:      m.Service,
		Repository:   event.Repository,
		Version:      event.Tag,
		JobID:        plan.JobID,
		Risk:         m.Approval.Risk,
		PlanHash:     plan.PlanHash,
		Approvers:    m.Approval.Approvers,
		TTL:          time.Duration(m.Approval.TTLSeconds) * time.Second,
		CreatedAt:    now,
		OperationRef: fmt.Sprintf("%s/%s/%s", event.Repository, event.Tag, plan.JobID),
	})
	return Proposal{DeployRequest: request, Approval: approvalRequest, Plan: plan}, nil
}

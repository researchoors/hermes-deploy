package approval

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"
)

type Input struct {
	Service      string
	Repository   string
	Version      string
	JobID        string
	Risk         string
	PlanHash     string
	Approvers    []string
	TTL          time.Duration
	CreatedAt    time.Time
	OperationRef string
}

type Request struct {
	ID           string         `json:"id"`
	ActionType   string         `json:"action_type"`
	Risk         string         `json:"risk"`
	Approvers    []string       `json:"approvers"`
	CreatedAt    time.Time      `json:"created_at"`
	ExpiresAt    time.Time      `json:"expires_at"`
	OperationRef string         `json:"operation_ref"`
	Payload      map[string]any `json:"payload"`
}

func NewRequest(in Input) Request {
	createdAt := in.CreatedAt.UTC()
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	ttl := in.TTL
	if ttl == 0 {
		ttl = 30 * time.Minute
	}
	idMaterial := fmt.Sprintf("%s|%s|%s|%s", in.Repository, in.Version, in.JobID, in.PlanHash)
	sum := sha256.Sum256([]byte(idMaterial))
	id := "deploy_" + hex.EncodeToString(sum[:])[:16]
	return Request{
		ID:           id,
		ActionType:   "nomad_deploy",
		Risk:         in.Risk,
		Approvers:    append([]string(nil), in.Approvers...),
		CreatedAt:    createdAt,
		ExpiresAt:    createdAt.Add(ttl),
		OperationRef: in.OperationRef,
		Payload: map[string]any{
			"service":    in.Service,
			"repository": in.Repository,
			"version":    in.Version,
			"job_id":     in.JobID,
			"plan_hash":  in.PlanHash,
		},
	}
}

func (r Request) Expired(now time.Time) bool {
	return now.UTC().After(r.ExpiresAt)
}

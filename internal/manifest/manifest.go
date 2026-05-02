package manifest

import (
	"encoding/json"
	"errors"
	"fmt"
)

type Manifest struct {
	Service  string              `json:"service"`
	Runtime  string              `json:"runtime"`
	Nomad    Nomad               `json:"nomad"`
	Approval Approval            `json:"approval"`
	Triggers map[string][]string `json:"triggers"`
}

type Nomad struct {
	Controller string `json:"controller"`
	Namespace  string `json:"namespace"`
	JobFile    string `json:"job_file"`
}

type Approval struct {
	Risk       string   `json:"risk"`
	Approvers  []string `json:"approvers"`
	TTLSeconds int      `json:"ttl_seconds"`
}

func Parse(data []byte) (Manifest, error) {
	var forbidden struct {
		Env     map[string]string `json:"env"`
		Secrets map[string]string `json:"secrets"`
	}
	if err := json.Unmarshal(data, &forbidden); err != nil {
		return Manifest{}, fmt.Errorf("parse manifest: %w", err)
	}
	if len(forbidden.Env) > 0 || len(forbidden.Secrets) > 0 {
		return Manifest{}, errors.New("deploy manifest must not contain runtime env or secrets; use Nomad job variables on the controller host")
	}

	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return Manifest{}, fmt.Errorf("parse manifest: %w", err)
	}
	if m.Service == "" {
		return Manifest{}, errors.New("deploy manifest missing service")
	}
	if m.Runtime != "nomad" {
		return Manifest{}, fmt.Errorf("unsupported runtime %q", m.Runtime)
	}
	if m.Nomad.Controller == "" {
		return Manifest{}, errors.New("deploy manifest missing nomad controller")
	}
	if m.Nomad.Namespace == "" {
		m.Nomad.Namespace = "default"
	}
	if m.Nomad.JobFile == "" {
		return Manifest{}, errors.New("deploy manifest missing nomad job_file")
	}
	if m.Approval.Risk == "" {
		m.Approval.Risk = "standard"
	}
	if m.Approval.TTLSeconds == 0 {
		m.Approval.TTLSeconds = 1800
	}
	return m, nil
}

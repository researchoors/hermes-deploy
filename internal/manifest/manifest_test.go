package manifest

import "testing"

func TestParseDeployManifest(t *testing.T) {
	input := []byte(`{
		"service":"gmeet-agent",
		"runtime":"nomad",
		"nomad":{
			"controller":"researchoors-main",
			"namespace":"default",
			"job_file":".hermes/deploy/nomad/gmeet-agent.nomad"
		},
		"approval":{
			"risk":"standard",
			"approvers":["ethan"],
			"ttl_seconds":1800
		},
		"triggers":{"github":["release.published"]}
	}`)

	m, err := Parse(input)
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	if m.Service != "gmeet-agent" || m.Runtime != "nomad" {
		t.Fatalf("unexpected manifest: %+v", m)
	}
	if m.Nomad.Controller != "researchoors-main" {
		t.Fatalf("controller = %q", m.Nomad.Controller)
	}
	if len(m.Approval.Approvers) != 1 || m.Approval.Approvers[0] != "ethan" {
		t.Fatalf("approvers = %#v", m.Approval.Approvers)
	}
}

func TestParseDeployManifestRejectsRuntimeSecrets(t *testing.T) {
	input := []byte(`{
		"service":"bad",
		"runtime":"nomad",
		"nomad":{"controller":"main","namespace":"default","job_file":"job.nomad"},
		"env":{"TOKEN":"secret"}
	}`)
	if _, err := Parse(input); err == nil {
		t.Fatal("Parse accepted manifest with env secrets")
	}
}

func TestParseDeployManifestRequiresNomadJobFile(t *testing.T) {
	input := []byte(`{"service":"bad","runtime":"nomad","nomad":{"controller":"main","namespace":"default"}}`)
	if _, err := Parse(input); err == nil {
		t.Fatal("Parse accepted manifest without nomad job file")
	}
}

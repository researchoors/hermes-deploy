package config

import "testing"

func TestParseConfig(t *testing.T) {
	input := []byte(`{
		"webhook_secret_file":"/secrets/github.secret",
		"allowed_repos":["researchoors/gmeet-conversation-pipeline"],
		"controllers":{
			"researchoors-main":{"addr":"http://127.0.0.1:4646","token_file":"/secrets/nomad.token"}
		}
	}`)
	cfg, err := Parse(input)
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	if !cfg.RepoAllowed("researchoors/gmeet-conversation-pipeline") {
		t.Fatal("repo should be allowed")
	}
	if cfg.RepoAllowed("researchoors/unknown") {
		t.Fatal("unknown repo should not be allowed")
	}
	ctrl, ok := cfg.Controller("researchoors-main")
	if !ok || ctrl.Addr != "http://127.0.0.1:4646" {
		t.Fatalf("controller = %#v ok=%v", ctrl, ok)
	}
}

func TestParseConfigRequiresController(t *testing.T) {
	_, err := Parse([]byte(`{"allowed_repos":["researchoors/a"]}`))
	if err == nil {
		t.Fatal("Parse accepted config without controllers")
	}
}

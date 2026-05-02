package github

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func TestVerifySignatureAcceptsValidGitHubHMAC(t *testing.T) {
	body := []byte(`{"action":"published"}`)
	secret := "webhook-secret"
	sum := hmac.New(sha256.New, []byte(secret))
	_, _ = sum.Write(body)
	sig := "sha256=" + hex.EncodeToString(sum.Sum(nil))

	if err := VerifySignature(body, sig, secret); err != nil {
		t.Fatalf("VerifySignature returned error for valid signature: %v", err)
	}
}

func TestVerifySignatureRejectsInvalidGitHubHMAC(t *testing.T) {
	body := []byte(`{"action":"published"}`)
	if err := VerifySignature(body, "sha256=deadbeef", "webhook-secret"); err == nil {
		t.Fatal("VerifySignature accepted invalid signature")
	}
}

func TestParseReleaseEventRequiresPublishedRelease(t *testing.T) {
	payload := []byte(`{
		"action":"published",
		"repository":{"full_name":"researchoors/gmeet-conversation-pipeline"},
		"release":{"tag_name":"v1.2.3","target_commitish":"abc123","draft":false,"prerelease":false,"html_url":"https://github.com/researchoors/gmeet-conversation-pipeline/releases/tag/v1.2.3"},
		"sender":{"login":"bstnxbt"}
	}`)

	event, err := ParseReleaseEvent(payload)
	if err != nil {
		t.Fatalf("ParseReleaseEvent returned error: %v", err)
	}
	if event.Repository != "researchoors/gmeet-conversation-pipeline" {
		t.Fatalf("Repository = %q", event.Repository)
	}
	if event.Tag != "v1.2.3" {
		t.Fatalf("Tag = %q", event.Tag)
	}
	if event.Actor != "bstnxbt" {
		t.Fatalf("Actor = %q", event.Actor)
	}
}

func TestParseReleaseEventRejectsNonPublishedAction(t *testing.T) {
	payload := []byte(`{"action":"created","repository":{"full_name":"researchoors/service"},"release":{"tag_name":"v1"}}`)
	if _, err := ParseReleaseEvent(payload); err == nil {
		t.Fatal("ParseReleaseEvent accepted non-published release")
	}
}

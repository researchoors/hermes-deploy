package github

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

var (
	ErrInvalidSignature = errors.New("invalid github webhook signature")
	ErrUnsupportedEvent = errors.New("unsupported github webhook event")
)

type ReleaseEvent struct {
	Repository string
	Tag        string
	SHA        string
	Actor      string
	URL        string
	Prerelease bool
}

func VerifySignature(body []byte, signatureHeader, secret string) error {
	if secret == "" {
		return fmt.Errorf("%w: empty secret", ErrInvalidSignature)
	}
	if !strings.HasPrefix(signatureHeader, "sha256=") {
		return fmt.Errorf("%w: missing sha256 prefix", ErrInvalidSignature)
	}
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write(body)
	expected := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(expected), []byte(signatureHeader)) {
		return ErrInvalidSignature
	}
	return nil
}

func ParseReleaseEvent(payload []byte) (ReleaseEvent, error) {
	var raw struct {
		Action     string `json:"action"`
		Repository struct {
			FullName string `json:"full_name"`
		} `json:"repository"`
		Release struct {
			TagName         string `json:"tag_name"`
			TargetCommitish string `json:"target_commitish"`
			Draft           bool   `json:"draft"`
			Prerelease      bool   `json:"prerelease"`
			HTMLURL         string `json:"html_url"`
		} `json:"release"`
		Sender struct {
			Login string `json:"login"`
		} `json:"sender"`
	}
	if err := json.Unmarshal(payload, &raw); err != nil {
		return ReleaseEvent{}, fmt.Errorf("parse release webhook: %w", err)
	}
	if raw.Action != "published" || raw.Release.Draft {
		return ReleaseEvent{}, fmt.Errorf("%w: release action %q", ErrUnsupportedEvent, raw.Action)
	}
	if raw.Repository.FullName == "" || raw.Release.TagName == "" {
		return ReleaseEvent{}, errors.New("release webhook missing repository or tag")
	}
	return ReleaseEvent{
		Repository: raw.Repository.FullName,
		Tag:        raw.Release.TagName,
		SHA:        raw.Release.TargetCommitish,
		Actor:      raw.Sender.Login,
		URL:        raw.Release.HTMLURL,
		Prerelease: raw.Release.Prerelease,
	}, nil
}

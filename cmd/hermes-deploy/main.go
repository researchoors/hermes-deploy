package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/researchoors/hermes-deploy/internal/github"
	"github.com/researchoors/hermes-deploy/internal/manifest"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "verify-webhook":
		verifyWebhook(os.Args[2:])
	case "validate-manifest":
		validateManifest(os.Args[2:])
	default:
		usage()
		os.Exit(2)
	}
}

func verifyWebhook(args []string) {
	fs := flag.NewFlagSet("verify-webhook", flag.ExitOnError)
	payloadPath := fs.String("payload", "", "GitHub release webhook payload JSON path")
	signature := fs.String("signature", "", "X-Hub-Signature-256 header")
	secret := fs.String("secret", "", "webhook HMAC secret")
	_ = fs.Parse(args)
	if *payloadPath == "" {
		fatalf("--payload is required")
	}
	payload := mustRead(*payloadPath)
	if *secret != "" || *signature != "" {
		if err := github.VerifySignature(payload, *signature, *secret); err != nil {
			fatalf("verify signature: %v", err)
		}
	}
	event, err := github.ParseReleaseEvent(payload)
	if err != nil {
		fatalf("parse release event: %v", err)
	}
	writeJSON(event)
}

func validateManifest(args []string) {
	fs := flag.NewFlagSet("validate-manifest", flag.ExitOnError)
	manifestPath := fs.String("manifest", "", "deploy manifest JSON path")
	_ = fs.Parse(args)
	if *manifestPath == "" {
		fatalf("--manifest is required")
	}
	m, err := manifest.Parse(mustRead(*manifestPath))
	if err != nil {
		fatalf("parse manifest: %v", err)
	}
	writeJSON(m)
}

func mustRead(path string) []byte {
	data, err := os.ReadFile(path)
	if err != nil {
		fatalf("read %s: %v", path, err)
	}
	return data
}

func writeJSON(v any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		fatalf("write json: %v", err)
	}
}

func fatalf(format string, args ...any) {
	_, _ = fmt.Fprintf(os.Stderr, "error: "+format+"\n", args...)
	os.Exit(1)
}

func usage() {
	_, _ = fmt.Fprintln(os.Stderr, "usage: hermes-deploy <verify-webhook|validate-manifest> [flags]")
}

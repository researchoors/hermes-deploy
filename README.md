# hermes-deploy

Deterministic GitHub release webhook → Hermes approval → Nomad HTTP API deploy controller.

`hermes-deploy` is the deploy control plane for the researchoors mesh. Service repositories own their deploy contract; Hermes ingests release events, validates the contract, plans against Nomad's hosted HTTP API, emits a generic `ApprovalRequest`, and registers the job only after approval.

## Design goals

- **Go implementation** — no Python project code.
- **Deterministic** — no LLM decides what to deploy.
- **Repo-local deploy contracts** — each service repo owns `.hermes/deploy/deploy.json` and its Nomad job HCL.
- **Nomad HTTP API** — no `nomad` CLI shell-out.
- **Host-owned env** — runtime env/config/secrets live as Nomad job variables on the controller host.
- **Transport-agnostic approval** — Telegram, Discord, Hermes Native, WhatsApp, CLI/TUI, Web UI, or future relays render the same approval primitive.

## Service repo contract

Example service repo layout:

```text
.hermes/deploy/
  deploy.json
  nomad/service.nomad
```

Example `deploy.json`:

```json
{
  "service": "gmeet-agent",
  "runtime": "nomad",
  "nomad": {
    "controller": "researchoors-main",
    "namespace": "default",
    "job_file": ".hermes/deploy/nomad/gmeet-agent.nomad"
  },
  "approval": {
    "risk": "standard",
    "approvers": ["ethan"],
    "ttl_seconds": 1800
  },
  "triggers": {
    "github": ["release.published"]
  }
}
```

The manifest intentionally rejects `env` and `secrets`; those belong in Nomad job variables on the Nomad host.

## Nomad HTTP API sequence

Proposal phase:

```text
POST /v1/jobs/parse
POST /v1/validate/job
POST /v1/job/:id/plan
```

Execution phase after Hermes approval:

```text
POST /v1/jobs
```

The Nomad token is read locally by the Hermes deploy controller and sent only to the local Nomad API as `X-Nomad-Token`.

## Current CLI helpers

```bash
go run ./cmd/hermes-deploy validate-manifest --manifest .hermes/deploy/deploy.json
go run ./cmd/hermes-deploy verify-webhook --payload /tmp/release.json --signature "$X_HUB_SIGNATURE_256" --secret "$WEBHOOK_SECRET"
```

These are validation/debug entry points. The long-term runtime is a Hermes Gateway webhook integration using the same internal packages.

## Development

```bash
go test ./...
go test -race ./...
go vet ./...
go build ./...
```

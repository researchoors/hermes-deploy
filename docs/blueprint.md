# Blueprint

```text
GitHub release.published from service repo
  -> Hermes Gateway webhook ingress
  -> verify X-Hub-Signature-256
  -> check repo allowlist
  -> fetch immutable release tag/SHA
  -> read .hermes/deploy/deploy.json
  -> read repo-local Nomad job HCL
  -> build deterministic Nomad request
  -> POST /v1/jobs/parse
  -> POST /v1/validate/job
  -> POST /v1/job/:id/plan
  -> create Hermes ApprovalRequest
  -> approval via any gateway relay
  -> re-fetch/re-plan exact SHA
  -> POST /v1/jobs
```

## Separation of responsibilities

Service repo owns:
- app code
- release artifact metadata
- deploy manifest
- Nomad job HCL
- approval/ACL metadata

Hermes deploy controller owns:
- webhook verification
- deterministic event normalization
- Nomad HTTP API client
- pending proposal/audit records
- generic approval request generation

Nomad host owns:
- runtime job variables
- environment configuration
- secrets
- deploy token
- current runtime state

## Non-goals

- No mirrored app job definitions in an infra repository.
- No shelling out to `nomad` CLI.
- No LLM decision-making in deploy path.
- No runtime env or secrets in GitHub release events or deploy manifests.

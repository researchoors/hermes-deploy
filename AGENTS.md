# hermes-deploy

Deterministic GitHub release webhook → Hermes approval → Nomad HTTP API deploy controller.

## Rules

- Go only for project code.
- No LLM deployment decisions; all deploy behavior is deterministic and test-covered.
- Service repos own `.hermes/deploy/deploy.json` and Nomad job HCL.
- Runtime env/secrets live as Nomad job variables on the controller host, not in GitHub or manifests.
- Hermes approval is transport-agnostic; gateway adapters render approval UX.

## Validation

```bash
go test ./...
go test -race ./...
go vet ./...
go build ./...
```

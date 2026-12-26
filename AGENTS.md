# AGENTS.md

## Project

This Go service implements an Argo CD ApplicationSet plugin generator. It reads a Kubernetes Secret and returns its data as generator parameters. The homelab consumer is in `/workspace/k8s-homelab`; its deployment is `k8s-hub-apps/argocd-secrets-plugin.yaml`.

## Layout and compatibility

- `cmd/secrets-plugin/`: entry point.
- `internal/pluginrouter/`: HTTP authentication and generator endpoint.
- `internal/pluginkube/`: Kubernetes client and Secret reads.
- `install/manifests/`: example installation; `.github/workflows/`: image builds.
- Preserve the `/api/v1/getparams.execute` request and response contract, the `argocd` default namespace, and existing Secret key mapping unless a change is explicitly planned and documented. The homelab also uses `ingress-nginx` as a source namespace.
- This service handles sensitive values. Do not log Secret values, commit credentials, or include real Secret data in tests or issue reports. Consider both RBAC and exposure of generated parameters when changing security or output behavior.
- Changes can affect many ApplicationSets. Assess compatibility and provide a rollback path for deployment or release changes; avoid modifying the homelab or live cluster without an explicit task.

## Validation

Run `go test ./...` for Go changes, and `go test -race ./...` when changing request handling or shared state. Add focused tests for observable behavior and failure cases. For image and workflow changes, validate the relevant build and architecture when tooling is available; report checks that could not be run. Keep example manifests and README consistent with implementation changes.

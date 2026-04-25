# Template ingest examples

Standalone files for `template validate` / `template import`. They decode to the same **Template IR** as entries under `templates:` in `workspaces.yaml` (see [`internal/templates`](../../../internal/templates) and the root [`README.md`](../../../README.md) “Templates” section).

All examples here are **ingest-only**: they exercise decoders, normalization, and SQLite import — not a separate execution path from bundle templates.

## Files

| File | Purpose |
|------|---------|
| `first-run-host-shell.json` | Minimal **host** template with one shell pane; uses `{{ .Target.ID }}` / `{{ .Target.SSH }}`. Recommended for first-run import + TUI target picker (`gateway` in example `hosts.yaml`). |
| `host-debug-equiv.yaml` | **Host** layout (ssh + btop); canonical YAML for the equivalence set. |
| `host-debug-equiv.json` | Same semantics as `host-debug-equiv.yaml` (JSON encoding). |
| `host-debug-equiv.toml` | Same semantics (TOML). |
| `host-debug-equiv.hcl` | Same semantics (HCL `window` / `pane` blocks). |
| `cluster-watch.yaml` | **Cluster** template: `kubectl get pods -A --watch` + shell split. |
| `k9s-kubectl-cp.yaml` | **Cluster** template: **k9s** + shell that prompts for namespace, pod, optional container, remote path, and local file, then runs **`kubectl cp`** into the pod. Template variables are only the resolved **cluster** target (e.g. `{{ .Target.KubeContext }}`, `{{ .Cluster.DefaultNamespace }}`). There is no integration with “current selection” inside k9s; use the prompts or copy pod details from k9s. |

## Commands

From the repository root (config dir defaults to `./configs/examples` for other commands; `template validate` only needs the file path):

```sh
go run ./cmd/blackframe template validate configs/examples/template-ingest/host-debug-equiv.hcl
go run ./cmd/blackframe template validate configs/examples/template-ingest/k9s-kubectl-cp.yaml
go run ./cmd/blackframe template import configs/examples/template-ingest/first-run-host-shell.json
go run ./cmd/blackframe template list
go run ./cmd/blackframe template show host-debug-equiv --json
```

## Ingest shape (YAML)

Typical top-level fields: `id`, `label`, `description`, `tags`, `target_types` (or `target_kinds`), `windows` with `name`, optional `focus`, and `panes` with `tool` and/or `command`, optional `split` / `cwd` / `env`. See [`internal/templates/ir.go`](../../../internal/templates/ir.go) for the normalized IR.

Pane `command` strings support Go **`text/template`** with **`targets.Data`** at workspace open time (`.Host`, `.Cluster`, `.Project`, `.Target`, `.Shell`) — see [`internal/targets/resolve.go`](../../../internal/targets/resolve.go) and [`internal/workspaces/render.go`](../../../internal/workspaces/render.go). Template-level `variables:` on the IR are stored but are **not** currently merged into that render context.

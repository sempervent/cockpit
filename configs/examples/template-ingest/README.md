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
| `k9s-kubectl-cp.yaml` | **Cluster** template: **k9s**; a **copy** pane (`kubectl cp` + writes shared state); a **watch** pane that every second prints **local byte size** vs **`kubectl exec` remote byte size** vs optional **ssh** size. Operator-controlled env is first-class (see below). |

## Pane `env` and `BF__*` variables (`k9s-kubectl-cp.yaml`)

At workspace open, each pane’s `env` map is merged into the shell line as leading `export KEY=value && …` (see [`internal/workspaces/plan.go`](../../../internal/workspaces/plan.go)). **Values use the same Go `text/template` rules as `command:`** against `targets.Data`. If a value renders to **empty after trim**, that key is **not** exported so variables you already set in the environment (for example before running `blackframe open`) are not replaced by `export KEY=""`.

| Variable | Set by template (when non-empty render) | Operator preset |
|----------|----------------------------------------|------------------|
| `BF__KUBECONTEXT` | Yes — `{{ .Target.KubeContext }}` | Override by exporting before launch if needed. |
| `BF__DEFAULT_NAMESPACE` | Yes — `{{ .Cluster.DefaultNamespace }}` | Omitted from exports when the cluster has no default namespace (empty render). |
| `BF__STATE_FILE` | Yes — `/tmp/blackframe-k9s-cp-{{ .Target.ID }}.state` | Override to change where the copy pane writes tab-separated state for the watch pane. |
| `BF__K9S_TARGET` | No (not in `env:`) | Optional `namespace/pod`. When set, the copy pane skips namespace/pod prompts. |
| `BF__RSYNC_HOST` | No | Optional `user@host` for the watch pane’s third column (`wc -c` over `ssh`). |
| `BF__RSYNC_REMOTE_PATH` | No | Path on `BF__RSYNC_HOST` to measure; if `BF__RSYNC_HOST` is set and this is unset, the copy pane prompts once. |

**State file:** line 1 is `BF_STATE_V1`; line 2 is tab-separated: `NS`, `POD`, `CTR`, `LFILE`, `RPATH`, `BF__K9S_TARGET`, `BF__RSYNC_HOST`, `BF__RSYNC_REMOTE_PATH`. Avoid tabs inside paths.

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

Pane `command` strings support Go **`text/template`** with **`targets.Data`** at workspace open time (`.Host`, `.Cluster`, `.Project`, `.Target`, `.Shell`) — see [`internal/targets/resolve.go`](../../../internal/targets/resolve.go) and [`internal/workspaces/render.go`](../../../internal/workspaces/render.go). Pane **`env`** values use the same renderer; empty renders are skipped (see above). Template-level `variables:` on the IR are stored but are **not** currently merged into that render context.

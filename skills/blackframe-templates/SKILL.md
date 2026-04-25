---
name: blackframe-templates
description: Use when modifying blackframe template IR, YAML/JSON/TOML/HCL ingest, normalization, canonical SQLite storage, logical id resolution, import/export CLI flows, or template behavior used by workspace planning.
---

# Blackframe Templates

## Purpose

This skill covers the template subsystem: ingest many formats, normalize to one Template IR, store canonical JSON, resolve references explicitly, and feed one planner path.

## When To Use

Use this for work in `internal/templates`, template-related state rows, `template validate|import|list|show|export`, or template references used by `open workspace` / `open template`.

## Core Concepts

- Template IR lives in `internal/templates/ir.go`.
- Supported ingest formats are YAML, JSON, TOML, and HCL.
- All decoders emit the same `templates.IR`.
- `NormalizeIR` canonicalizes target kinds, split aliases, sorted tags/kinds, and defaults.
- `ValidateTemplateIR` enforces the normalized structure.
- Canonical JSON is the persisted substrate for imported templates.
- Raw source is optional metadata, not execution semantics.

## What Exists Today

- Decoders: `decoder_yaml.go`, `decoder_json.go`, `decoder_toml.go`, `decoder_hcl.go`.
- Normalization and validation: `normalize.go`, `validate.go`.
- Canonical JSON and hashing: `canonical.go`, `hash.go`.
- Import/export: `importexport.go`, `export_format.go`.
- Resolution: `resolution.go`.
- Bundle template conversion: `convert.go`.
- SQLite template rows: `internal/state/templates.go`, migrations in `internal/state/db.go`.

Imported template rows include `id` (SQLite row id), `logical_id` (IR id), `name`, source format/path, schema version, canonical JSON, hash, timestamps, import/builtin flags, and optional raw source.

## Resolution Rules

Template-only resolution precedence:

1. SQLite `templates.id`.
2. Unique imported `templates.logical_id`.
3. Bundle template id from `workspaces.yaml`.

Workspace open adds one tier before that: persisted `workspaces.id` wins before template resolution. That tier is handled in `internal/workspaces.Service.OpenByName`, not in `internal/templates`.

Ambiguous logical ids must fail with candidate row ids. Do not pick one silently.

## Rules / Invariants

- One IR, one planner, one execution path.
- Do not add format-specific execution behavior.
- Do not let HCL/TOML/YAML/JSON semantics leak into workspace planning.
- Do not treat `logical_id` as a primary key. It may be ambiguous.
- Do not store runtime state in template files.
- Do not expand templates into an unbounded DSL.
- Do not bypass `NormalizeIR` and `ValidateTemplateIR`.

## Common Pitfalls

- Adding a field to one decoder but not the IR/canonical/export path.
- Changing canonical JSON without updating tests and considering stored data compatibility.
- Making export promise byte-for-byte source reproduction. Export is normalized IR output.
- Resolving bundle templates before imported logical ids.
- Making raw source the behavior source for planning.

## Safe Extension Points

- Add IR fields only when they are used by planning or display and can be represented across supported formats.
- Add decoder support by mapping into IR, then reusing normalization/validation.
- Add export support from IR, not from raw source.
- Add tests with semantically equivalent fixtures across formats when behavior spans formats.

## Validation / Test Expectations

- Run `go test ./internal/templates ./internal/state ./internal/workspaces`.
- Include round-trip or equivalence tests for canonical JSON and import/export behavior.
- Test ambiguous logical id behavior when touching resolution.
- Test bundle conversion when changing `models.WorkspaceTemplate` compatibility.

## Related Files And Packages

- `internal/templates/*`
- `internal/state/templates.go`
- `internal/state/db.go`
- `internal/workspaces/plan.go`
- `internal/workspaces/templates_ir_test.go`
- `internal/app/template_cmd.go`
- `configs/examples/template-ingest/` (catalog: `configs/examples/template-ingest/README.md`)


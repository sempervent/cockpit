#!/usr/bin/env bash
# Blackframe — fastest validation pathway (local, no network)
#
#   Step │ Command                    │ Catches                          │ Cost (typical)
#   ─────┼────────────────────────────┼──────────────────────────────────┼─────────────────
#    1   │ go vet ./...               │ Static issues vet knows about    │ low
#    2   │ go test ./... -count=1     │ Compile all pkgs + tests         │ medium (truth)
#    *   │ go build ./cmd/blackframe  │ Cmd link / main-only issues      │ low (optional)
#
#   * Set VALIDATE_BUILD=1 to run step 3. Tests already compile packages; build is a thin
#     extra check for the binary entrypoint. VALIDATE_BIN overrides -o (default: discard).
#
#   Fail-fast: any step exits non-zero → script stops.
#
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

echo "==> [1/2] go vet ./..."
go vet ./...

echo "==> [2/2] go test ./... -count=1"
go test ./... -count=1

if [[ "${VALIDATE_BUILD:-}" == "1" ]]; then
	out="${VALIDATE_BIN:-/dev/null}"
	echo "==> [optional] go build -o ${out} ./cmd/blackframe"
	go build -o "${out}" ./cmd/blackframe
fi

echo "OK: validation passed (vet + test${VALIDATE_BUILD:+ + build})."

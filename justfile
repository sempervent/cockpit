# Local validation — see `scripts/validate.sh` for the pathway matrix.
validate:
	@bash scripts/validate.sh

# Same as validate (alias).
check: validate

# Run the unit test suite.
test:
	@go test ./...

# Build the blackframe binary in the repository root.
build:
	@go build -o blackframe ./cmd/blackframe

# Build the documentation site with uv-managed MkDocs dependencies.
docs:
	@uv run --group docs mkdocs build --strict

# Run the full local CI path, including the binary link check.
ci:
	@VALIDATE_BUILD=1 VALIDATE_BIN=/tmp/blackframe-ci bash scripts/validate.sh

# Launch the Bubble Tea cockpit against the default example config.
demo:
	@go run ./cmd/blackframe tui

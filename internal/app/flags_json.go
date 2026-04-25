package app

// ParseJSONFlag removes `--json` from a slice; order is preserved for remaining args. Multiple `--json` are idempotent.
func ParseJSONFlag(args []string) (rest []string, asJSON bool) {
	for _, a := range args {
		if a == "--json" {
			asJSON = true
			continue
		}
		rest = append(rest, a)
	}
	return
}

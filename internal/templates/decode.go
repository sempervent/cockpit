package templates

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Decoder reads bytes and returns a normalized, validated IR.
type Decoder interface {
	Format() SourceFormat
	Decode(data []byte) (*IR, error)
}

// DecodeFile reads path, picks decoder by extension or optional format override (yaml|json|toml|hcl).
func DecodeFile(path string, formatHint string) (*IR, SourceFormat, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, "", fmt.Errorf("templates: read %q: %w", path, err)
	}
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(path), "."))
	f := strings.ToLower(strings.TrimSpace(formatHint))
	if f == "" {
		switch ext {
		case "yaml", "yml":
			f = "yaml"
		case "json":
			f = "json"
		case "toml":
			f = "toml"
		case "hcl":
			f = "hcl"
		default:
			return nil, "", fmt.Errorf("templates: cannot infer format from extension %q; pass --format yaml|json|toml|hcl", ext)
		}
	}
	var dec Decoder
	switch f {
	case "yaml", "yml":
		dec = yamlDecoder{}
	case "json":
		dec = jsonDecoder{}
	case "toml":
		dec = tomlDecoder{}
	case "hcl":
		dec = hclDecoder{}
	default:
		return nil, "", fmt.Errorf("templates: unknown format %q", f)
	}
	ir, err := dec.Decode(data)
	if err != nil {
		return nil, "", err
	}
	return ir, dec.Format(), nil
}

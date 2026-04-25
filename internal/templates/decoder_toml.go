package templates

import (
	"fmt"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

type tomlDecoder struct{}

func (tomlDecoder) Format() SourceFormat { return FormatTOML }

func (tomlDecoder) Decode(data []byte) (*IR, error) {
	var root fileRootOptional
	if err := toml.Unmarshal(data, &root); err != nil {
		return nil, fmt.Errorf("toml: %w", err)
	}
	var inline fileTemplate
	if err := toml.Unmarshal(data, &inline); err != nil {
		return nil, fmt.Errorf("toml: %w", err)
	}
	if len(root.Templates) > 0 || root.Template != nil {
		ft, err := PickFileTemplate(root, nil)
		if err != nil {
			return nil, fmt.Errorf("toml: %w", err)
		}
		return IRFromFileTemplate(ft)
	}
	if strings.TrimSpace(inline.ID) != "" && len(inline.Windows) > 0 {
		return IRFromFileTemplate(&inline)
	}
	return nil, fmt.Errorf("toml: no template found (need id, label, target_types/target_kinds, windows)")
}

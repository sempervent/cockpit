package templates

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

type yamlDecoder struct{}

func (yamlDecoder) Format() SourceFormat { return FormatYAML }

func (yamlDecoder) Decode(data []byte) (*IR, error) {
	var root fileRootOptional
	if err := yaml.Unmarshal(data, &root); err != nil {
		return nil, fmt.Errorf("yaml: %w", err)
	}
	var inline fileTemplate
	if err := yaml.Unmarshal(data, &inline); err != nil {
		return nil, fmt.Errorf("yaml: %w", err)
	}
	if len(root.Templates) > 0 || root.Template != nil {
		ft, err := PickFileTemplate(root, nil)
		if err != nil {
			return nil, fmt.Errorf("yaml: %w", err)
		}
		return IRFromFileTemplate(ft)
	}
	if strings.TrimSpace(inline.ID) != "" && len(inline.Windows) > 0 {
		return IRFromFileTemplate(&inline)
	}
	return nil, fmt.Errorf("yaml: no template found (need id, label, target_types or target_kinds, windows)")
}

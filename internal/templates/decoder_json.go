package templates

import (
	"encoding/json"
	"fmt"
	"strings"
)

type jsonDecoder struct{}

func (jsonDecoder) Format() SourceFormat { return FormatJSON }

func (jsonDecoder) Decode(data []byte) (*IR, error) {
	var root fileRootOptional
	if err := json.Unmarshal(data, &root); err != nil {
		return nil, fmt.Errorf("json: %w", err)
	}
	var inline fileTemplate
	if err := json.Unmarshal(data, &inline); err != nil {
		return nil, fmt.Errorf("json: %w", err)
	}
	if len(root.Templates) > 0 || root.Template != nil {
		ft, err := PickFileTemplate(root, nil)
		if err != nil {
			return nil, fmt.Errorf("json: %w", err)
		}
		return IRFromFileTemplate(ft)
	}
	if strings.TrimSpace(inline.ID) != "" && len(inline.Windows) > 0 {
		return IRFromFileTemplate(&inline)
	}
	return nil, fmt.Errorf("json: no template found (need id, label, target_types/target_kinds, windows)")
}

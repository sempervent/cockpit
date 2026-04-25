package app

import (
	"encoding/json"
	"fmt"
	"io"
)

// WriteJSON writes a single value as indented JSON to w and appends a newline. Use for `blackframe <cmd> --json` on success.
func WriteJSON(w io.Writer, v any) error {
	if w == nil {
		return fmt.Errorf("app: nil writer")
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return err
	}
	return nil
}

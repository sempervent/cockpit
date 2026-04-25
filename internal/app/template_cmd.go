package app

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/joshuagrant/cockpit/internal/templates"
)

// RunTemplateValidate loads and validates a template file without importing.
func RunTemplateValidate(w io.Writer, path, format string) error {
	if w == nil {
		w = os.Stdout
	}
	ir, sf, err := templates.ValidateFile(path, format)
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintf(w, "OK: template %q (%s) label=%q target_kinds=%v windows=%d\n", ir.ID, sf, ir.Label, ir.TargetKinds, len(ir.Windows))
	return nil
}

// RunTemplateImport imports a file into SQLite.
func RunTemplateImport(w io.Writer, configDir, path, format string, storeRaw bool) error {
	if w == nil {
		w = os.Stdout
	}
	b, st, err := OpenStateFromConfigDir(configDir)
	if err != nil {
		return err
	}
	defer st.Close()
	_ = b
	id, hash, sf, logicalID, err := templates.ImportFile(context.Background(), st, path, format, storeRaw)
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintf(w, "imported template row_id=%s logical_id=%q fingerprint=%s source_format=%s\n", id, logicalID, hash, sf)
	return nil
}

// RunTemplateList prints imported templates from the database.
func RunTemplateList(w io.Writer, configDir string, asJSON bool) error {
	b, st, err := OpenStateFromConfigDir(configDir)
	if err != nil {
		return err
	}
	defer st.Close()
	_ = b
	rows, err := st.ListTemplates(context.Background())
	if err != nil {
		return err
	}
	if asJSON {
		type row struct {
			ID            string  `json:"id"`
			LogicalID     string  `json:"logical_id"`
			Name          string  `json:"name"`
			SourceFormat  string  `json:"source_format"`
			SourcePath    *string `json:"source_path,omitempty"`
			Hash          string  `json:"hash"`
			IsBuiltin     bool    `json:"is_builtin"`
			IsImported    bool    `json:"is_imported"`
			SchemaVersion int     `json:"schema_version"`
			CreatedAt     string  `json:"created_at"`
			UpdatedAt     string  `json:"updated_at"`
		}
		out := make([]row, 0, len(rows))
		for _, r := range rows {
			out = append(out, row{
				ID: r.ID, LogicalID: r.LogicalID, Name: r.Name, SourceFormat: r.SourceFormat, SourcePath: r.SourcePath, Hash: r.Hash,
				IsBuiltin: r.IsBuiltin, IsImported: r.IsImported, SchemaVersion: r.SchemaVersion,
				CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
			})
		}
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(out)
	}
	if w == nil {
		w = os.Stdout
	}
	if len(rows) == 0 {
		_, _ = io.WriteString(w, "No imported templates in the database. Use `template import`.\n")
		return nil
	}
	_, _ = io.WriteString(w, "ROW ID                                LOGICAL ID                NAME                      FORMAT  HASH (short)   IMP\n")
	for _, r := range rows {
		h := r.Hash
		if len(h) > 12 {
			h = h[:12] + "…"
		}
		imp := "yes"
		if !r.IsImported {
			imp = "no"
		}
		lid := truncate(r.LogicalID, 22)
		_, _ = fmt.Fprintf(w, "  %-36s  %-24s  %-24s  %-6s  %-14s  %s\n", r.ID, lid, truncate(r.Name, 24), r.SourceFormat, h, imp)
	}
	return nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n-1] + "…"
}

// RunTemplateShow prints normalized template resolved by row id, logical id, or bundle id.
func RunTemplateShow(w io.Writer, configDir, ref string, asJSON bool) error {
	b, st, err := OpenStateFromConfigDir(configDir)
	if err != nil {
		return err
	}
	defer st.Close()
	row, ir, res, err := templates.ResolveTemplateReference(context.Background(), st, b, ref)
	if err != nil {
		return err
	}
	if asJSON {
		type meta struct {
			Resolution       string  `json:"resolution"`
			DBRowID          string  `json:"db_row_id,omitempty"`
			LogicalID        string  `json:"logical_id,omitempty"`
			BundleTemplateID string  `json:"bundle_template_id,omitempty"`
			SourceFormat     string  `json:"source_format,omitempty"`
			SourcePath       *string `json:"source_path,omitempty"`
			Hash             string  `json:"hash,omitempty"`
			SchemaVersion    int     `json:"schema_version,omitempty"`
			CreatedAt        string  `json:"created_at,omitempty"`
			UpdatedAt        string  `json:"updated_at,omitempty"`
		}
		type out struct {
			Template templates.IR `json:"template"`
			Meta     meta         `json:"meta"`
		}
		var o out
		o.Template = *ir
		o.Meta.Resolution = string(res.Source)
		o.Meta.LogicalID = ir.ID
		switch res.Source {
		case templates.ResolvedDBTemplateRow, templates.ResolvedImportedLogicalID:
			if row != nil {
				o.Meta.DBRowID = row.ID
				o.Meta.SourceFormat = row.SourceFormat
				o.Meta.SourcePath = row.SourcePath
				o.Meta.Hash = row.Hash
				o.Meta.SchemaVersion = row.SchemaVersion
				o.Meta.CreatedAt = row.CreatedAt
				o.Meta.UpdatedAt = row.UpdatedAt
			}
		case templates.ResolvedBundleTemplate:
			o.Meta.BundleTemplateID = res.BundleTemplateID
		}
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(o)
	}
	if w == nil {
		w = os.Stdout
	}
	_, _ = fmt.Fprintf(w, "%s\n", res.OperatorLine())
	if row != nil {
		_, _ = fmt.Fprintf(w, "db row id:     %s\n", row.ID)
		_, _ = fmt.Fprintf(w, "logical_id:    %s\n", row.LogicalID)
		_, _ = fmt.Fprintf(w, "name (label):  %s\n", row.Name)
		_, _ = fmt.Fprintf(w, "source_format: %s\n", row.SourceFormat)
		if row.SourcePath != nil {
			_, _ = fmt.Fprintf(w, "source_path:   %s\n", *row.SourcePath)
		}
		_, _ = fmt.Fprintf(w, "hash:          %s\n", row.Hash)
	} else {
		_, _ = io.WriteString(w, "(no SQLite row — resolved from config bundle)\n")
	}
	_, _ = fmt.Fprintf(w, "template_id:   %s\n", ir.ID)
	_, _ = fmt.Fprintf(w, "label:         %s\n", ir.Label)
	if ir.Description != "" {
		_, _ = fmt.Fprintf(w, "description:   %s\n", ir.Description)
	}
	_, _ = fmt.Fprintf(w, "target_kinds:  %s\n", strings.Join(ir.TargetKinds, ", "))
	_, _ = fmt.Fprintf(w, "tags:          %s\n", strings.Join(ir.Tags, ", "))
	_, _ = fmt.Fprintf(w, "windows:       %d\n", len(ir.Windows))
	for _, win := range ir.Windows {
		_, _ = fmt.Fprintf(w, "  - window %q focus=%v panes=%d\n", win.Name, win.Focus, len(win.Panes))
	}
	return nil
}

// RunTemplateExport writes normalized JSON, YAML, or TOML from the resolved Template IR (not original source fidelity).
func RunTemplateExport(w io.Writer, configDir, ref string, format string) error {
	if w == nil {
		w = os.Stdout
	}
	b, st, err := OpenStateFromConfigDir(configDir)
	if err != nil {
		return err
	}
	defer st.Close()
	_, ir, _, err := templates.ResolveTemplateReference(context.Background(), st, b, ref)
	if err != nil {
		return err
	}
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "", "json":
		data, err := templates.MarshalCanonicalJSON(ir)
		if err != nil {
			return err
		}
		var v any
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		out, err := json.MarshalIndent(v, "", "  ")
		if err != nil {
			return err
		}
		_, _ = w.Write(out)
		_, _ = w.Write([]byte("\n"))
		return nil
	case "yaml":
		data, err := templates.ExportIRAsYAML(ir)
		if err != nil {
			return err
		}
		_, _ = w.Write(data)
		return nil
	case "toml":
		data, err := templates.ExportIRAsTOML(ir)
		if err != nil {
			return err
		}
		_, _ = w.Write(data)
		return nil
	default:
		return fmt.Errorf("export: unsupported format %q (supported: json, yaml, toml)", format)
	}
}

// RunOpenTemplate opens a workspace from a template id (DB-imported or config); same behavior as [RunOpenWorkspace].
func RunOpenTemplate(w io.Writer, configDir, templateID, targetType, targetID string) error {
	return RunOpenWorkspace(w, configDir, templateID, targetType, targetID)
}

// ParseTemplateImportFlags returns path, format, storeRaw, rest.
func ParseTemplateImportFlags(args []string) (path, format string, storeRaw bool, rest []string) {
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--format":
			if i+1 < len(args) {
				format = args[i+1]
				i++
			}
		case "--store-raw":
			storeRaw = true
		default:
			if strings.HasPrefix(args[i], "--format=") {
				format = strings.TrimPrefix(args[i], "--format=")
			} else if path == "" {
				path = args[i]
			} else {
				rest = append(rest, args[i])
			}
		}
	}
	return
}

// ParseExportFormat returns format value after --format (default json).
func ParseExportFormat(args []string) (format string, rest []string) {
	format = "json"
	for i := 0; i < len(args); i++ {
		if args[i] == "--format" && i+1 < len(args) {
			format = args[i+1]
			i++
			continue
		}
		if strings.HasPrefix(args[i], "--format=") {
			format = strings.TrimPrefix(args[i], "--format=")
			continue
		}
		rest = append(rest, args[i])
	}
	return
}

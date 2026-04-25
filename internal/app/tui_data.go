package app

import (
	"context"
	"sort"

	"github.com/joshuagrant/cockpit/internal/health"
	"github.com/joshuagrant/cockpit/internal/inspect"
	"github.com/joshuagrant/cockpit/internal/state"
	"github.com/joshuagrant/cockpit/internal/templates"
	"github.com/joshuagrant/cockpit/internal/tmux"
	"github.com/joshuagrant/cockpit/internal/workspaces"
	"github.com/joshuagrant/cockpit/pkg/models"
)

// TUIService is the app-layer facade used by the Bubble Tea shell.
// It exposes existing reports and workspace actions without moving backend logic into the UI.
type TUIService struct {
	ConfigDir string
}

// NewTUIService returns a UI-facing app service for a config directory.
func NewTUIService(configDir string) *TUIService {
	return &TUIService{ConfigDir: MustExpandConfigDir(configDir)}
}

// TUISnapshot is the data rendered by the cockpit shell.
type TUISnapshot struct {
	Doctor     *health.DoctorData
	Workspaces []state.Workspace
	Templates  []TUITemplate
	Sessions   *inspect.SessionsReport
	Targets    map[string][]TUITargetOption
}

// TUITemplate is a normalized template row for display and dispatch.
type TUITemplate struct {
	Ref         string
	RowID       string
	LogicalID   string
	Name        string
	Source      string
	SourcePath  string
	TargetKinds []string
	Tags        []string
	Description string
	Windows     int
	Panes       int
	UpdatedAt   string
}

// TUITargetOption is target registry data shaped for picker display.
type TUITargetOption struct {
	Kind   string
	ID     string
	Label  string
	Detail string
	Tags   []string
}

// LoadSnapshot gathers the same truthful data exposed by doctor, workspace list, template list, and inspect sessions.
func (s *TUIService) LoadSnapshot(ctx context.Context) (*TUISnapshot, error) {
	configDir := MustExpandConfigDir(s.ConfigDir)
	_, doctor := health.Ctx{ConfigDir: configDir, Tmux: &tmux.Client{}, WithConsistency: true}.GatherDoctor(ctx)
	b, st, err := OpenStateFromConfigDir(configDir)
	if err != nil {
		return &TUISnapshot{Doctor: doctor}, err
	}
	defer st.Close()

	rows, err := st.ListWorkspaces(ctx)
	if err != nil {
		return nil, err
	}
	tpls, err := loadUITemplates(ctx, st, b)
	if err != nil {
		return nil, err
	}
	en := inspect.NewEngine(b, st, &tmux.Client{})
	sessions, err := en.BuildSessionsReport(ctx)
	if err != nil {
		return nil, err
	}
	return &TUISnapshot{Doctor: doctor, Workspaces: rows, Templates: tpls, Sessions: sessions, Targets: loadUITargets(b)}, nil
}

func loadUITemplates(ctx context.Context, st *state.Store, b *models.Bundle) ([]TUITemplate, error) {
	var out []TUITemplate
	rows, err := st.ListTemplates(ctx)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		ir, err := templates.UnmarshalCanonicalJSON([]byte(row.CanonicalJSON))
		if err != nil {
			return nil, err
		}
		out = append(out, templateFromIR(row.ID, row.ID, row.LogicalID, row.Name, sourceLabel(row), sourcePath(row.SourcePath), row.UpdatedAt, ir))
	}
	if b != nil {
		for _, t := range b.Templates {
			ir, err := templates.FromWorkspaceTemplate(&t)
			if err != nil {
				return nil, err
			}
			out = append(out, templateFromIR(t.ID, "", ir.ID, ir.Label, "bundle", "", "", ir))
		}
	}
	return out, nil
}

func templateFromIR(ref, rowID, logicalID, name, source, sourcePath, updatedAt string, ir *templates.IR) TUITemplate {
	if ir == nil {
		return TUITemplate{Ref: ref, RowID: rowID, LogicalID: logicalID, Name: name, Source: source, SourcePath: sourcePath, UpdatedAt: updatedAt}
	}
	panes := 0
	for _, w := range ir.Windows {
		panes += len(w.Panes)
	}
	if name == "" {
		name = ir.Label
	}
	if logicalID == "" {
		logicalID = ir.ID
	}
	return TUITemplate{
		Ref: ref, RowID: rowID, LogicalID: logicalID, Name: name, Source: source, SourcePath: sourcePath,
		TargetKinds: append([]string(nil), ir.TargetKinds...), Tags: append([]string(nil), ir.Tags...),
		Description: ir.Description, Windows: len(ir.Windows), Panes: panes, UpdatedAt: updatedAt,
	}
}

func sourceLabel(row state.StoredTemplate) string {
	if row.IsImported {
		if row.SourceFormat != "" {
			return "imported/" + row.SourceFormat
		}
		return "imported"
	}
	if row.IsBuiltin {
		return "builtin"
	}
	return "sqlite"
}

func sourcePath(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func loadUITargets(b *models.Bundle) map[string][]TUITargetOption {
	out := map[string][]TUITargetOption{
		"host":    nil,
		"cluster": nil,
		"project": nil,
	}
	if b == nil {
		return out
	}
	for _, h := range b.Hosts {
		out["host"] = append(out["host"], TUITargetOption{
			Kind: "host", ID: h.ID, Label: firstNonEmpty(h.Label, h.ID), Detail: h.SSH, Tags: append([]string(nil), h.Tags...),
		})
	}
	for _, c := range b.Clusters {
		out["cluster"] = append(out["cluster"], TUITargetOption{
			Kind: "cluster", ID: c.ID, Label: firstNonEmpty(c.Label, c.ID), Detail: firstNonEmpty(c.KubeContext, c.DefaultNamespace), Tags: append([]string(nil), c.Tags...),
		})
	}
	for _, p := range b.Projects {
		out["project"] = append(out["project"], TUITargetOption{
			Kind: "project", ID: p.ID, Label: firstNonEmpty(p.Label, p.ID), Detail: p.Path, Tags: append([]string(nil), p.Tags...),
		})
	}
	for k := range out {
		sort.Slice(out[k], func(i, j int) bool {
			if out[k][i].ID == out[k][j].ID {
				return out[k][i].Label < out[k][j].Label
			}
			return out[k][i].ID < out[k][j].ID
		})
	}
	return out
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// InspectWorkspace returns the existing inspection model for a selected workspace.
func (s *TUIService) InspectWorkspace(ctx context.Context, id string) (inspect.WorkspaceView, error) {
	b, st, err := OpenStateFromConfigDir(MustExpandConfigDir(s.ConfigDir))
	if err != nil {
		return inspect.WorkspaceView{}, err
	}
	defer st.Close()
	return inspect.NewEngine(b, st, &tmux.Client{}).InspectWorkspace(ctx, id)
}

// ResumeWorkspace dispatches the existing resume flow.
func (s *TUIService) ResumeWorkspace(ctx context.Context, id string) (string, error) {
	b, st, err := OpenStateFromConfigDir(MustExpandConfigDir(s.ConfigDir))
	if err != nil {
		return "", err
	}
	defer st.Close()
	return workspaces.NewService(b, st, &tmux.Client{}).ResumeWorkspace(ctx, id)
}

// OpenWorkspace dispatches the existing open/reopen flow for a persisted workspace id.
func (s *TUIService) OpenWorkspace(ctx context.Context, id string) (string, error) {
	b, st, err := OpenStateFromConfigDir(MustExpandConfigDir(s.ConfigDir))
	if err != nil {
		return "", err
	}
	defer st.Close()
	return workspaces.NewService(b, st, &tmux.Client{}).OpenByName(ctx, id, "", "")
}

// OpenTemplate dispatches the existing template open flow.
func (s *TUIService) OpenTemplate(ctx context.Context, ref, targetType, targetID string) (string, error) {
	b, st, err := OpenStateFromConfigDir(MustExpandConfigDir(s.ConfigDir))
	if err != nil {
		return "", err
	}
	defer st.Close()
	return workspaces.NewService(b, st, &tmux.Client{}).OpenByName(ctx, ref, targetType, targetID)
}

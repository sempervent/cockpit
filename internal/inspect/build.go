package inspect

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/joshuagrant/cockpit/internal/state"
	"github.com/joshuagrant/cockpit/internal/tmux"
	"github.com/joshuagrant/cockpit/pkg/models"
)

// Engine correlates config, SQLite, and tmux for inspection.
type Engine struct {
	St     *state.Store
	TC     *tmux.Client
	Bundle *models.Bundle
	// Pfx is [models.Global.Tmux.SessionPrefix] (e.g. "blackframe")
	Pfx string
}

// NewEngine returns an engine; [pfx] defaults to "blackframe" when empty.
func NewEngine(b *models.Bundle, st *state.Store, tc *tmux.Client) *Engine {
	if b == nil {
		return &Engine{}
	}
	p := b.Global.Tmux.SessionPrefix
	if p == "" {
		p = "blackframe"
	}
	return &Engine{St: st, TC: tc, Bundle: b, Pfx: p}
}

// BuildSessionsReport lists all stored workspaces, live tmux, and orphan sessions.
func (e *Engine) BuildSessionsReport(ctx context.Context) (*SessionsReport, error) {
	if e.St == nil {
		return nil, fmt.Errorf("inspect: no state store")
	}
	rep := &SessionsReport{SessionPrefix: e.Pfx}
	rows, err := e.St.ListWorkspaces(ctx)
	if err != nil {
		return nil, err
	}
	knownSess := make(map[string]struct{}, len(rows))
	for _, w := range rows {
		knownSess[w.TmuxSession] = struct{}{}
	}
	if e.TC != nil && e.TC.IsAvailable() {
		if err := e.addOrphans(ctx, knownSess, rep); err != nil {
			rep.Warnings = append(rep.Warnings, "list orphan sessions: "+err.Error())
		}
	} else {
		rep.Warnings = append(rep.Warnings, "tmux unavailable: orphan session scan skipped")
	}
	for _, w := range rows {
		binds, err2 := e.St.ListPaneBindingsByWorkspace(ctx, w.ID)
		if err2 != nil {
			return nil, err2
		}
		v, werr := e.viewForWorkspace(ctx, w, binds)
		if werr != nil {
			rep.Warnings = append(rep.Warnings, werr.Error())
		}
		rep.Workspaces = append(rep.Workspaces, v)
	}
	return rep, nil
}

// InspectFull returns the persisted row, bindings, and correlation view; stamps last_inspected in SQLite.
func (e *Engine) InspectFull(ctx context.Context, id string) (state.Workspace, []state.PaneBinding, WorkspaceView, error) {
	if e.St == nil {
		return state.Workspace{}, nil, WorkspaceView{}, fmt.Errorf("inspect: no state store")
	}
	w, err := e.St.GetWorkspace(ctx, id)
	if err != nil {
		return state.Workspace{}, nil, WorkspaceView{}, err
	}
	binds, err := e.St.ListPaneBindingsByWorkspace(ctx, id)
	if err != nil {
		return state.Workspace{}, nil, WorkspaceView{}, err
	}
	v, werr := e.viewForWorkspace(ctx, w, binds)
	now := e.nowRFC()
	_ = e.St.SetLastInspectedAt(ctx, w.ID, now, now)
	if werr != nil {
		return w, binds, v, werr
	}
	return w, binds, v, werr
}

// InspectWorkspace returns a single detailed view and stamps last_inspected in SQLite.
func (e *Engine) InspectWorkspace(ctx context.Context, id string) (WorkspaceView, error) {
	_, _, v, err := e.InspectFull(ctx, id)
	return v, err
}

// Counts is a small aggregate (for doctor); does not write last_inspected.
func (e *Engine) Counts(ctx context.Context) (Counts, error) {
	var c Counts
	if e.St == nil {
		c.StateErr = "no state store"
		return c, nil
	}
	rows, err := e.St.ListWorkspaces(ctx)
	if err != nil {
		c.StateErr = err.Error()
		return c, nil
	}
	c.Workspaces = len(rows)
	if e.TC == nil || !e.TC.IsAvailable() {
		c.TmuxErr = "tmux unavailable; consistency counts incomplete"
		return c, nil
	}
	known := make(map[string]struct{}, len(rows))
	for _, w := range rows {
		known[w.TmuxSession] = struct{}{}
	}
	for _, w := range rows {
		b, _ := e.St.ListPaneBindingsByWorkspace(ctx, w.ID)
		has, e1 := e.TC.HasSession(ctx, w.TmuxSession)
		if e1 != nil {
			c.TmuxErr = e1.Error()
			return c, nil
		}
		var live *tmux.LiveSession
		if has {
			ls, e2 := e.TC.ListLiveSession(ctx, w.TmuxSession)
			if e2 != nil {
				c.TmuxErr = e2.Error()
				return c, nil
			}
			live = &ls
		}
		v := BuildWorkspaceView(w, b, has, live)
		switch v.Class {
		case WsHealthy:
			c.Healthy++
		case WsStale:
			c.Stale++
		case WsDrifted:
			c.Drifted++
		}
	}
	// orphan sessions: prefix-managed and not a known TmuxSession name
	slist, err := e.TC.ListSessions(ctx)
	if err != nil {
		c.TmuxErr = err.Error()
		return c, nil
	}
	for _, s := range slist {
		name := s.Name
		if name == "" {
			name = strings.TrimPrefix(s.ID, "$")
		}
		if !tmux.IsBlackframeManagedSession(name, e.Pfx) {
			continue
		}
		if _, ok := known[name]; !ok {
			c.OrphanTmux++
		}
	}
	return c, nil
}

func (e *Engine) addOrphans(ctx context.Context, knownSess map[string]struct{}, rep *SessionsReport) error {
	slist, err := e.TC.ListSessions(ctx)
	if err != nil {
		return err
	}
	for _, s := range slist {
		name := s.Name
		if name == "" {
			continue
		}
		if !tmux.IsBlackframeManagedSession(name, e.Pfx) {
			continue
		}
		if _, ok := knownSess[name]; ok {
			continue
		}
		rep.OrphansTmux = append(rep.OrphansTmux, TmuxOrphan{SessionName: name, Class: WsOrphanTmux})
	}
	return nil
}

func (e *Engine) viewForWorkspace(ctx context.Context, w state.Workspace, binds []state.PaneBinding) (WorkspaceView, error) {
	if e.TC == nil || !e.TC.IsAvailable() {
		v := BuildWorkspaceView(w, binds, false, nil)
		v.Notes = append(v.Notes, "tmux unavailable: assumed session missing; install tmux to inspect")
		return v, fmt.Errorf("tmux unavailable for workspace %q", w.ID)
	}
	has, err := e.TC.HasSession(ctx, w.TmuxSession)
	if err != nil {
		return WorkspaceView{}, err
	}
	var live *tmux.LiveSession
	if has {
		ls, e2 := e.TC.ListLiveSession(ctx, w.TmuxSession)
		if e2 != nil {
			return WorkspaceView{}, e2
		}
		live = &ls
	}
	return BuildWorkspaceView(w, binds, has, live), nil
}

func (e *Engine) nowRFC() string {
	return time.Now().UTC().Format(time.RFC3339)
}
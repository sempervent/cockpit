package health

import (
	"context"
	"fmt"
	"strings"

	"github.com/joshuagrant/cockpit/internal/config"
	"github.com/joshuagrant/cockpit/internal/inspect"
	"github.com/joshuagrant/cockpit/internal/state"
	"github.com/joshuagrant/cockpit/internal/tmux"
	"github.com/joshuagrant/cockpit/pkg/models"
)

// DoctorData is a stable JSON snapshot for `blackframe doctor --json` (and debugging).
type DoctorData struct {
	Command   string   `json:"command"`
	Degraded  bool     `json:"degraded"`
	Remediate []string `json:"remediate,omitempty"` // short hints; same spirit as [Report.Errors] on stderr

	Config    ConfigState   `json:"config"`
	StateDB   *StateDBState `json:"state_db,omitempty"`
	Tmux      TmuxState     `json:"tmux"`
	// Consistency is set when [Ctx.WithConsistency] and config validate succeeded.
	Consistency *CountsJSON `json:"consistency,omitempty"`
	// Errors lists high-level failure messages (for scripts; still use stderr for full errors in CLI).
	Errors []string `json:"errors,omitempty"`
}

// ConfigState describes YAML load/validate.
type ConfigState struct {
	OK            bool   `json:"ok"`
	Directory     string `json:"directory,omitempty"`
	LoadError     string `json:"load_error,omitempty"`
	Valid         *bool  `json:"valid,omitempty"`
	ValidateError string `json:"validate_error,omitempty"`
}

// StateDBState describes the configured app.state_db path probe.
type StateDBState struct {
	OK     bool   `json:"ok"`
	Note   string `json:"note,omitempty"`
	Empty  bool   `json:"not_configured"`
}

// TmuxState is tmux on PATH and version.
type TmuxState struct {
	Available    bool   `json:"available"`
	Version      string `json:"version,omitempty"`
	VersionError string `json:"version_error,omitempty"`
}

// CountsJSON matches [inspect.Counts] with json tags for scripts.
type CountsJSON struct {
	Workspaces int    `json:"workspaces"`
	Healthy    int    `json:"healthy"`
	Stale      int    `json:"stale"`
	Drifted    int    `json:"drifted"`
	OrphanTmux int    `json:"orphan_tmux"`
	StateError string `json:"state_error,omitempty"`
	TmuxError  string `json:"tmux_error,omitempty"`
	OK         bool   `json:"ok"`
	Summary    string `json:"summary"`
}

// GatherDoctor runs the same probes as [Ctx.BuildReport] and returns a [Report] and [DoctorData].
func (ctx Ctx) GatherDoctor(c context.Context) (*Report, *DoctorData) {
	d := &DoctorData{Command: "doctor"}
	r := &Report{}

	trim := strings.TrimSpace(ctx.ConfigDir)
	if trim == "" {
		d.Config.OK = false
		d.Errors = append(d.Errors, "config directory is not set")
		d.Degraded = true
		d.Config.LoadError = "no directory"
		d.Remediate = append(d.Remediate, "set -C or BLACKFRAME_CONFIG_DIR to a config directory")
		r.Errors = append(r.Errors, fmt.Errorf("config directory is not set"))
		r.Checks = append(r.Checks, Check{Name: "config", OK: false, Note: "no directory"})
		return r, d
	}
	d.Config.Directory = trim

	tc := ctx.Tmux
	if tc == nil {
		tc = &tmux.Client{}
	}

	loaded, err := config.LoadDir(ctx.ConfigDir)
	if err != nil {
		d.Config.OK = false
		d.Config.LoadError = err.Error()
		d.Errors = append(d.Errors, "config: "+err.Error())
		d.Degraded = true
		r.Errors = append(r.Errors, fmt.Errorf("config: %w", err))
		r.Checks = append(r.Checks, Check{Name: "config", OK: false, Note: "load failed"})
		r.Checks = append(r.Checks, Check{Name: "state_db", OK: true, Note: "skipped (config not loaded)"})
	} else {
		if loaded.ConfigDir != "" {
			d.Config.Directory = loaded.ConfigDir
		} else {
			d.Config.Directory = ctx.ConfigDir
		}
		d.Config.OK = true
		valErr := config.Validate(loaded)
		if valErr != nil {
			vf := false
			d.Config.Valid = &vf
			d.Config.ValidateError = valErr.Error()
			d.Errors = append(d.Errors, "config validate: "+valErr.Error())
			d.Degraded = true
			r.Errors = append(r.Errors, fmt.Errorf("config validate: %w", valErr))
			r.Checks = append(r.Checks, Check{Name: "config", OK: false, Note: "invalid"})
		} else {
			vt := true
			d.Config.Valid = &vt
			r.Checks = append(r.Checks, Check{Name: "config", OK: true, Note: loaded.ConfigDir})
		}
		if loaded.Global.App.StateDB != "" {
			note, ok := checkStatePath(loaded.Global.App.StateDB)
			d.StateDB = &StateDBState{OK: ok, Note: note, Empty: false}
			if !ok {
				d.Degraded = true
			}
			r.Checks = append(r.Checks, Check{Name: "state_db", OK: ok, Note: note})
		} else {
			d.StateDB = &StateDBState{OK: true, Note: "not set (deferred to sqlite default)", Empty: true}
			r.Checks = append(r.Checks, Check{Name: "state_db", OK: true, Note: "not set (deferred to sqlite store)"})
		}
		if valErr == nil && ctx.WithConsistency {
			applyConsistencyProbe(c, &loaded, tc, r, d)
		}
	}
	if !tc.IsAvailable() {
		d.Tmux.Available = false
		d.Errors = append(d.Errors, "tmux: not on PATH or not found")
		d.Degraded = true
		d.Remediate = append(d.Remediate, "install tmux or set PATH so blackframe can orchestrate panes")
		r.Errors = append(r.Errors, fmt.Errorf("tmux: not on PATH or not found"))
		r.Checks = append(r.Checks, Check{Name: "tmux", OK: false, Note: "unavailable"})
	} else {
		ver, errV := tc.Version(c)
		d.Tmux.Available = true
		if errV != nil {
			d.Tmux.VersionError = errV.Error()
			d.Errors = append(d.Errors, errV.Error())
			d.Degraded = true
			r.Errors = append(r.Errors, errV)
			r.Checks = append(r.Checks, Check{Name: "tmux", OK: false, Note: "version check failed"})
		} else {
			d.Tmux.Version = ver
			r.Checks = append(r.Checks, Check{Name: "tmux", OK: true, Note: "version " + ver})
		}
	}
	// recompute degraded from any failed check
	for _, ch := range r.Checks {
		if !ch.OK {
			d.Degraded = true
			break
		}
	}
	return r, d
}

// applyConsistencyProbe mirrors the former [applyConsistencyChecks] and fills [DoctorData.Consistency].
func applyConsistencyProbe(ctx context.Context, b *models.Bundle, tc *tmux.Client, r *Report, d *DoctorData) {
	p := config.StateDBPath(b.Global)
	st, err := state.Open(p)
	if err != nil {
		r.Errors = append(r.Errors, fmt.Errorf("consistency: state db: %w", err))
		r.Checks = append(r.Checks, Check{Name: "consistency", OK: false, Note: "could not open state: " + err.Error()})
		d.Errors = append(d.Errors, r.Errors[len(r.Errors)-1].Error())
		d.Consistency = &CountsJSON{OK: false, Summary: "could not open state: " + err.Error(), StateError: err.Error()}
		d.Remediate = append(d.Remediate, "check app.state_db path in config and permissions")
		return
	}
	defer st.Close()
	en := inspect.NewEngine(b, st, tc)
	c, err := en.Counts(ctx)
	if err != nil {
		r.Checks = append(r.Checks, Check{Name: "consistency", OK: false, Note: err.Error()})
		d.Errors = append(d.Errors, "consistency: "+err.Error())
		d.Consistency = &CountsJSON{OK: false, Summary: err.Error(), TmuxError: err.Error()}
		return
	}
	if c.StateErr != "" {
		r.Checks = append(r.Checks, Check{Name: "consistency", OK: false, Note: c.StateErr})
		d.Errors = append(d.Errors, c.StateErr)
		d.Consistency = &CountsJSON{OK: false, Summary: c.StateErr, StateError: c.StateErr, Workspaces: c.Workspaces}
		return
	}
	note := fmt.Sprintf("workspaces %d, healthy %d, stale %d, drifted %d, orphan tmux %d", c.Workspaces, c.Healthy, c.Stale, c.Drifted, c.OrphanTmux)
	deg := c.TmuxErr != "" || c.Stale > 0 || c.Drifted > 0 || c.OrphanTmux > 0
	if c.TmuxErr != "" {
		note = note + " (" + c.TmuxErr + ")"
	}
	r.Checks = append(r.Checks, Check{Name: "consistency", OK: !deg, Note: note})
	if deg {
		d.Remediate = append(d.Remediate, "review `inspect sessions`, then `repair` or `open` as needed")
	}
	d.Consistency = &CountsJSON{
		Workspaces: c.Workspaces, Healthy: c.Healthy, Stale: c.Stale, Drifted: c.Drifted, OrphanTmux: c.OrphanTmux,
		StateError: c.StateErr, TmuxError: c.TmuxErr, OK: !deg, Summary: note,
	}
}

// BuildReport loads config, validates it, and probes tmux for a [Report].
func (ctx Ctx) BuildReport(c context.Context) *Report {
	r, _ := ctx.GatherDoctor(c)
	return r
}

// Package ui implements the thin Bubble Tea cockpit shell.
package ui

import (
	"context"

	"github.com/joshuagrant/cockpit/internal/app"
	"github.com/joshuagrant/cockpit/internal/inspect"
)

// Backend is the app/service boundary used by the Bubble Tea shell.
type Backend interface {
	LoadSnapshot(context.Context) (*app.TUISnapshot, error)
	InspectWorkspace(context.Context, string) (inspect.WorkspaceView, error)
	ResumeWorkspace(context.Context, string) (string, error)
	OpenWorkspace(context.Context, string) (string, error)
	OpenTemplate(context.Context, string, string, string) (string, error)
}

type viewID int

const (
	viewHome viewID = iota
	viewWorkspaces
	viewTemplates
	viewSessions
)

func (v viewID) String() string {
	switch v {
	case viewHome:
		return "Home"
	case viewWorkspaces:
		return "Workspaces"
	case viewTemplates:
		return "Templates"
	case viewSessions:
		return "Sessions"
	default:
		return "Unknown"
	}
}

type loadResultMsg struct {
	data *app.TUISnapshot
	err  error
}

type actionResultMsg struct {
	summary string
	err     error
	refresh bool
}

type inspectResultMsg struct {
	view inspect.WorkspaceView
	err  error
}

type targetPickerStage int

const (
	pickerKind targetPickerStage = iota
	pickerTarget
	pickerManual
)

type targetPickerState struct {
	template app.TUITemplate
	kinds    []string

	stage        targetPickerStage
	selectedKind string
	kindCursor   int
	targetCursor int
	manual       string
}

package tmux

// SessionInfo is a parsed row from [Client.ListSessions].
type SessionInfo struct {
	ID       string
	Name     string
	Attached bool
}

// WindowInfo is a parsed row from [Client.ListWindows].
type WindowInfo struct {
	ID    string
	Index string
	Name  string
}

// PaneInfo is a parsed row from [Client.ListPanes].
type PaneInfo struct {
	PaneID          string
	PaneIndex       string
	WindowIndex     string
	WindowName      string
	Title           string
	CurrentCommand  string
}

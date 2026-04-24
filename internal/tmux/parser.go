package tmux

import (
	"fmt"
	"strings"
)

// ParseListSessionsOutput parses the machine-oriented output of:
//
//	tmux list-sessions -F '#{session_id}	#{session_name}	#{?session_attached,1,0}'
func ParseListSessionsOutput(data string) ([]SessionInfo, error) {
	lines := splitLines(data)
	if len(lines) == 0 {
		return nil, nil
	}
	var out []SessionInfo
	for n, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < 2 {
			return nil, fmt.Errorf("session line %d: expected at least 2 tab fields, got %d", n+1, len(parts))
		}
		si := SessionInfo{ID: parts[0], Name: parts[1]}
		if len(parts) > 2 {
			si.Attached = parts[2] == "1"
		}
		out = append(out, si)
	}
	return out, nil
}

// ParseListWindowsOutput parses:
//
//	tmux list-windows -F '#{window_id}	#{window_index}	#{window_name}'
func ParseListWindowsOutput(data string) ([]WindowInfo, error) {
	lines := splitLines(data)
	if len(lines) == 0 {
		return nil, nil
	}
	var out []WindowInfo
	for n, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < 3 {
			return nil, fmt.Errorf("window line %d: expected 3 tab fields, got %d", n+1, len(parts))
		}
		out = append(out, WindowInfo{ID: parts[0], Index: parts[1], Name: parts[2]})
	}
	return out, nil
}

// ParseListPanesOutput parses:
//
//	tmux list-panes -F '#{pane_id}	#{pane_index}	#{window_index}	#{window_name}	#{pane_title}	#{pane_current_command}'
func ParseListPanesOutput(data string) ([]PaneInfo, error) {
	lines := splitLines(data)
	if len(lines) == 0 {
		return nil, nil
	}
	var out []PaneInfo
	for n, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < 4 {
			return nil, fmt.Errorf("pane line %d: expected at least 4 tab fields, got %d", n+1, len(parts))
		}
		pi := PaneInfo{
			PaneID:      parts[0],
			PaneIndex:   parts[1],
			WindowIndex: parts[2],
			WindowName:  parts[3],
		}
		if len(parts) > 4 {
			pi.Title = parts[4]
		}
		if len(parts) > 5 {
			pi.CurrentCommand = parts[5]
		}
		out = append(out, pi)
	}
	return out, nil
}

// ParseTmuxVersion parses a line like "tmux 3.4" from `tmux -V`.
func ParseTmuxVersion(line string) (ver string) {
	s := strings.TrimSpace(line)
	// Tolerate: "tmux 3.4" or "tmux 3.4" with extra
	if i := strings.Index(s, "tmux"); i >= 0 {
		s = strings.TrimSpace(s[i+len("tmux"):])
	}
	return s
}

func splitLines(s string) []string {
	if s == "" {
		return nil
	}
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	lines := strings.Split(s, "\n")
	// remove trailing empty
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

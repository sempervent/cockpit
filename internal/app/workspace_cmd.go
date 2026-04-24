package app

import (
	"context"
	"io"
	"os"
	"strings"

	"github.com/joshuagrant/cockpit/internal/tmux"
	"github.com/joshuagrant/cockpit/internal/workspaces"
)

// RunWorkspaceList prints every stored workspace.
func RunWorkspaceList(w io.Writer, configDir string) error {
	if w == nil {
		w = os.Stdout
	}
	b, st, err := OpenStateFromConfigDir(configDir)
	if err != nil {
		return err
	}
	defer st.Close()
	svc := workspaces.NewService(b, st, &tmux.Client{})
	t, e := svc.ListText(context.Background())
	if e != nil {
		return e
	}
	_, _ = io.WriteString(w, t)
	return nil
}

// RunWorkspaceInspect prints one workspace.
func RunWorkspaceInspect(w io.Writer, configDir, id string) error {
	if w == nil {
		w = os.Stdout
	}
	b, st, err := OpenStateFromConfigDir(configDir)
	if err != nil {
		return err
	}
	defer st.Close()
	svc := workspaces.NewService(b, st, &tmux.Client{})
	t, e := svc.InspectText(context.Background(), id)
	if e != nil {
		return e
	}
	_, _ = io.WriteString(w, t)
	return nil
}

// RunOpenWorkspace opens a template or stored workspace id. targetType may be empty if inferrable.
func RunOpenWorkspace(w io.Writer, configDir, name, targetType, targetID string) error {
	if w == nil {
		w = os.Stdout
	}
	b, st, err := OpenStateFromConfigDir(configDir)
	if err != nil {
		return err
	}
	defer st.Close()
	svc := workspaces.NewService(b, st, &tmux.Client{})
	s, e := svc.OpenByName(context.Background(), name, targetType, targetID)
	if e != nil {
		return e
	}
	_, _ = io.WriteString(w, s+"\n")
	return nil
}

// RunResumeWorkspace runs `resume workspace <id>`.
func RunResumeWorkspace(w io.Writer, configDir, id string) error {
	if w == nil {
		w = os.Stdout
	}
	b, st, err := OpenStateFromConfigDir(configDir)
	if err != nil {
		return err
	}
	defer st.Close()
	svc := workspaces.NewService(b, st, &tmux.Client{})
	s, e := svc.ResumeWorkspace(context.Background(), id)
	if e != nil {
		return e
	}
	_, _ = io.WriteString(w, s+"\n")
	return nil
}

// ParseTargetFlags returns positional args and --target-type / --target-id values in any order.
func ParseTargetFlags(args []string) (rest []string, targetType, targetID string) {
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--target-type":
			if i+1 < len(args) {
				targetType = args[i+1]
				i++
			}
		case "--target-id":
			if i+1 < len(args) {
				targetID = args[i+1]
				i++
			}
		default:
			if strings.HasPrefix(args[i], "--target-type=") {
				targetType = strings.TrimPrefix(args[i], "--target-type=")
			} else if strings.HasPrefix(args[i], "--target-id=") {
				targetID = strings.TrimPrefix(args[i], "--target-id=")
			} else {
				rest = append(rest, args[i])
			}
		}
	}
	return
}

package tmux

import (
	"context"
	"errors"
	"fmt"
	"os"
	osexec "os/exec"
	"strings"
	"sync"
)

// DefaultProgram is the tmux binary name resolved via $PATH.
const DefaultProgram = "tmux"

// Client shells out to tmux; all subcommands are constructed here. Do not invoke tmux elsewhere in the app.
type Client struct {
	// Program is the tmux binary name or path. Empty means [DefaultProgram] resolved with exec.LookPath.
	Program string
	// Dir, if set, is the working directory for tmux.
	Dir string
	// Env, if set, is the process environment. Empty means the current process environment.
	Env []string
	// resolved is cached [exec.LookPath] result
	resolved   string
	resolveErr error
	resolveMu  sync.Mutex
}

// IsAvailable reports whether a tmux binary is present on $PATH. If false, [Version] and session ops will fail.
func (c *Client) IsAvailable() bool {
	_, err := c.resolve()
	return err == nil
}

// Version runs `tmux -V` and returns the version string, e.g. "3.4".
func (c *Client) Version(ctx context.Context) (string, error) {
	if err := c.requireAvailable(); err != nil {
		return "", err
	}
	out, stderr, err := c.run(ctx, "-V")
	if err != nil {
		return "", fmt.Errorf("tmux -V: %w: %s", err, strings.TrimSpace(string(stderr)))
	}
	return strings.TrimSpace(ParseTmuxVersion(string(out))), nil
}

// HasSession reports whether the named session exists (tmux has-session -t <name>).
func (c *Client) HasSession(ctx context.Context, name string) (bool, error) {
	if name == "" {
		return false, errors.New("tmux HasSession: empty session name")
	}
	if err := c.requireAvailable(); err != nil {
		return false, err
	}
	_, stderr, err := c.run(ctx, "has-session", "-t", name)
	if err == nil {
		return true, nil
	}
	var exitErr *osexec.ExitError
	if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 {
		// "can't find session" / not found
		_ = stderr
		return false, nil
	}
	return false, fmt.Errorf("tmux has-session: %w: %s", err, strings.TrimSpace(string(stderr)))
}

// ListSessions lists all sessions in the current tmux server.
func (c *Client) ListSessions(ctx context.Context) ([]SessionInfo, error) {
	if err := c.requireAvailable(); err != nil {
		return nil, err
	}
	// -F: machine output; \t is explicit tab in format string
	out, stderr, err := c.run(ctx, "list-sessions",
		"-F", "#{session_id}\t#{session_name}\t#{?session_attached,1,0}")
	if err != nil {
		return nil, fmt.Errorf("tmux list-sessions: %w: %s", err, strings.TrimSpace(string(stderr)))
	}
	return ParseListSessionsOutput(string(out))
}

// NewSession creates a new session. When detached is true, the session is created in the background (-d);
// when false, new-session is invoked without -d and may require a controlling terminal on some platforms.
func (c *Client) NewSession(ctx context.Context, name string, detached bool) error {
	if name == "" {
		return errors.New("tmux NewSession: empty session name")
	}
	if err := c.requireAvailable(); err != nil {
		return err
	}
	args := []string{"new-session", "-s", name}
	if detached {
		args = append(args, "-d")
	}
	_, stderr, err := c.run(ctx, args...)
	if err != nil {
		return fmt.Errorf("tmux new-session: %w: %s", err, strings.TrimSpace(string(stderr)))
	}
	return nil
}

// ListWindows lists windows in the given session name or id (tmux -t target).
func (c *Client) ListWindows(ctx context.Context, session string) ([]WindowInfo, error) {
	if session == "" {
		return nil, errors.New("tmux ListWindows: empty session")
	}
	if err := c.requireAvailable(); err != nil {
		return nil, err
	}
	out, stderr, err := c.run(ctx, "list-windows", "-t", session,
		"-F", "#{window_id}\t#{window_index}\t#{window_name}")
	if err != nil {
		return nil, fmt.Errorf("tmux list-windows: %w: %s", err, strings.TrimSpace(string(stderr)))
	}
	return ParseListWindowsOutput(string(out))
}

// ListPanes lists panes in the target (session, window, or window.pane) per tmux -t rules.
func (c *Client) ListPanes(ctx context.Context, target string) ([]PaneInfo, error) {
	if target == "" {
		return nil, errors.New("tmux ListPanes: empty target")
	}
	if err := c.requireAvailable(); err != nil {
		return nil, err
	}
	out, stderr, err := c.run(ctx, "list-panes", "-t", target,
		"-F", "#{pane_id}\t#{pane_index}\t#{window_index}\t#{window_name}\t#{pane_title}\t#{pane_current_command}")
	if err != nil {
		return nil, fmt.Errorf("tmux list-panes: %w: %s", err, strings.TrimSpace(string(stderr)))
	}
	return ParseListPanesOutput(string(out))
}

// CapturePane returns up to the last n lines of pane text (n <= 0 means a reasonable default of 5).
func (c *Client) CapturePane(ctx context.Context, paneID string, lines int) (string, error) {
	if paneID == "" {
		return "", errors.New("tmux CapturePane: empty paneID")
	}
	if err := c.requireAvailable(); err != nil {
		return "", err
	}
	if lines <= 0 {
		lines = 5
	}
	// -S: negative line is from the end; last N lines use -S from -(N-1) to -E -0.
	if lines < 1 {
		lines = 1
	}
	start := max(0, lines-1)
	args := []string{
		"capture-pane", "-p", "-t", paneID,
		"-E", "-0", "-S", fmt.Sprintf("-%d", start),
	}
	out, stderr, err := c.run(ctx, args...)
	if err != nil {
		return "", fmt.Errorf("tmux capture-pane: %w: %s", err, strings.TrimSpace(string(stderr)))
	}
	return string(out), nil
}

// SwitchClient switches the current client to a session or client target.
// If not running from within an attached tmux client, tmux typically returns an error; this is expected.
func (c *Client) SwitchClient(ctx context.Context, target string) error {
	if target == "" {
		return errors.New("tmux SwitchClient: empty target")
	}
	if err := c.requireAvailable(); err != nil {
		return err
	}
	_, stderr, err := c.run(ctx, "switch-client", "-t", target)
	if err != nil {
		return fmt.Errorf("tmux switch-client: %w: %s", err, strings.TrimSpace(string(stderr)))
	}
	return nil
}

func (c *Client) requireAvailable() error {
	_, err := c.resolve()
	return err
}

func (c *Client) resolve() (string, error) {
	c.resolveMu.Lock()
	defer c.resolveMu.Unlock()
	if c.resolved != "" && c.resolveErr == nil {
		return c.resolved, nil
	}
	if c.resolveErr != nil && c.resolved == "" {
		return "", c.resolveErr
	}
	name := c.Program
	if name == "" {
		name = DefaultProgram
	}
	p, err := osexec.LookPath(name)
	if err != nil {
		w := fmt.Errorf("tmux: %w: install tmux or set PATH", err)
		c.resolveErr = w
		return "", w
	}
	// On success, clear any previous failure
	c.resolved, c.resolveErr = p, nil
	return c.resolved, nil
}

func (c *Client) run(ctx context.Context, arg ...string) (stdout, stderr []byte, err error) {
	bin, err := c.resolve()
	if err != nil {
		return nil, nil, err
	}
	cmd := osexec.CommandContext(ctx, bin, arg...)
	if c.Dir != "" {
		cmd.Dir = c.Dir
	}
	if len(c.Env) > 0 {
		cmd.Env = c.Env
	} else {
		cmd.Env = os.Environ()
	}
	return cmdOutput(cmd)
}

func cmdOutput(cmd *osexec.Cmd) (stdout, stderr []byte, err error) {
	var ob, eb strings.Builder
	cmd.Stdout = &ob
	cmd.Stderr = &eb
	err = cmd.Run()
	return []byte(ob.String()), []byte(eb.String()), err
}

package tmux

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// Split is a pane split direction for [Client.SplitWindow].
// TMUX: -h = split into left|right; -v = top|bottom (naming in tmux man: split horizontally / vertically of the *pane*).
type Split int

const (
	SplitHorizontal Split = iota // -h: new pane to the right (treated as "split: right" in our templates)
	SplitVertical                // -v: new pane below (treat as "split: bottom")
)

// NewSessionWith creates a new detached session with a named first window, working directory, and
// shell one-liner. command is run via `sh -c` to avoid tmux key-name parsing on arbitrary strings.
// If workDir is empty, tmux picks a default. If firstWindow is empty, tmux default name is used.
func (c *Client) NewSessionWith(ctx context.Context, session, firstWindow, workDir, shCommand string) error {
	if session == "" {
		return errors.New("NewSessionWith: empty session name")
	}
	if err := c.requireAvailable(); err != nil {
		return err
	}
	args := []string{"new-session", "-d", "-s", session}
	if workDir != "" {
		args = append(args, "-c", workDir)
	}
	if firstWindow != "" {
		args = append(args, "-n", firstWindow)
	}
	// If empty, a minimal shell; workspace launch often passes a non-empty sh line.
	if shCommand == "" {
		shCommand = "exec $SHELL"
	}
	args = append(args, "sh", "-c", shCommand)
	_, stderr, err := c.run(ctx, args...)
	if err != nil {
		return fmt.Errorf("tmux new-session: %w: %s", err, strings.TrimSpace(string(stderr)))
	}
	return nil
}

// NewWindowInSession appends a window in session with one pane running sh -c.
func (c *Client) NewWindowInSession(ctx context.Context, session, windowName, workDir, shCommand string) error {
	if err := c.requireAvailable(); err != nil {
		return err
	}
	if shCommand == "" {
		shCommand = "exec $SHELL"
	}
	args := []string{"new-window", "-d", "-t", session}
	if workDir != "" {
		args = append(args, "-c", workDir)
	}
	if windowName != "" {
		args = append(args, "-n", windowName)
	}
	args = append(args, "sh", "-c", shCommand)
	_, stderr, err := c.run(ctx, args...)
	if err != nil {
		return fmt.Errorf("tmux new-window: %w: %s", err, strings.TrimSpace(string(stderr)))
	}
	return nil
}

// SplitWindow splits the target pane and runs sh -c in the new pane. -d keeps focus; -P -F returns new pane_id.
// target is a tmux -t name (e.g. session:0.0, %0).
func (c *Client) SplitWindow(ctx context.Context, target string, s Split, workDir, shCommand string) (newPaneID string, _ error) {
	if err := c.requireAvailable(); err != nil {
		return "", err
	}
	if shCommand == "" {
		shCommand = "exec $SHELL"
	}
	// -d: do not select the new pane; layout construction chains splits from a known -t
	args := []string{"split-window", "-d"}
	if s == SplitHorizontal {
		args = append(args, "-h")
	} else {
		args = append(args, "-v")
	}
	if workDir != "" {
		args = append(args, "-c", workDir)
	}
	args = append(args, "-F", "#{pane_id}", "-P", "-t", target, "sh", "-c", shCommand)
	out, stderr, err := c.run(ctx, args...)
	if err != nil {
		return "", fmt.Errorf("tmux split-window: %w: %s", err, strings.TrimSpace(string(stderr)))
	}
	return strings.TrimSpace(string(out)), nil
}

// FirstWindowTarget is the -t list target for window index 0 in a session.
func FirstWindowTarget(session string) string { return session + ":0" }

// SelectWindow selects a window in a session by index: session:0, session:1, ...
func (c *Client) SelectWindow(ctx context.Context, session, windowIndex string) error {
	if err := c.requireAvailable(); err != nil {
		return err
	}
	wt := session + ":" + windowIndex
	_, stderr, err := c.run(ctx, "select-window", "-t", wt)
	if err != nil {
		return fmt.Errorf("tmux select-window: %w: %s", err, strings.TrimSpace(string(stderr)))
	}
	return nil
}

// SelectPane selects a pane in a window.
func (c *Client) SelectPane(ctx context.Context, target string) error {
	if err := c.requireAvailable(); err != nil {
		return err
	}
	_, stderr, err := c.run(ctx, "select-pane", "-t", target)
	if err != nil {
		return fmt.Errorf("tmux select-pane: %w: %s", err, strings.TrimSpace(string(stderr)))
	}
	return nil
}

// KillSession kills a session by name (used only when we know it is app-owned).
func (c *Client) KillSession(ctx context.Context, name string) error {
	if err := c.requireAvailable(); err != nil {
		return err
	}
	_, stderr, err := c.run(ctx, "kill-session", "-t", name)
	if err != nil {
		return fmt.Errorf("tmux kill-session: %w: %s", err, strings.TrimSpace(string(stderr)))
	}
	return nil
}

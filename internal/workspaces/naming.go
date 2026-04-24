package workspaces

import (
	"regexp"
	"strings"
	"unicode"
)

var multiDash = regexp.MustCompile(`\-+`)

// BuildBaseWorkspaceID is a human-readable, filesystem-friendly slug. Colons and slashes are
// not allowed: tmux session names must be stable one-string identifiers in our CLI.
// Shape: "<template>--<targetType>--<targetId>" (double dash separates).
func BuildBaseWorkspaceID(templateID, targetType, targetID string) string {
	a := sanitizeIDPart(templateID, 24)
	b := sanitizeIDPart(targetType, 12)
	c := sanitizeIDPart(targetID, 20)
	if a == "" {
		a = "t"
	}
	if b == "" {
		b = "tt"
	}
	if c == "" {
		c = "x"
	}
	return strings.ToLower(a + "--" + b + "--" + c)
}

func sanitizeIDPart(s string, max int) string {
	if max <= 0 {
		max = 40
	}
	s = strings.TrimSpace(strings.ToLower(s))
	if s == "" {
		return ""
	}
	var b strings.Builder
	for _, r := range s {
		switch {
		case unicode.IsLetter(r) && r < unicode.MaxASCII:
			b.WriteRune(r)
		case unicode.IsNumber(r) && r < unicode.MaxASCII:
			b.WriteRune(r)
		case r == '-' || r == '_':
			b.WriteRune(r)
		default:
			if r == '.' || r == '@' {
				b.WriteRune('-')
			} else {
				b.WriteRune('-')
			}
		}
	}
	out := multiDash.ReplaceAllString(b.String(), "-")
	out = strings.Trim(out, "-")
	if max > 0 && len(out) > max {
		out = out[:max]
	}
	if out == "" {
		return "u"
	}
	return out
}

// SessionName returns the tmux session name. We join prefix and id with a hyphen, not a colon, so
// a later target "session:0" is unambiguous: only one colon separates the session from the window.
// (Prefix "id:more" with another ":0" would be parsed as session "id" and a bogus window in tmux.)
// Example: blackframe-cluster--cluster--homelab:0
func SessionName(sessionPrefix, workspaceID string) string {
	if sessionPrefix == "" {
		sessionPrefix = "blackframe"
	}
	return sessionPrefix + "-" + workspaceID
}

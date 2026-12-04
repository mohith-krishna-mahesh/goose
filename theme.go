package main

import "github.com/mohith-krishna-mahesh/go-textkit/token"

// This file is the terminal-specific half of highlighting. go-textkit returns
// semantic token kinds; this maps them to ANSI foreground colours. A GUI client
// would map the same kinds to paints instead, which is the point of the split.

const ansiReset = "\x1b[0m"

// ansiForKind returns the ANSI foreground sequence for a token kind, or the
// empty string for unhighlighted text.
func ansiForKind(kind token.Kind) string {
	switch kind {
	case token.Keyword:
		return "\x1b[38;5;198m" // Pink / Magenta
	case token.Function, token.Method:
		return "\x1b[38;5;75m" // Bright Blue
	case token.Type:
		return "\x1b[38;5;43m" // Cyan / Teal
	case token.String:
		return "\x1b[38;5;142m" // Olive / Green
	case token.Number:
		return "\x1b[38;5;208m" // Orange
	case token.Boolean, token.Constant:
		return "\x1b[38;5;141m" // Lavender / Purple
	case token.Comment:
		return "\x1b[38;5;243m" // Gray
	case token.Operator:
		return "\x1b[38;5;204m" // Salmon / Coral
	case token.Field:
		return "\x1b[38;5;222m" // Soft Yellow / Peach
	case token.Tag:
		return "\x1b[38;5;197m" // Crimson / Rose
	case token.Attribute:
		return "\x1b[38;5;117m" // Sky Blue
	case token.Punctuation:
		return "\x1b[38;5;246m" // Muted Gray
	case token.Variable, token.Builtin:
		return "\x1b[38;5;252m" // Light Gray
	default:
		return ""
	}
}

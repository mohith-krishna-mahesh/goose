# Goose — Project Plan

A simple, modeless terminal text editor written in Go.

## Design principles

- **No modes.** Always-insert. No Normal/Insert/Visual switching.
- **OS-familiar keybindings.** Ctrl-scheme (arrows, Home/End, Ctrl+S/O/Q/Z/Y/C/X/V/A) — not vim motions, not nano's arbitrary chords. Ctrl over Cmd because terminals can't reliably forward Cmd on macOS.
- **Simple over configurable.** Don't chase VSCode/Zed's visual polish or plugin ecosystems — stay a small, fast, single-purpose tool.
- **Shared selection model.** One anchor+cursor mechanism drives both keyboard selection (Shift+Arrow) and future mouse selection (v2) — build it once, reuse it.

## Commands

```
goose                    open a blank scratch buffer
goose <file>              edit <file>, creating it if it doesn't exist
goose quack <file>        read-only rendered view (e.g. Markdown rendered)
goose gander [-n N]       recently opened files, arrow-navigable, default N=5
goose help                list all commands
```

## Keybindings

| Key | Action |
|---|---|
| Arrows / Home / End / PgUp / PgDn | Move cursor |
| Shift+Arrow | Select text |
| Ctrl+Arrow | Move by word |
| Ctrl+A | Select all |
| Ctrl+C / Ctrl+X / Ctrl+V | Copy / cut / paste |
| Ctrl+Z / Ctrl+Y | Undo / redo |
| Ctrl+S | Save |
| Ctrl+O | Open file (browser popup) |
| Ctrl+Q | Quit |

## Roadmap

### v1 (current focus — everything below, no partial cuts)
- Always-insert editing: typing, Backspace/Delete
- Navigation: arrows, Home/End, PgUp/PgDn
- Selection: Shift+Arrow, Ctrl+Arrow word-jump
- Clipboard: Ctrl+C/X/V
- Undo/redo: Ctrl+Z/Y
- Select-all: Ctrl+A
- Save: Ctrl+S
- Open-file popup: Ctrl+O — modal overlay, navigate directories, Enter to open/descend, Esc to cancel, optional type-to-filter
- Quit: Ctrl+Q
- Status bar: filename, cursor position, modified indicator
- All CLI commands implemented: `goose`, `goose <file>`, `goose quack`, `goose gander`, `goose help`
- Recent files persisted to a file in config (not session-only)
- Language server (LSP) support: diagnostics, completion, go-to-definition
- Syntax highlighting: tree-sitter as the fast, always-available base layer; LSP semantic tokens layered on top for accuracy once available

### v2
- Mouse support: click to place cursor, click-drag to select, double-click word select, triple-click line select, scroll wheel — built on v1's shared selection model

### v3 (usage-driven — pick from, don't pre-plan all of it)
- Multi-cursor / multi-select
- Macros (record/replay)
- Regex find & replace
- Jump-to-line
- Marks/bookmarks
- Repeat-last-action

## Tech stack

- **Go** — implementation language
- **bubbletea** — application state/event loop (Elm architecture), mouse event handling
- **lipgloss** — layout and styling for the popup overlay and status bar
- **tree-sitter** (Go bindings) — base syntax highlighting
- LSP client (hand-rolled or lightweight library) — JSON-RPC over stdio to language servers
- Raw terminal mode — needed for reliable Ctrl+C interception (normally SIGINT) and mouse event reporting

## Repo structure

Two modules in two repositories. Goose owns the terminal UI; `go-textkit` owns
everything that is not terminal-specific so a GUI client can reuse it.

```
goose/
├── go.mod                    # requires the tagged go-textkit release
├── go.work (gitignored)      # optional: points at ../go-textkit for local hacking
│
├── main.go                   # entry point, arg parsing, subcommand dispatch
├── commands.go               # goose / <file> / quack / gander / help dispatch
├── editor.go                 # bubbletea Model + Update + View
├── keybinds.go               # movement, selection, editing, clipboard, rendering
├── highlight.go              # tree-sitter grammars + queries (cgo, Goose only)
├── theme.go                  # token.Kind → ANSI colour
├── utils.go                  # window chrome, recents, error reporting
└── viewer.go                 # read-only rendered view (quack)

../go-textkit/                 # github.com/mohith-krishna-mahesh/go-textkit
├── token/                    # Kind, Span, Set — span lookup with precedence
├── lang/                     # Detect(path, content), FromShebang
├── text/                     # graphemes, Buffer, History, Invisibles
├── diff/                     # Lines, Hunks, Stats
├── highlight/                # Highlighter interface, Func/None adapters
└── chroma/                   # pure-Go highlighter behind the same interface
```

### Why the split

- The harness and any GUI client need the buffer, undo history, highlight spans
  and diff view, but must not inherit a TUI or a C parser.
- `go-textkit` is cgo-free; Goose keeps Tree-Sitter for accuracy.
- Highlighting returns semantic spans (`token.Kind`), so the same result drives
  ANSI in the terminal and paints in a GUI.


import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"charm.land/glamour/v2"
	"charm.land/huh/v2"
	"charm.land/bubbles/v2/filepicker"
	"charm.land/bubbles/v2/viewport"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/help"
)

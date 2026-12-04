# Goose

A simple, modeless terminal text editor written in Go.

Goose is built as an alternative to nano and vim for people who don't want to learn a new interaction model just to edit a file — no modal editing, no unfamiliar keybindings. It behaves like a normal text field: arrow keys move the cursor, Ctrl+key does what you'd expect from any other app.

## Status

Early development. Core editing, LSP support, and syntax highlighting are being built as v1. Not yet ready for general use.

## Usage

```bash
goose                    # open a blank scratch buffer
goose <file>              # edit <file>, creating it if it doesn't exist
goose quack <file>        # open <file> in a read-only rendered view (e.g. Markdown)
goose gander [-n N]       # show the last N recently opened files (default 5)
goose help                # list all commands
```

## Keybindings

| Key | Action |
|---|---|
| Arrow keys / Home / End / PgUp / PgDn | Move cursor |
| Shift+Arrow | Select text |
| Ctrl+Arrow | Move by word |
| Ctrl+A | Select all |
| Ctrl+C / Ctrl+X / Ctrl+V | Copy / cut / paste |
| Ctrl+Z / Ctrl+Y | Undo / redo |
| Ctrl+S | Save |
| Ctrl+O | Open file (browse popup) |
| Ctrl+Q | Quit |

## Features (planned for v1)

- Always-insert editing — no modes to switch between
- Language server (LSP) support — diagnostics, completion, go-to-definition
- Syntax highlighting via tree-sitter, with LSP semantic tokens layered on top
- Persistent recent-files list (`goose gander`)

## Repository layout

Goose is the terminal editor; the reusable, UI-free parts live in a separate
repository, `go-textkit`, checked out next to this one.

```
goose/
├── main.go, commands.go      CLI dispatch (goose / <file> / quack / gander / help)
├── editor.go, keybinds.go    Bubble Tea model, keybindings, terminal rendering
├── highlight.go              Tree-Sitter grammars and queries (cgo, Goose only)
├── theme.go                  semantic token kinds → ANSI colours
└── utils.go, viewer.go       window chrome, read-only rendered view

../go-textkit/                 github.com/mohith-krishna-mahesh/go-textkit
├── token/                    Kind, Span, Set (span lookup per line)
├── lang/                     language detection from path or shebang
├── text/                     graphemes, Buffer, History, invisible characters
├── diff/                     line diff and hunks for approval previews
├── highlight/                the Highlighter interface
└── chroma/                   pure-Go highlighter (no cgo)
```

Goose keeps Tree-Sitter because it is the editor's accurate highlighter. The
split is deliberate: `go-textkit` never imports Bubble Tea, Lip Gloss or any
terminal package, and never depends on cgo, so a GUI client (for example a
Wails or Gio front end for the harness) can share the exact same buffer,
history, spans and diffs.

Highlighting is span-based: `highlight.go` returns `token.Set` values and
`theme.go` decides what a keyword looks like. Adding a new colour scheme means
editing `theme.go`, not the parser.

## Building from source

`go.work` points at `../go-textkit`, so a plain build works before the module is
published. Clone the two repos side by side:

```bash
git clone https://github.com/mohith-krishna-mahesh/goose.git
git clone https://github.com/mohith-krishna-mahesh/go-textkit.git
cd goose
go build -o goose .
```

With a different layout, edit the two paths in `go.work` (or delete `go.work`
and let the published module resolve normally).

### Using go-textkit from another project

`go-textkit` is designed to be its own repository. Publish it once:

```sh
cd go-textkit
git init && git add . && git commit -m "go-textkit v0.1.0"
git remote add origin git@github.com:mohith-krishna-mahesh/go-textkit.git
git push -u origin main
git tag v0.1.0 && git push origin v0.1.0
```

Then consume it the normal way from any module:

```sh
go get github.com/mohith-krishna-mahesh/go-textkit@v0.1.0
```

Keep `go.work` for local development: its `replace` line pins your checkout.
Remove that line to build against the published tag instead. Note that
`go mod tidy` in this module resolves the real module, so run it after the
first tag exists.

## License

TBD

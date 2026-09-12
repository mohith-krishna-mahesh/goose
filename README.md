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

## Building from source

```bash
git clone https://github.com/mohith-krishna-mahesh/goose.git
cd goose
go build -o goose .
```

## License

TBD

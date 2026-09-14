package main

const maxRecents = 500
const dirPermissions  = 0755
const filePermissions = 0644
const tabWidth = 4
const filePickerWidth = 60
const filePickerHeight = 24
const filePickerListHeight = 17


const helpMessage = `Usage: goose [command] [arguments]

		Commands:
  goose                 Open a blank scratch buffer
  goose <file>          Edit <file>, creating it if it doesn't exist
  goose quack <file>    Open <file> in read-only rendered view
  goose gander [-n N]   Show the last N recently opened files (default 5)
  goose help            Show this help message

		Keybindings:
  Arrows/Home/End/PgUp/PgDn   Move cursor
  Shift+Arrow                 Select text
  Ctrl+Arrow                  Move by word
  Ctrl+A                      Select all
  Ctrl+C / Ctrl+X / Ctrl+V    Copy / cut / paste
  Ctrl+Z / Ctrl+Y             Undo / redo
  Ctrl+S                      Save
  Ctrl+O                      Open file
  Ctrl+Q                      Quit`


const unknownCommandMessage = "Command not found. Use 'goose help' for a list of commands."

const couldNotCreateFileMessage = "Could not create file: "

const couldNotCreateBufferMessage = "Could not create scratch buffer: "

const couldNotOpenFileMessage = "Could not open file: "

const couldNotOpenRecentsMessage = "Could not open recents file: "

const fileNotFoundMessage = "File not found."

const couldNotStartEditorMessage = "Could not start editor: "

const couldNotViewEditorMessage = "Could not view editor: "

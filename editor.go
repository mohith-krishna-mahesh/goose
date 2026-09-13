package main

import (
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
)

type editorModel struct {
	content []string
	file string
	cursorLine int
	cursorCol int
	modified bool
	selecting  bool
	selectLine int
	selectCol  int
	history []editorState
	historyIndex int
}

type editorState struct {
	content    []string
	cursorLine int
	cursorCol  int
}

func (m editorModel) Init() tea.Cmd {
	return nil
}

func (m editorModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+q":
			return m, tea.Quit
		case "up":
			m.moveUp()
		case "down":
			m.moveDown()
		case "left":
			m.moveLeft()
		case "right":
			m.moveRight()
		case "shift+up":
			m.selectUp()
		case "shift+down":
			m.selectDown()
		case "shift+left":
			m.selectLeft()
		case "shift+right":
			m.selectRight()
		case "enter":
			m.enter()
		case "backspace":
			m.backspace()
		case "ctrl+a":
			m.selectAll()
		case "ctrl+c":
			m.copy()
		case "ctrl+x":
			m.cut()
		case "ctrl+v":
			m.paste()
		case "ctrl+z":
			m.undo()
		case "ctrl+y":
			m.redo()
		default:
			m.insertText([]rune(msg.Key().Text))
		}
	}
	return m, nil
}

func (m editorModel) View() tea.View {
	v := tea.NewView(m.selectedContent())
	v.AltScreen = true
	cursor := tea.NewCursor(m.cursorCol, m.cursorLine)
	cursor.Shape = tea.CursorBar
	v.Cursor = cursor
	return v
}

func startEditor(file string, content string) {
	lines := strings.Split(content, "\n")
	editor := tea.NewProgram(editorModel{
		content: lines,
		file: file,
		history: []editorState{{
			content: slices.Clone(lines),
			cursorLine: 0,
			cursorCol:  0,
		}},
	})
	_, err := editor.Run()
	if err != nil {
		reportError(couldNotStartEditorMessage, err)
	}
}

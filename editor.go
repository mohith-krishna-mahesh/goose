package main

import (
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
		case "enter":
			m.enter()
		case "backspace":
			m.backspace()
		case "ctrl+a":
			m.selectAll()
		default:
			m.insertText([]rune(msg.Key().Text))
		}
	}
	return m, nil
}

func (m editorModel) View() tea.View {
	content := strings.Join(m.content, "\n")
	v := tea.NewView(content)
	v.AltScreen = true
	cursor := tea.NewCursor(m.cursorCol, m.cursorLine)
	cursor.Shape = tea.CursorBar
	v.Cursor = cursor
	return v
}

func startEditor(file string, content string) {
	editor := tea.NewProgram(editorModel{
		content: strings.Split(content, "\n"),
		file: file,
		cursorLine: 0,
		cursorCol: 0,
		modified: false,
	})
	_, err := editor.Run()
	if err != nil {
		reportError(couldNotStartEditorMessage, err)
	}
}

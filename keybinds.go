package main

import (
	"context"
	"fmt"
	"os"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"golang.design/x/clipboard"
)

func (m *editorModel) moveUp() {
	if m.selecting {
		m.selecting = false
		return
	}
	if m.cursorLine > 0 {
		m.cursorLine--
		if m.cursorCol > len([]rune(m.content[m.cursorLine])) {
			m.cursorCol = len([]rune(m.content[m.cursorLine]))
		}
	}
}

func (m *editorModel) moveDown() {
	if m.selecting {
		m.selecting = false
		return
	}
	if m.cursorLine < len(m.content)-1 {
		m.cursorLine++
		if m.cursorCol > len([]rune(m.content[m.cursorLine])) {
			m.cursorCol = len([]rune(m.content[m.cursorLine]))
		}
	}
}

func (m *editorModel) moveLeft() {
	if m.selecting {
		m.collapseSelection(false)
		return
	}
	if m.cursorCol > 0 {
		m.cursorCol--
	} else if m.cursorLine > 0 {
		m.cursorLine--
		m.cursorCol = len([]rune(m.content[m.cursorLine]))
	}
}

func (m *editorModel) moveRight() {
	if m.selecting {
		m.collapseSelection(true)
		return
	}
	if m.cursorCol < len([]rune(m.content[m.cursorLine])) {
		m.cursorCol++
	} else if m.cursorLine < len(m.content)-1 {
		m.cursorLine++
		m.cursorCol = 0
	}
}

func (m *editorModel) collapseSelection(toEnd bool) {
	sl, sc, el, ec := m.selectLine, m.selectCol, m.cursorLine, m.cursorCol
	if sl > el || sl == el && sc > ec {
		sl, el, sc, ec = el, sl, ec, sc
	}
	if toEnd {
		m.cursorLine, m.cursorCol = el, ec
	} else {
		m.cursorLine, m.cursorCol = sl, sc
	}
	m.selecting = false
}

func (m *editorModel) enter() {
	m.beginEdit()
	if m.selecting {
		m.deleteSelection()
	}
	currentLine := []rune(m.content[m.cursorLine])
	left := string(currentLine[:m.cursorCol])
	right := string(currentLine[m.cursorCol:])
	m.content[m.cursorLine] = left
	m.content = slices.Insert(m.content, m.cursorLine+1, right)
	m.cursorLine++
	m.cursorCol = 0
	m.modified = true
	m.saveState()
}

func (m *editorModel) backspace() {
	if m.selecting {
		m.beginEdit()
		m.deleteSelection()
		m.saveState()
		return
	}
	if m.cursorCol > 0 {
		m.beginEdit()
		currentLine := []rune(m.content[m.cursorLine])
		m.content[m.cursorLine] = string(slices.Delete(currentLine, m.cursorCol-1, m.cursorCol))
		m.cursorCol--
		m.modified = true
		m.saveState()
	} else if m.cursorLine > 0 {
		m.beginEdit()
		m.cursorLine--
		m.cursorCol = len([]rune(m.content[m.cursorLine]))
		m.content[m.cursorLine] += m.content[m.cursorLine+1]
		m.content = slices.Delete(m.content, m.cursorLine+1, m.cursorLine+2)
		m.modified = true
		m.saveState()
	}
}

func (m *editorModel) selectAll() {
	m.selectLine = 0
	m.selectCol = 0
	m.cursorLine = len(m.content) - 1
	m.cursorCol = len([]rune(m.content[m.cursorLine]))
	m.selecting = true
}

func (m *editorModel) insertText(text []rune) {
	if len(text) == 0 {
		return
	}
	m.beginEdit()
	if m.selecting {
		m.deleteSelection()
	}
	lines := strings.Split(string(text), "\n")
	current := []rune(m.content[m.cursorLine])
	left, right := current[:m.cursorCol], current[m.cursorCol:]
	if len(lines) == 1 {
		m.content[m.cursorLine] = string(slices.Insert(current, m.cursorCol, text...))
		m.cursorCol += len(text)
	} else {
		m.content[m.cursorLine] = string(left) + lines[0]
		insert := append(lines[1:], string(right))
		m.content = slices.Insert(m.content, m.cursorLine+1, insert...)
		m.cursorLine += len(lines) - 1
		m.cursorCol = len([]rune(lines[len(lines)-1]))
	}
	m.modified = true
	m.saveState()
}

func (m *editorModel) deleteSelection() {
	startLine, startCol := m.selectLine, m.selectCol
	endLine, endCol := m.cursorLine, m.cursorCol
	if startLine > endLine || startLine == endLine && startCol > endCol {
		startLine, startCol, endLine, endCol = endLine, endCol, startLine, startCol
	}
	if startLine == endLine {
		line := []rune(m.content[startLine])
		m.content[startLine] = string(slices.Delete(line, startCol, endCol))
	} else {
		start := []rune(m.content[startLine])
		end := []rune(m.content[endLine])
		m.content[startLine] = string(start[:startCol]) + string(end[endCol:])
		m.content = slices.Delete(m.content, startLine+1, endLine+1)
	}
	m.cursorLine = startLine
	m.cursorCol = startCol
	m.selecting = false
	m.modified = true
}

func (m editorModel) selectedContent() string {
	var b strings.Builder
	for i, line := range m.content {
		for j, r := range []rune(line) {
			if m.isSelected(i, j) {
				b.WriteString("\x1b[7m")
			}
			b.WriteRune(r)
			if m.isSelected(i, j) {
				b.WriteString("\x1b[0m")
			}
		}
		if i < len(m.content)-1 {
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func (m editorModel) isSelected(line, col int) bool {
	if !m.selecting {
		return false
	}
	sl, sc, el, ec := m.selectLine, m.selectCol, m.cursorLine, m.cursorCol
	if sl > el || sl == el && sc > ec {
		sl, el, sc, ec = el, sl, ec, sc
	}
	if line < sl || line > el {
		return false
	}
	if sl == el {
		return line == sl && col >= sc && col < ec
	}
	if line == sl {
		return col >= sc
	}
	if line == el {
		return col < ec
	}
	return true
}

func (m editorModel) getSelection() string {
	sl, sc, el, ec := m.selectLine, m.selectCol, m.cursorLine, m.cursorCol
	if sl > el || sl == el && sc > ec {
		sl, sc, el, ec = el, ec, sl, sc
	}
	if sl == el {
		return string([]rune(m.content[sl])[sc:ec])
	}
	var b strings.Builder
	b.WriteString(string([]rune(m.content[sl])[sc:]))
	b.WriteByte('\n')
	for i := sl + 1; i < el; i++ {
		b.WriteString(m.content[i])
		b.WriteByte('\n')
	}
	b.WriteString(string([]rune(m.content[el])[:ec]))
	return b.String()
}

func (m *editorModel) selectUp() {
	if !m.selecting {
		m.selectLine, m.selectCol, m.selecting = m.cursorLine, m.cursorCol, true
	}
	if m.cursorLine > 0 {
		m.cursorLine--
		if m.cursorCol > len([]rune(m.content[m.cursorLine])) {
			m.cursorCol = len([]rune(m.content[m.cursorLine]))
		}
	}
	m.updateSelection()
}

func (m *editorModel) selectDown() {
	if !m.selecting {
		m.selectLine, m.selectCol, m.selecting = m.cursorLine, m.cursorCol, true
	}
	if m.cursorLine < len(m.content)-1 {
		m.cursorLine++
		if m.cursorCol > len([]rune(m.content[m.cursorLine])) {
			m.cursorCol = len([]rune(m.content[m.cursorLine]))
		}
	}
	m.updateSelection()
}

func (m *editorModel) selectLeft() {
	if !m.selecting {
		m.selectLine, m.selectCol, m.selecting = m.cursorLine, m.cursorCol, true
	}
	if m.cursorCol > 0 {
		m.cursorCol--
	} else if m.cursorLine > 0 {
		m.cursorLine--
		m.cursorCol = len([]rune(m.content[m.cursorLine]))
	}
	m.updateSelection()
}

func (m *editorModel) selectRight() {
	if !m.selecting {
		m.selectLine, m.selectCol, m.selecting = m.cursorLine, m.cursorCol, true
	}
	if m.cursorCol < len([]rune(m.content[m.cursorLine])) {
		m.cursorCol++
	} else if m.cursorLine < len(m.content)-1 {
		m.cursorLine++
		m.cursorCol = 0
	}
	m.updateSelection()
}

func (m *editorModel) updateSelection() {
	if m.cursorLine == m.selectLine && m.cursorCol == m.selectCol {
		m.selecting = false
	}
}

func (m *editorModel) copy() {
	if !m.selecting {
		return
	}
	clipboard.Write(context.Background(), clipboard.FmtText, []byte(m.getSelection()))
}

func (m *editorModel) cut() {
	if !m.selecting {
		return
	}
	m.beginEdit()
	m.copy()
	m.deleteSelection()
	m.saveState()
}

func (m *editorModel) paste() {
	data, err := clipboard.Read(context.Background(), clipboard.FmtText)
	if err != nil {
		return
	}
	m.insertText([]rune(string(data)))
}

func (m *editorModel) saveState() {
	m.history = m.history[:m.historyIndex+1]
	m.history = append(m.history, editorState{
		content:    slices.Clone(m.content),
		cursorLine: m.cursorLine,
		cursorCol:  m.cursorCol,
	})
	m.historyIndex++
}

func (m *editorModel) beginEdit() {
	if m.historyIndex < len(m.history)-1 {
		m.history = m.history[:m.historyIndex+1]
	}
}

func (m *editorModel) undo() {
	if m.historyIndex == 0 {
		return
	}
	m.historyIndex--
	state := m.history[m.historyIndex]
	m.content = slices.Clone(state.content)
	m.cursorLine = state.cursorLine
	m.cursorCol = state.cursorCol
	m.selecting = false
	m.modified = m.historyIndex != m.savedHistoryIndex
}

func (m *editorModel) redo() {
	if m.historyIndex >= len(m.history)-1 {
		return
	}
	m.historyIndex++
	state := m.history[m.historyIndex]
	m.content = slices.Clone(state.content)
	m.cursorLine = state.cursorLine
	m.cursorCol = state.cursorCol
	m.selecting = false
	m.modified = m.historyIndex != m.savedHistoryIndex
}

func (m *editorModel) save() tea.Cmd {
	if m.file == "" {
		var filename string
		m.promptSaveAs = true
		m.prompt = huh.NewForm(
			huh.NewGroup(
				huh.NewInput().
					Key("filename").
					Title("Save as").
					Value(&filename).
					Validate(func(s string) error {
						if strings.TrimSpace(s) == "" {
							return fmt.Errorf("filename cannot be empty")
						}
						return nil
					}),
			),
		)
		return m.prompt.Init()
	}
	if err := os.WriteFile(m.file, []byte(strings.Join(m.content, "\n")), filePermissions); err != nil {
		return nil
	}
	m.savedHistoryIndex = m.historyIndex
	m.modified = false
	return nil
}

func (m *editorModel) quit() tea.Cmd {
	if !m.modified {
		return tea.Quit
	}
	m.quitAfterSave = true
	if m.file == "" {
		m.prompt = huh.NewForm(
			huh.NewGroup(
				huh.NewConfirm().
					Key("save").
					Title("Save changes before quitting?").
					Affirmative("Save").
					Negative("Don't Save"),
			),
		)
	} else {
		m.prompt = huh.NewForm(
			huh.NewGroup(
				huh.NewConfirm().
					Key("save").
					Title("Save changes before quitting?").
					Affirmative("Save").
					Negative("Don't Save"),
			),
		)
	}
	return m.prompt.Init()
}

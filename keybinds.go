package main

import (
	"context"
	"fmt"
	"os"
	"slices"
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"golang.design/x/clipboard"
)

// Movement

// moves the cursor up one line, clamped to line length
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

// moves the cursor down one line, clamped to line length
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

// moves the cursor left one column, wrapping to the previous line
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

// moves the cursor right one column, wrapping to the next line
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

// Word and document movement

// moves the cursor to the beginning of the file
func (m *editorModel) moveTop() {
	if m.selecting {
		m.selecting = false
		return
	}
	m.cursorLine = 0
	m.cursorCol = 0
}

// moves the cursor to the end of the file
func (m *editorModel) moveBottom() {
	if m.selecting {
		m.selecting = false
		return
	}
	m.cursorLine = len(m.content) - 1
	m.cursorCol = len([]rune(m.content[m.cursorLine]))
}

// moves the cursor to the beginning of the previous word
func (m *editorModel) moveWordLeft() {
	if m.selecting {
		m.selecting = false
		return
	}
	line := []rune(m.content[m.cursorLine])
	if m.cursorCol == 0 {
		if m.cursorLine > 0 {
			m.cursorLine--
			m.cursorCol = len([]rune(m.content[m.cursorLine]))
		}
		return
	}
	m.cursorCol--
	for m.cursorCol > 0 && unicode.IsSpace(line[m.cursorCol]) {
		m.cursorCol--
	}
	for m.cursorCol > 0 && !unicode.IsSpace(line[m.cursorCol-1]) {
		m.cursorCol--
	}
}

// moves the cursor to the beginning of the next word
func (m *editorModel) moveWordRight() {
	if m.selecting {
		m.selecting = false
		return
	}
	line := []rune(m.content[m.cursorLine])
	for m.cursorCol < len(line) && !unicode.IsSpace(line[m.cursorCol]) {
		m.cursorCol++
	}
	for m.cursorCol < len(line) && unicode.IsSpace(line[m.cursorCol]) {
		m.cursorCol++
	}
	if m.cursorCol == len(line) && m.cursorLine < len(m.content)-1 {
		m.cursorLine++
		m.cursorCol = 0
	}
}

// Selection

// extends the selection in the given direction
func (m *editorModel) selectDirection(move func()) {
	if !m.selecting {
		m.selectLine = m.cursorLine
		m.selectCol = m.cursorCol
		m.selecting = true
	}
	m.selecting = false
	move()
	m.selecting = true
	m.collapseIfEmpty()
}

// selects the entire buffer
func (m *editorModel) selectAll() {
	m.selectLine = 0
	m.selectCol = 0
	m.cursorLine = len(m.content) - 1
	m.cursorCol = len([]rune(m.content[m.cursorLine]))
	m.selecting = true
}

// ends the current selection, moving the cursor to one edge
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

// cancels the selection if the cursor has returned to its start
func (m *editorModel) collapseIfEmpty() {
	if m.cursorLine == m.selectLine && m.cursorCol == m.selectCol {
		m.selecting = false
	}
}

// returns just the currently selected text
func (m editorModel) selectedText() string {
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

// reports whether a given line/column falls inside the selection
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

// Rendering

// returns the visual column of the cursor, accounting for tab width
func (m editorModel) visualColumn() int {
	column := 0
	line := []rune(m.content[m.cursorLine])

	for i := 0; i < m.cursorCol; i++ {
		if line[i] == '\t' {
			column += tabWidth - (column % tabWidth)
		} else {
			column++
		}
	}

	return column
}

// returns the full buffer as a string with selection
func (m editorModel) renderContent() string {
	var b strings.Builder
	for i, line := range m.content {
		column := 0
		for j, r := range []rune(line) {
			if m.isSelected(i, j) {
				b.WriteString("\x1b[7m")
			}
			if r == '\t' {
				spaces := tabWidth - (column % tabWidth)
				b.WriteString(strings.Repeat(" ", spaces))
				column += spaces
			} else {
				b.WriteRune(r)
				column++
			}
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

// Editing

// splits the current line at the cursor, inserting a newline
func (m *editorModel) enter() {
	m.clearRedoHistory()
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
	m.recordState()
}

// deletes the character or selection before the cursor
func (m *editorModel) backspace() {
	if m.selecting {
		m.clearRedoHistory()
		m.deleteSelection()
		m.recordState()
		return
	}
	if m.cursorCol > 0 {
		m.clearRedoHistory()
		currentLine := []rune(m.content[m.cursorLine])
		m.content[m.cursorLine] = string(
			slices.Delete(currentLine, m.cursorCol-1, m.cursorCol),
		)
		m.cursorCol--
		m.modified = true
		m.recordState()
	} else if m.cursorLine > 0 {
		m.clearRedoHistory()
		m.cursorLine--
		m.cursorCol = len([]rune(m.content[m.cursorLine]))
		m.content[m.cursorLine] += m.content[m.cursorLine+1]
		m.content = slices.Delete(m.content, m.cursorLine+1, m.cursorLine+2)
		m.modified = true
		m.recordState()
	}
}

// inserts text at the cursor, replacing any active selection
func (m *editorModel) insertText(text []rune) {
	if len(text) == 0 {
		return
	}
	m.clearRedoHistory()
	if m.selecting {
		m.deleteSelection()
	}
	lines := strings.Split(string(text), "\n")
	current := []rune(m.content[m.cursorLine])
	left, right := current[:m.cursorCol], current[m.cursorCol:]
	if len(lines) == 1 {
		m.content[m.cursorLine] = string(
			slices.Insert(current, m.cursorCol, text...),
		)
		m.cursorCol += len(text)
	} else {
		m.content[m.cursorLine] = string(left) + lines[0]
		insert := append(lines[1:], string(right))
		m.content = slices.Insert(m.content, m.cursorLine+1, insert...)
		m.cursorLine += len(lines) - 1
		m.cursorCol = len([]rune(lines[len(lines)-1]))
	}
	m.modified = true
	m.recordState()
}

// deletes the currently selected text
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

// inserts a tab character at the cursor
func (m *editorModel) tab() {
	m.insertText([]rune("\t"))
}

// Clipboard

// copies the selected text to the system clipboard
func (m *editorModel) copy() {
	if !m.selecting {
		return
	}
	clipboard.Write(
		context.Background(),
		clipboard.FmtText,
		[]byte(m.selectedText()),
	)
}

// copies then deletes the selected text
func (m *editorModel) cut() {
	if !m.selecting {
		return
	}
	m.clearRedoHistory()
	m.copy()
	m.deleteSelection()
	m.recordState()
}

// inserts clipboard contents at the cursor
func (m *editorModel) paste() {
	data, err := clipboard.Read(context.Background(), clipboard.FmtText)
	if err != nil {
		return
	}
	m.insertText([]rune(string(data)))
}

// History

// records the current buffer state as a new undo entry
func (m *editorModel) recordState() {
	m.history = m.history[:m.historyIndex+1]
	m.history = append(m.history, editorState{
		content:    slices.Clone(m.content),
		cursorLine: m.cursorLine,
		cursorCol:  m.cursorCol,
	})
	m.historyIndex++
}

// discards any redo history before a new edit begins
func (m *editorModel) clearRedoHistory() {
	if m.historyIndex < len(m.history)-1 {
		m.history = m.history[:m.historyIndex+1]
	}
}

// reverts to the previous state in the undo history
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

// reapplies the next state in the undo history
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

// Save / Quit

// writes the buffer to disk, prompting for a filename if unset
func (m *editorModel) save() error {
	if err := os.WriteFile(
		m.file,
		[]byte(strings.Join(m.content, "\n")),
		filePermissions,
	); err != nil {
		return err
	}
	m.savedHistoryIndex = m.historyIndex
	m.modified = false
	return nil
}

// prompts for a filename and saves the buffer to it
func (m *editorModel) saveAs() tea.Cmd {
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

// quits, prompting to save first if there are unsaved changes
func (m *editorModel) quit() tea.Cmd {
	if !m.modified {
		return tea.Quit
	}
	m.quitAfterSave = true
	m.prompt = huh.NewForm(
		huh.NewGroup(
			huh.NewConfirm().
				Key("save").
				Title("Save changes before quitting?").
				Affirmative("Save").
				Negative("Don't Save"),
		),
	)
	return m.prompt.Init()
}

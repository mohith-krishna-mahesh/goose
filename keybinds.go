package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
	"github.com/rivo/uniseg"
	"golang.design/x/clipboard"

	"github.com/mohith-krishna-mahesh/go-textkit/text"
)

// Movement

// clamps and grapheme-aligns cursorCol to the current line
func (m *editorModel) clampCursorCol() {
	m.cursorCol = text.PreviousGrapheme(m.buf.Line(m.cursorLine), m.cursorCol)
}

// returns the rune length of a line
func (m *editorModel) lineLen(line int) int {
	return len([]rune(m.buf.Line(line)))
}

// moves the cursor up one grapheme-aligned line, clamped to line length
func (m *editorModel) moveUp() {
	m.selecting = false
	if m.cursorLine > 0 {
		m.cursorLine--
		m.clampCursorCol()
	}
}

// moves the cursor down one grapheme-aligned line, clamped to line length
func (m *editorModel) moveDown() {
	m.selecting = false
	if m.cursorLine < m.buf.Len()-1 {
		m.cursorLine++
		m.clampCursorCol()
	}
}

// moves the cursor left by one grapheme, wrapping to the previous line
func (m *editorModel) moveLeft() {
	if m.selecting {
		m.collapseSelection(false)
		return
	}
	if m.cursorCol > 0 {
		m.cursorCol = text.PreviousGrapheme(
			m.buf.Line(m.cursorLine),
			m.cursorCol-1,
		)
	} else if m.cursorLine > 0 {
		m.cursorLine--
		m.cursorCol = m.lineLen(m.cursorLine)
	}
}

// moves the cursor right by one grapheme, wrapping to the next line
func (m *editorModel) moveRight() {
	if m.selecting {
		m.collapseSelection(true)
		return
	}
	if m.cursorCol < m.lineLen(m.cursorLine) {
		m.cursorCol = text.NextGrapheme(
			m.buf.Line(m.cursorLine),
			m.cursorCol,
		)
	} else if m.cursorLine < m.buf.Len()-1 {
		m.cursorLine++
		m.cursorCol = 0
	}
}

// Word and document movement

// moves the cursor to the start of the current line
func (m *editorModel) moveHome() {
	m.selecting = false
	m.cursorCol = 0
}

// moves the cursor to the end of the current line
func (m *editorModel) moveEnd() {
	m.selecting = false
	m.cursorCol = m.lineLen(m.cursorLine)
}

// moves the cursor up by one viewport page
func (m *editorModel) movePageUp() {
	m.selecting = false
	step := max(m.height-4, 1)
	m.cursorLine = max(m.cursorLine-step, 0)
	m.clampCursorCol()
}

// moves the cursor down by one viewport page
func (m *editorModel) movePageDown() {
	m.selecting = false
	step := max(m.height-4, 1)
	m.cursorLine = min(m.cursorLine+step, m.buf.Len()-1)
	m.clampCursorCol()
}

// moves the cursor to the beginning of the file
func (m *editorModel) moveTop() {
	m.selecting = false
	m.cursorLine = 0
	m.cursorCol = 0
}

// moves the cursor to the end of the file
func (m *editorModel) moveBottom() {
	m.selecting = false
	m.cursorLine = m.buf.Len() - 1
	m.cursorCol = m.lineLen(m.cursorLine)
}

// moves the cursor to the beginning of the previous word
func (m *editorModel) moveWordLeft() {
	m.selecting = false
	if m.cursorCol == 0 {
		if m.cursorLine > 0 {
			m.cursorLine--
			m.cursorCol = m.lineLen(m.cursorLine)
		}
		return
	}
	m.cursorCol = text.WordLeft(m.buf.Line(m.cursorLine), m.cursorCol)
}

// moves the cursor to the beginning of the next word
func (m *editorModel) moveWordRight() {
	m.selecting = false
	line := m.buf.Line(m.cursorLine)
	if m.cursorCol >= len([]rune(line)) {
		if m.cursorLine < m.buf.Len()-1 {
			m.cursorLine++
			m.cursorCol = 0
		}
		return
	}
	m.cursorCol = text.WordRight(line, m.cursorCol)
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
	m.cursorLine = m.buf.Len() - 1
	m.cursorCol = m.lineLen(m.cursorLine)
	m.selecting = true
	m.collapseIfEmpty()
}

// returns the selection as (startLine, startCol, endLine, endCol), normalized
func (m editorModel) selectRange() (int, int, int, int) {
	sl, sc, el, ec := m.selectLine, m.selectCol, m.cursorLine, m.cursorCol
	if sl > el || sl == el && sc > ec {
		sl, sc, el, ec = el, ec, sl, sc
	}
	return sl, sc, el, ec
}

// ends the current selection, moving the cursor to one edge
func (m *editorModel) collapseSelection(toEnd bool) {
	sl, sc, el, ec := m.selectRange()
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
	sl, sc, el, ec := m.selectRange()
	if sl == el {
		return string([]rune(m.buf.Line(sl))[sc:ec])
	}
	var b strings.Builder
	b.WriteString(string([]rune(m.buf.Line(sl))[sc:]))
	b.WriteByte('\n')
	for i := sl + 1; i < el; i++ {
		b.WriteString(m.buf.Line(i))
		b.WriteByte('\n')
	}
	b.WriteString(string([]rune(m.buf.Line(el))[:ec]))
	return b.String()
}

// reports whether a given line/column falls inside the selection
func (m editorModel) isSelected(line, col int) bool {
	if !m.selecting {
		return false
	}
	sl, sc, el, ec := m.selectRange()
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

// returns the visual column of the cursor, accounting for tabs and Unicode
func (m editorModel) visualColumn() int {
	return text.VisualColumn(m.buf.Line(m.cursorLine), m.cursorCol, tabWidth)
}

// returns the visible portion of the buffer with selection and highlighting
func (m editorModel) renderContent() string {
	var b strings.Builder
	contentHeight := max(m.height-4, 0)
	startLine := m.scrollLine
	endLine := min(startLine+contentHeight, m.buf.Len())
	for i := startLine; i < endLine; i++ {
		line := m.buf.Line(i)
		if line == "" {
			if m.isSelected(i, 0) && m.scrollCol == 0 && m.width > 0 {
				b.WriteString(ansiSelection())
				b.WriteByte(' ')
				b.WriteString(ansiReset)
			}
			if i < endLine-1 {
				b.WriteByte('\n')
			}
			continue
		}
		graphemes := uniseg.NewGraphemes(line)
		runeCol := 0
		column := 0
		activeStyle := ""
		for graphemes.Next() {
			cluster := graphemes.Str()
			runes := graphemes.Runes()
			width := graphemes.Width()
			if cluster == "\t" {
				width = tabWidth - (column % tabWidth)
			}
			startColumn := column
			endColumn := column + width
			if endColumn > m.scrollCol && startColumn < m.scrollCol+m.width {
				visStart := max(startColumn, m.scrollCol)
				visEnd := min(endColumn, m.scrollCol+m.width)
				visWidth := visEnd - visStart

				selected := false
				for j := range runes {
					if m.isSelected(i, runeCol+j) {
						selected = true
						break
					}
				}
				desiredStyle := ""
				if selected {
					desiredStyle = ansiSelection()
				} else {
					desiredStyle = ansiForKind(m.marks.At(i, runeCol))
				}

				if desiredStyle != activeStyle {
					if activeStyle != "" {
						b.WriteString(ansiReset)
					}
					if desiredStyle != "" {
						b.WriteString(desiredStyle)
					}
					activeStyle = desiredStyle
				}

				if cluster == "\t" || visWidth < width {
					b.WriteString(strings.Repeat(" ", visWidth))
				} else {
					b.WriteString(cluster)
				}
			}
			column += width
			runeCol += len(runes)
		}
		if activeStyle != "" {
			b.WriteString(ansiReset)
		}
		if i < endLine-1 {
			b.WriteByte('\n')
		}
	}
	return b.String()
}

// returns the editor window dimensions for WindowComponent
func (m editorModel) WindowDimensions() (int, int) {
	return m.width, m.height
}

// returns the header metadata for WindowComponent
func (m editorModel) HeaderInfo() (string, string, string) {
	return m.file, "Scratch", "GOOSE"
}

// returns the footer metadata for WindowComponent
func (m editorModel) FooterInfo() (string, string) {
	commands := "Ctrl+S Save   Ctrl+O Open   Ctrl+Z Undo   Ctrl+Q Quit"
	position := fmt.Sprintf(
		"Ln %d, Col %d",
		m.cursorLine+1,
		m.visualColumn()+1,
	)
	hidden := text.CountInvisibles(m.buf.Line(m.cursorLine))
	if hidden > 0 {
		word := "characters"
		if hidden == 1 {
			word = "character"
		}
		position += fmt.Sprintf("   ⚠ %d invisible %s", hidden, word)
	}
	return commands, position
}

// returns the scrollable text content for WindowComponent
func (m editorModel) Content() string {
	return m.renderContent()
}

// renders the editor header with the current file path and Goose label
func (m editorModel) renderHeader() string {
	file, fallback, label := m.HeaderInfo()
	return renderHeader(m.width, file, fallback, label)
}

// renders the editor footer with common commands and cursor position
func (m editorModel) renderFooter() string {
	commands, position := m.FooterInfo()
	return renderFooter(m.width, commands, position)
}

// renders the complete editor window
func (m editorModel) renderEditor() string {
	return renderFramedWindow(m)
}

// renders the file picker as a centered styled overlay
func (m editorModel) renderFilePicker() string {
	const contentWidth = filePickerWidth - 4
	header := lipgloss.NewStyle().
		Width(contentWidth).
		Foreground(hackerLipglossColor(colorAccent)).
		Background(hackerLipglossColor(colorSurface)).
		Bold(true).
		PaddingLeft(1).
		Render(m.picker.CurrentDirectory)
	footer := lipgloss.NewStyle().
		Width(contentWidth).
		Foreground(hackerLipglossColor(colorMuted)).
		Background(hackerLipglossColor(colorSurface)).
		Align(lipgloss.Center).
		Faint(true).
		Render("↑ ↓ Navigate   Enter Open   Backspace Up   Esc Close")
	list := lipgloss.NewStyle().
		Width(contentWidth).
		Height(filePickerListHeight).
		Foreground(hackerLipglossColor(colorForeground)).
		Background(hackerLipglossColor(colorBackground)).
		Render(m.picker.View())
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		header,
		"",
		list,
		"",
		footer,
	)
	box := lipgloss.NewStyle().
		Width(filePickerWidth).
		Height(filePickerHeight).
		Foreground(hackerLipglossColor(colorForeground)).
		Background(hackerLipglossColor(colorElevated)).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(hackerLipglossColor(colorBorderFocused)).
		Padding(1, 1).
		Render(content)
	return lipgloss.Place(
		m.width,
		m.height,
		lipgloss.Center,
		lipgloss.Center,
		box,
	)
}

// renders the active Huh prompt as a centered overlay
func (m editorModel) renderPrompt() string {
	const width = 50
	style := lipgloss.NewStyle().
		Width(width).
		Foreground(hackerLipglossColor(colorForeground)).
		Background(hackerLipglossColor(colorElevated)).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(hackerLipglossColor(colorBorderFocused)).
		Padding(1, 2)
	box := style.Render(m.prompt.View())
	return lipgloss.Place(
		m.width,
		m.height,
		lipgloss.Center,
		lipgloss.Center,
		box,
	)
}

// keeps the cursor within the visible terminal area
func (m *editorModel) updateScroll() {
	contentHeight := m.height - 4
	if m.width <= 0 || contentHeight <= 0 {
		return
	}
	if m.cursorLine < m.scrollLine {
		m.scrollLine = m.cursorLine
	}
	if m.cursorLine >= m.scrollLine+contentHeight {
		m.scrollLine = m.cursorLine - contentHeight + 1
	}
	cursorCol := m.visualColumn()
	if cursorCol < m.scrollCol {
		m.scrollCol = cursorCol
	}
	if cursorCol >= m.scrollCol+m.width {
		m.scrollCol = cursorCol - m.width + 1
	}
}

// Editing

// splits the current line at the cursor, inserting a newline
func (m *editorModel) enter() {
	m.history.ClearRedo()
	if m.selecting {
		m.deleteSelection()
	}
	m.cursorLine, m.cursorCol = m.buf.InsertText(m.cursorLine, m.cursorCol, "\n")
	m.recordState()
}

// deletes the previous grapheme or selection
func (m *editorModel) backspace() {
	if m.selecting {
		m.history.ClearRedo()
		m.deleteSelection()
		m.recordState()
		return
	}
	if m.cursorCol > 0 {
		m.history.ClearRedo()
		start := text.PreviousGrapheme(m.buf.Line(m.cursorLine), m.cursorCol-1)
		m.cursorLine, m.cursorCol = m.buf.DeleteRange(
			m.cursorLine,
			start,
			m.cursorLine,
			m.cursorCol,
		)
		m.recordState()
	} else if m.cursorLine > 0 {
		m.history.ClearRedo()
		prevLen := m.lineLen(m.cursorLine - 1)
		m.cursorLine, m.cursorCol = m.buf.DeleteRange(
			m.cursorLine-1,
			prevLen,
			m.cursorLine,
			0,
		)
		m.recordState()
	}
}

// deletes the next grapheme or selection
func (m *editorModel) deleteForward() {
	if m.selecting {
		m.history.ClearRedo()
		m.deleteSelection()
		m.recordState()
		return
	}
	if m.cursorCol < m.lineLen(m.cursorLine) {
		m.history.ClearRedo()
		end := text.NextGrapheme(m.buf.Line(m.cursorLine), m.cursorCol)
		m.cursorLine, m.cursorCol = m.buf.DeleteRange(
			m.cursorLine,
			m.cursorCol,
			m.cursorLine,
			end,
		)
		m.recordState()
	} else if m.cursorLine < m.buf.Len()-1 {
		m.history.ClearRedo()
		m.cursorLine, m.cursorCol = m.buf.DeleteRange(
			m.cursorLine,
			m.cursorCol,
			m.cursorLine+1,
			0,
		)
		m.recordState()
	}
}

// inserts text at the cursor, replacing any active selection
func (m *editorModel) insertText(runes []rune) {
	if len(runes) == 0 {
		return
	}
	m.history.ClearRedo()
	if m.selecting {
		m.deleteSelection()
	}
	m.cursorLine, m.cursorCol = m.buf.InsertText(
		m.cursorLine,
		m.cursorCol,
		string(runes),
	)
	m.recordState()
}

// deletes the currently selected text
func (m *editorModel) deleteSelection() {
	sl, sc, el, ec := m.selectRange()
	m.cursorLine, m.cursorCol = m.buf.DeleteRange(sl, sc, el, ec)
	m.selecting = false
}

// inserts a tab character at the cursor
func (m *editorModel) tab() {
	m.insertText([]rune("\t"))
}

// Clipboard

// copies the selected text to the system clipboard
func (m *editorModel) copy() {
	if !m.selecting || !clipboardReady {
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
	m.history.ClearRedo()
	m.copy()
	m.deleteSelection()
	m.recordState()
}

// inserts clipboard contents at the cursor
func (m *editorModel) paste() {
	if !clipboardReady {
		return
	}
	data, err := clipboard.Read(context.Background(), clipboard.FmtText)
	if err != nil {
		return
	}
	m.insertText([]rune(string(data)))
}

// History

// records the current buffer state as a new undo entry and rehighlights
func (m *editorModel) recordState() {
	m.history.Record(text.Snapshot{
		Lines: m.buf.Lines(),
		Line:  m.cursorLine,
		Col:   m.cursorCol,
	})
	m.rehighlight()
}

// re-runs the highlighter over the whole buffer
func (m *editorModel) rehighlight() {
	if m.hl == nil {
		return
	}
	m.marks = m.hl.Highlight(m.buf.String())
}

// reverts to the previous state in the undo history
func (m *editorModel) undo() {
	state, ok := m.history.Undo()
	if !ok {
		return
	}
	m.buf.SetLines(state.Lines)
	m.cursorLine = state.Line
	m.cursorCol = state.Col
	m.selecting = false
	m.rehighlight()
}

// reapplies the next state in the redo history
func (m *editorModel) redo() {
	state, ok := m.history.Redo()
	if !ok {
		return
	}
	m.buf.SetLines(state.Lines)
	m.cursorLine = state.Line
	m.cursorCol = state.Col
	m.selecting = false
	m.rehighlight()
}

// Save / Quit

// writes the buffer to the current file
func (m *editorModel) save() error {
	if err := os.WriteFile(
		m.file,
		[]byte(m.buf.String()),
		filePermissions,
	); err != nil {
		return err
	}
	m.history.MarkSaved()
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
	).WithTheme(hackerHuhTheme{})
	return m.prompt.Init()
}

// quits, prompting to save first if there are unsaved changes
func (m *editorModel) quit() tea.Cmd {
	if !m.history.Modified() {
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
	).WithTheme(hackerHuhTheme{})
	return m.prompt.Init()
}

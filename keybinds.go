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
	"charm.land/lipgloss/v2"
	"github.com/rivo/uniseg"
	"golang.design/x/clipboard"
)

// Movement

// clamps and grapheme-aligns cursorCol to the current line
func (m *editorModel) clampCursorCol() {
	line := m.content[m.cursorLine]
	lineLen := len([]rune(line))
	if m.cursorCol > lineLen {
		m.cursorCol = lineLen
	}
	m.cursorCol = previousGraphemeBoundary(line, m.cursorCol)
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
	if m.cursorLine < len(m.content)-1 {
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
		m.cursorCol = previousGraphemeBoundary(
			m.content[m.cursorLine],
			m.cursorCol-1,
		)
	} else if m.cursorLine > 0 {
		m.cursorLine--
		m.cursorCol = len([]rune(m.content[m.cursorLine]))
	}
}

// moves the cursor right by one grapheme, wrapping to the next line
func (m *editorModel) moveRight() {
	if m.selecting {
		m.collapseSelection(true)
		return
	}
	if m.cursorCol < len([]rune(m.content[m.cursorLine])) {
		m.cursorCol = nextGraphemeBoundary(
			m.content[m.cursorLine],
			m.cursorCol,
		)
	} else if m.cursorLine < len(m.content)-1 {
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
	m.cursorCol = len([]rune(m.content[m.cursorLine]))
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
	m.cursorLine = min(m.cursorLine+step, len(m.content)-1)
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
	m.cursorLine = len(m.content) - 1
	m.cursorCol = len([]rune(m.content[m.cursorLine]))
}

// moves the cursor to the beginning of the previous word
func (m *editorModel) moveWordLeft() {
	m.selecting = false
	line := m.content[m.cursorLine]
	if m.cursorCol == 0 {
		if m.cursorLine > 0 {
			m.cursorLine--
			m.cursorCol = len([]rune(m.content[m.cursorLine]))
		}
		return
	}
	type wordSegment struct {
		start int
		end   int
		word  bool
	}
	segments := make([]wordSegment, 0)
	rest := line
	state := -1
	position := 0
	for len(rest) > 0 {
		segment, next, newState := uniseg.FirstWordInString(rest, state)
		segmentRunes := []rune(segment)
		end := position + len(segmentRunes)
		isWord := false
		for _, r := range segmentRunes {
			if unicode.IsLetter(r) || unicode.IsNumber(r) || r == '_' {
				isWord = true
				break
			}
		}
		segments = append(segments, wordSegment{start: position, end: end, word: isWord})
		position = end
		rest = next
		state = newState
	}
	for _, segment := range slices.Backward(segments) {
		if m.cursorCol > segment.start && m.cursorCol <= segment.end && segment.word {
			m.cursorCol = segment.start
			return
		}
		if segment.end <= m.cursorCol && segment.word {
			m.cursorCol = segment.start
			return
		}
	}
	m.cursorCol = 0
}

// moves the cursor to the beginning of the next word
func (m *editorModel) moveWordRight() {
	m.selecting = false
	line := m.content[m.cursorLine]
	runes := []rune(line)
	if m.cursorCol >= len(runes) {
		if m.cursorLine < len(m.content)-1 {
			m.cursorLine++
			m.cursorCol = 0
		}
		return
	}
	type wordSegment struct {
		start int
		end   int
		word  bool
	}
	segments := make([]wordSegment, 0)
	rest := line
	state := -1
	position := 0
	for len(rest) > 0 {
		segment, next, newState := uniseg.FirstWordInString(rest, state)
		segmentRunes := []rune(segment)
		end := position + len(segmentRunes)
		isWord := false
		for _, r := range segmentRunes {
			if unicode.IsLetter(r) || unicode.IsNumber(r) || r == '_' {
				isWord = true
				break
			}
		}
		segments = append(segments, wordSegment{start: position, end: end, word: isWord})
		position = end
		rest = next
		state = newState
	}
	for _, segment := range segments {
		if segment.word && segment.start > m.cursorCol {
			m.cursorCol = segment.start
			return
		}
		if segment.word && m.cursorCol >= segment.start && m.cursorCol < segment.end {
			m.cursorCol = segment.end
			for _, next := range segments {
				if next.start >= m.cursorCol && next.word {
					m.cursorCol = next.start
					return
				}
			}
			m.cursorCol = segment.end
			return
		}
	}
	m.cursorCol = len(runes)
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
	m.collapseIfEmpty()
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

// returns the rune indexes of all grapheme boundaries in a line
func graphemeBoundaries(line string) []int {
	boundaries := []int{0}
	runes := 0
	graphemes := uniseg.NewGraphemes(line)
	for graphemes.Next() {
		runes += len(graphemes.Runes())
		boundaries = append(boundaries, runes)
	}
	return boundaries
}

// returns the previous grapheme boundary at or before the given rune index
func previousGraphemeBoundary(line string, cursorCol int) int {
	boundaries := graphemeBoundaries(line)
	for _, boundary := range slices.Backward(boundaries) {
		if boundary <= cursorCol {
			return boundary
		}
	}
	return 0
}

// returns the next grapheme boundary after the given rune index
func nextGraphemeBoundary(line string, cursorCol int) int {
	boundaries := graphemeBoundaries(line)
	for _, boundary := range boundaries {
		if boundary > cursorCol {
			return boundary
		}
	}
	return len([]rune(line))
}

// reports whether a grapheme contains only whitespace
func isWhitespaceGrapheme(cluster string) bool {
	for _, r := range cluster {
		if !unicode.IsSpace(r) {
			return false
		}
	}
	return true
}

// returns the visual column of the cursor, accounting for tabs and Unicode
func (m editorModel) visualColumn() int {
	line := m.content[m.cursorLine]
	prefix := string([]rune(line)[:m.cursorCol])
	column := 0
	graphemes := uniseg.NewGraphemes(prefix)
	for graphemes.Next() {
		cluster := graphemes.Str()

		if cluster == "\t" {
			column += tabWidth - (column % tabWidth)
		} else {
			column += graphemes.Width()
		}
	}
	return column
}

// returns the visible portion of the buffer with selection
func (m editorModel) renderContent() string {
	var b strings.Builder
	contentHeight := max(m.height-4, 0)
	startLine := m.scrollLine
	endLine := min(startLine+contentHeight, len(m.content))
	for i := startLine; i < endLine; i++ {
		if m.content[i] == "" {
			if m.isSelected(i, 0) && m.scrollCol == 0 && m.width > 0 {
				b.WriteString("\x1b[7m \x1b[0m")
			}
			if i < endLine-1 {
				b.WriteByte('\n')
			}
			continue
		}
		graphemes := uniseg.NewGraphemes(m.content[i])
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
					desiredStyle = "\x1b[7m"
				} else if m.highlighter != nil {
					desiredStyle = m.highlighter.getStyleAt(i, runeCol)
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
		Bold(true).
		PaddingLeft(1).
		Render(m.picker.CurrentDirectory)
	footer := lipgloss.NewStyle().
		Width(contentWidth).
		Align(lipgloss.Center).
		Faint(true).
		Render("↑ ↓ Navigate   Enter Open   Backspace Up   Esc Close")
	list := lipgloss.NewStyle().
		Width(contentWidth).
		Height(filePickerListHeight).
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
		Border(lipgloss.RoundedBorder()).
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
		Border(lipgloss.RoundedBorder()).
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

// deletes the previous grapheme or selection
func (m *editorModel) backspace() {
	if m.selecting {
		m.clearRedoHistory()
		m.deleteSelection()
		m.recordState()
		return
	}
	if m.cursorCol > 0 {
		m.clearRedoHistory()
		line := m.content[m.cursorLine]
		currentLine := []rune(line)
		start := previousGraphemeBoundary(line, m.cursorCol-1)
		m.content[m.cursorLine] = string(
			slices.Delete(currentLine, start, m.cursorCol),
		)
		m.cursorCol = start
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

// deletes the next grapheme or selection
func (m *editorModel) deleteForward() {
	if m.selecting {
		m.clearRedoHistory()
		m.deleteSelection()
		m.recordState()
		return
	}
	line := m.content[m.cursorLine]
	currentLine := []rune(line)
	if m.cursorCol < len(currentLine) {
		m.clearRedoHistory()
		end := nextGraphemeBoundary(line, m.cursorCol)
		m.content[m.cursorLine] = string(
			slices.Delete(currentLine, m.cursorCol, end),
		)
		m.modified = true
		m.recordState()
	} else if m.cursorLine < len(m.content)-1 {
		m.clearRedoHistory()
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
	normalized := normalizeLineEndings(string(text))
	textRunes := []rune(normalized)
	lines := strings.Split(normalized, "\n")
	current := []rune(m.content[m.cursorLine])
	left, right := current[:m.cursorCol], current[m.cursorCol:]
	if len(lines) == 1 {
		m.content[m.cursorLine] = string(
			slices.Insert(current, m.cursorCol, textRunes...),
		)
		m.cursorCol += len(textRunes)
	} else {
		m.content[m.cursorLine] = string(left) + lines[0]
		lastIdx := len(lines) - 1
		m.cursorCol = len([]rune(lines[lastIdx]))
		lines[lastIdx] += string(right)
		m.content = slices.Insert(m.content, m.cursorLine+1, lines[1:]...)
		m.cursorLine += lastIdx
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
		m.content[startLine] = string(
			slices.Delete(line, startCol, endCol),
		)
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
	m.clearRedoHistory()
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

// records the current buffer state as a new undo entry
func (m *editorModel) recordState() {
	m.history = m.history[:m.historyIndex+1]
	m.history = append(m.history, editorState{
		content:    slices.Clone(m.content),
		cursorLine: m.cursorLine,
		cursorCol:  m.cursorCol,
	})
	m.historyIndex++
	if m.highlighter != nil {
		m.highlighter.highlight(strings.Join(m.content, "\n"))
	}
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
	if m.highlighter != nil {
		m.highlighter.highlight(strings.Join(m.content, "\n"))
	}
}

// reapplies the next state in the redo history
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
	if m.highlighter != nil {
		m.highlighter.highlight(strings.Join(m.content, "\n"))
	}
}

// Save / Quit

// writes the buffer to the current file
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

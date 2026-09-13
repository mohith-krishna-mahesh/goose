package main

import "slices"

func (m *editorModel) moveUp() {
	if m.cursorLine > 0 {
		m.cursorLine--
		if m.cursorCol > len([]rune(m.content[m.cursorLine])) {
			m.cursorCol = len([]rune(m.content[m.cursorLine]))
		}
	}
}

func (m *editorModel) moveDown() {
	if m.cursorLine < len(m.content)-1 {
		m.cursorLine++
		if m.cursorCol > len([]rune(m.content[m.cursorLine])) {
			m.cursorCol = len([]rune(m.content[m.cursorLine]))
		}
	}
}

func (m *editorModel) moveLeft() {
	if m.cursorCol > 0 {
		m.cursorCol--
	} else if m.cursorLine > 0 {
		m.cursorLine--
		m.cursorCol = len([]rune(m.content[m.cursorLine]))
	}
}

func (m *editorModel) moveRight() {
	if m.cursorCol < len([]rune(m.content[m.cursorLine])) {
		m.cursorCol++
	} else {
		m.cursorCol = 0
		if m.cursorLine < len(m.content)-1 {
			m.cursorLine++
		}
	}
}

func (m *editorModel) enter() {
	currentLine := []rune(m.content[m.cursorLine])
	left := string(currentLine[:m.cursorCol])
	right := string(currentLine[m.cursorCol:])
	m.content[m.cursorLine] = left
	m.content = slices.Insert(m.content, m.cursorLine+1, right)
	m.cursorLine++
	m.cursorCol = 0
	m.modified = true
}

func (m *editorModel) backspace() {
	if m.selecting {
		m.deleteSelection()
		return
	}
	if m.cursorCol > 0 {
		currentLine := []rune(m.content[m.cursorLine])
		m.content[m.cursorLine] = string(slices.Delete(currentLine, m.cursorCol-1, m.cursorCol))
		m.cursorCol--
		m.modified = true
	} else if m.cursorLine > 0 {
		m.cursorLine--
		m.cursorCol = len([]rune(m.content[m.cursorLine]))
		m.content[m.cursorLine] += m.content[m.cursorLine+1]
		m.content = slices.Delete(m.content, m.cursorLine+1, m.cursorLine+2)
		m.modified = true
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
	currentLine := []rune(m.content[m.cursorLine])
	newLine := slices.Insert(currentLine, m.cursorCol, text...)
	m.content[m.cursorLine] = string(newLine)
	m.cursorCol += len(text)
	m.modified = true
}

func (m *editorModel) deleteSelection() {
	startLine, startCol := m.selectLine, m.selectCol
	endLine, endCol := m.cursorLine, m.cursorCol
	if startLine > endLine || (startLine == endLine && startCol > endCol) {
		startLine, endLine = endLine, startLine
		startCol, endCol = endCol, startCol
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

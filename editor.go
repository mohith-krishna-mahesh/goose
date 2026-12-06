package main

import (
	"os"
	"strings"

	"charm.land/bubbles/v2/filepicker"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"

	"github.com/mohith-krishna-mahesh/go-textkit/highlight"
	"github.com/mohith-krishna-mahesh/go-textkit/text"
	"github.com/mohith-krishna-mahesh/go-textkit/token"
)

// represents the complete state of the text editor
type editorModel struct {
	buf           *text.Buffer
	file          string
	cursorLine    int
	cursorCol     int
	history       *text.History
	selectLine    int
	selectCol     int
	selecting     bool
	prompt        *huh.Form
	quitAfterSave bool
	promptSaveAs  bool
	picker        filepicker.Model
	pickerActive  bool
	width         int
	height        int
	scrollLine    int
	scrollCol     int
	openAfterSave bool
	hl            highlight.Highlighter
	marks         token.Set
}

// returns the initial command for the editor
func (m editorModel) Init() tea.Cmd {
	return nil
}

// handles one incoming event and returns the updated model
func (m editorModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.prompt != nil {
		form, cmd := m.prompt.Update(msg)
		m.prompt = form.(*huh.Form)
		if m.prompt.State == huh.StateAborted {
			m.prompt = nil
			m.promptSaveAs = false
			m.quitAfterSave = false
			m.openAfterSave = false
			return m, nil
		}
		if m.prompt.State == huh.StateCompleted {
			if m.promptSaveAs {
				filename := strings.TrimSpace(m.prompt.GetString("filename"))
				m.prompt = nil
				m.promptSaveAs = false
				prevFile := m.file
				prevHL := m.hl
				m.file = filename
				if err := m.save(); err != nil {
					reportError("Could not save file:", err)
					m.file = prevFile
					m.hl = prevHL
					m.openAfterSave = false
					m.quitAfterSave = false
					return m, nil
				}
				if prevHL != nil {
					prevHL.Close()
				}
				m.hl = newHighlighter(m.file)
				m.marks = m.hl.Highlight(m.buf.String())
				if m.openAfterSave {
					m.openAfterSave = false
					m.pickerActive = true
					return m, m.picker.Init()
				}
				if m.quitAfterSave {
					m.quitAfterSave = false
					return m, tea.Quit
				}
			} else {
				save := m.prompt.GetBool("save")
				m.prompt = nil
				if save {
					if m.file == "" {
						return m, m.saveAs()
					}
					if err := m.save(); err != nil {
						reportError("Could not save file:", err)
						m.openAfterSave = false
						m.quitAfterSave = false
						return m, nil
					}
					if m.openAfterSave {
						m.openAfterSave = false
						m.pickerActive = true
						return m, m.picker.Init()
					}
					if m.quitAfterSave {
						m.quitAfterSave = false
						return m, tea.Quit
					}
				} else {
					if m.openAfterSave {
						m.openAfterSave = false
						m.pickerActive = true
						return m, m.picker.Init()
					}
					if m.quitAfterSave {
						m.quitAfterSave = false
						return m, tea.Quit
					}
				}
			}
		}
		return m, cmd
	}
	if m.pickerActive {
		if key, ok := msg.(tea.KeyPressMsg); ok && key.String() == "esc" {
			m.pickerActive = false
			return m, nil
		}
		var cmd tea.Cmd
		m.picker, cmd = m.picker.Update(msg)
		if didSelect, file := m.picker.DidSelectFile(msg); didSelect {
			data, err := os.ReadFile(file)
			if err != nil {
				reportError(couldNotOpenFileMessage, err)
				return m, nil
			}
			normalized := text.Normalize(string(data))
			m.buf = text.NewBuffer(normalized)
			m.file = file
			m.cursorLine = 0
			m.cursorCol = 0
			m.scrollLine = 0
			m.scrollCol = 0
			m.selecting = false
			m.history = text.NewHistory(text.Snapshot{
				Lines: m.buf.Lines(),
				Line:  0,
				Col:   0,
			})
			m.pickerActive = false
			if m.hl != nil {
				m.hl.Close()
			}
			m.hl = newHighlighter(m.file)
			m.marks = m.hl.Highlight(normalized)
			updateRecents(file)
			return m, nil
		}
		return m, cmd
	}
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.picker.SetHeight(filePickerListHeight)
		m.updateScroll()
	case tea.KeyPressMsg:
		switch msg.String() {
		case "up":
			m.moveUp()
		case "down":
			m.moveDown()
		case "left":
			m.moveLeft()
		case "right":
			m.moveRight()
		case "home":
			m.moveHome()
		case "end":
			m.moveEnd()
		case "pgup":
			m.movePageUp()
		case "pgdown":
			m.movePageDown()
		case "shift+up":
			m.selectDirection(m.moveUp)
		case "shift+down":
			m.selectDirection(m.moveDown)
		case "shift+left":
			m.selectDirection(m.moveLeft)
		case "shift+right":
			m.selectDirection(m.moveRight)
		case "shift+home":
			m.selectDirection(m.moveHome)
		case "shift+end":
			m.selectDirection(m.moveEnd)
		case "shift+pgup":
			m.selectDirection(m.movePageUp)
		case "shift+pgdown":
			m.selectDirection(m.movePageDown)
		case "ctrl+up":
			m.moveTop()
		case "ctrl+down":
			m.moveBottom()
		case "ctrl+left":
			m.moveWordLeft()
		case "ctrl+right":
			m.moveWordRight()
		case "ctrl+a":
			m.selectAll()
		case "enter":
			m.enter()
		case "backspace":
			m.backspace()
		case "delete":
			m.deleteForward()
		case "tab":
			m.tab()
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
		case "ctrl+s":
			if m.file == "" {
				return m, m.saveAs()
			}
			if err := m.save(); err != nil {
				reportError("Could not save file:", err)
			}
		case "ctrl+o":
			if !m.history.Modified() {
				m.pickerActive = true
				return m, m.picker.Init()
			}
			m.openAfterSave = true
			m.prompt = huh.NewForm(
				huh.NewGroup(
					huh.NewConfirm().
						Key("save").
						Title("Save changes before opening?").
						Affirmative("Save").
						Negative("Don't Save"),
				),
			).WithTheme(hackerHuhTheme{})
			return m, m.prompt.Init()
		case "ctrl+q":
			return m, m.quit()
		default:
			m.insertText([]rune(msg.Key().Text))
		}
	}
	m.updateScroll()
	return m, nil
}

// renders the current editor state as a terminal view
func (m editorModel) View() tea.View {
	if m.prompt != nil {
		v := tea.NewView(m.renderPrompt())
		v.AltScreen = true
		applyHackerViewColors(&v)
		return v
	}
	if m.pickerActive {
		v := tea.NewView(m.renderFilePicker())
		v.AltScreen = true
		applyHackerViewColors(&v)
		return v
	}
	v := tea.NewView(m.renderEditor())
	v.AltScreen = true
	applyHackerViewColors(&v)
	cursor := tea.NewCursor(
		m.visualColumn()-m.scrollCol,
		m.cursorLine-m.scrollLine+2,
	)
	cursor.Shape = tea.CursorBar
	cursor.Color = hackerLipglossColor(colorBrightForeground)
	v.Cursor = cursor
	return v
}

// builds the initial editor model and runs the bubbletea program
func startEditor(file string, content string) {
	content = text.Normalize(content)
	picker := filepicker.New()
	picker.CurrentDirectory = workingDirectory()
	picker.DirAllowed = true
	picker.FileAllowed = true
	picker.ShowSize = false
	picker.ShowPermissions = false
	picker.Styles = filepicker.Styles{
		DisabledCursor:   lipgloss.NewStyle().Foreground(hackerLipglossColor(colorMuted)).Faint(true),
		DisabledFile:     lipgloss.NewStyle().Foreground(hackerLipglossColor(colorMuted)).Faint(true),
		DisabledSelected: lipgloss.NewStyle().Foreground(hackerLipglossColor(colorMuted)).Faint(true),
		Cursor:           lipgloss.NewStyle().Foreground(hackerLipglossColor(colorAccent)).Bold(true),
		Directory:        lipgloss.NewStyle().Foreground(hackerLipglossColor(colorBlue)).Bold(true),
		File:             lipgloss.NewStyle().Foreground(hackerLipglossColor(colorForeground)),
		Permission:       lipgloss.NewStyle().Foreground(hackerLipglossColor(colorMuted)).Faint(true),
		Selected:         lipgloss.NewStyle().Foreground(hackerLipglossColor(colorAccent)).Bold(true),
		Symlink:          lipgloss.NewStyle().Foreground(hackerLipglossColor(colorCyan)).Faint(true),
		FileSize:         lipgloss.NewStyle().Foreground(hackerLipglossColor(colorMuted)),
		EmptyDirectory:   lipgloss.NewStyle().Foreground(hackerLipglossColor(colorMuted)).Italic(true),
	}
	buf := text.NewBuffer(content)
	hl := newHighlighter(file)
	editor := tea.NewProgram(editorModel{
		buf:     buf,
		file:    file,
		history: text.NewHistory(text.Snapshot{Lines: buf.Lines(), Line: 0, Col: 0}),
		picker:  picker,
		hl:      hl,
		marks:   hl.Highlight(content),
	})
	finalModel, err := editor.Run()
	if fm, ok := finalModel.(editorModel); ok && fm.hl != nil {
		fm.hl.Close()
	}
	if err != nil {
		reportError(couldNotStartEditorMessage, err)
	}
}

package main

import (
	"fmt"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/glamour/v2"
)

// represents the complete state of the read-only viewer
type viewerModel struct {
	content  string
	file     string
	viewport viewport.Model
	width    int
	height   int
	ready    bool
}

// creates a new viewer model initialized with the given file and markdown content
func newViewerModel(file string, content string) viewerModel {
	vp := viewport.New(
		viewport.WithWidth(80),
		viewport.WithHeight(20),
	)
	vp.MouseWheelEnabled = true
	vp.MouseWheelDelta = 3

	m := viewerModel{
		content:  content,
		file:     file,
		viewport: vp,
		width:    80,
		height:   24,
	}
	return m
}

// renders the raw markdown content using glamour with word wrap
func (m *viewerModel) renderMarkdown() {
	wrapWidth := 80
	if m.width > 4 {
		wrapWidth = m.width - 4
	}
	renderer, err := glamour.NewTermRenderer(
		glamour.WithEnvironmentConfig(),
		glamour.WithStyles(hackerMarkdownStyles()),
		glamour.WithWordWrap(wrapWidth),
	)
	if err != nil {
		m.viewport.SetContent(m.content)
		return
	}
	rendered, err := renderer.Render(m.content)
	if err != nil {
		m.viewport.SetContent(m.content)
		return
	}
	m.viewport.SetContent(rendered)
}

// returns the initial command for the viewer
func (m viewerModel) Init() tea.Cmd {
	return nil
}

// handles one incoming event for the read-only viewer
func (m viewerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		headerHeight := 2
		footerHeight := 2
		viewportHeight := max(msg.Height-headerHeight-footerHeight, 0)
		viewportWidth := max(msg.Width, 0)

		m.viewport.SetWidth(viewportWidth)
		m.viewport.SetHeight(viewportHeight)
		m.renderMarkdown()
		m.ready = true
		return m, nil

	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+q", "q", "esc", "ctrl+c":
			return m, tea.Quit
		case "home", "ctrl+up", "g":
			m.viewport.GotoTop()
			return m, nil
		case "end", "ctrl+down", "G":
			m.viewport.GotoBottom()
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.viewport, cmd = m.viewport.Update(msg)
	return m, cmd
}

// returns the viewer window dimensions for WindowComponent
func (m viewerModel) WindowDimensions() (int, int) {
	return m.width, m.height
}

// returns the header metadata for WindowComponent
func (m viewerModel) HeaderInfo() (string, string, string) {
	return m.file, "Read-Only", "GOOSE"
}

// returns the footer metadata for WindowComponent
func (m viewerModel) FooterInfo() (string, string) {
	commands := "Arrows Scroll   PgUp/PgDn Page   Ctrl+Q Quit"
	position := fmt.Sprintf("%d%%", int(m.viewport.ScrollPercent()*100))
	return commands, position
}

// returns the scrollable rendered content for WindowComponent
func (m viewerModel) Content() string {
	return m.viewport.View()
}

// renders the viewer header with the current file path and Goose label
func (m viewerModel) renderHeader() string {
	file, fallback, label := m.HeaderInfo()
	return renderHeader(m.width, file, fallback, label)
}

// renders the viewer footer with common commands and scroll percentage
func (m viewerModel) renderFooter() string {
	commands, position := m.FooterInfo()
	return renderFooter(m.width, commands, position)
}

// renders the complete viewer window
func (m viewerModel) renderViewer() string {
	return renderFramedWindow(m)
}

// renders the viewer's current content
func (m viewerModel) View() tea.View {
	if !m.ready {
		v := tea.NewView("")
		v.AltScreen = true
		applyHackerViewColors(&v)
		return v
	}
	v := tea.NewView(m.renderViewer())
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	applyHackerViewColors(&v)
	return v
}

// builds the initial viewer model and runs the bubbletea program
func startViewer(file string, content string) {
	m := newViewerModel(file, content)
	viewer := tea.NewProgram(m)
	_, err := viewer.Run()
	if err != nil {
		reportError(couldNotViewEditorMessage, err)
	}
}

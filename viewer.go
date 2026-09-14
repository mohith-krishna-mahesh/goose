package main

import (
	tea "charm.land/bubbletea/v2"
)

// represents the complete state of the read-only viewer
type viewerModel struct {
	content []string
	file string
}

// returns the initial command for the viewer
func (m viewerModel) Init() tea.Cmd {
	return nil
}

// handles one incoming event for the read-only viewer
func (m viewerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return m, nil
}

// renders the viewer's current content
func (m viewerModel) View() tea.View {
	return tea.NewView("")
}

// builds the initial viewer model and runs the bubbletea program
func startViewer(file string, content string) {
	// start the viewer buffer in bubble tea
}

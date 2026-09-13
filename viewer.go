package main

import (
	tea "charm.land/bubbletea/v2"
)

type viewerModel struct {
	content []string
	file string
}

func (m viewerModel) Init() tea.Cmd {
	return nil
}

func (m viewerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return m, nil
}

func (m viewerModel) View() tea.View {
	return tea.NewView("")
}

func startViewer(file string, content string) {
	//start the viewer buffer in bubble tea
}

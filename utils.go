package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/mohith-krishna-mahesh/go-textkit/text"
)

// returns the process working directory, falling back to "." on error
func workingDirectory() string {
	dir, err := os.Getwd()
	if err != nil {
		return "."
	}
	return dir
}

// reports whether the given path exists and is a regular file
func fileExists(file string) bool {
	info, err := os.Stat(file)
	return err == nil && !info.IsDir()
}

// returns the path to the recents file in the user's cache dir
func recentsFilePath() string {
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(cacheDir, "recents.goose")
}

// reports whether the recents file exists on disk
func recentsExists() bool {
	_, err := os.Stat(recentsFilePath())
	return err == nil
}

// adds a file to the front of the recents list, deduped and capped
func updateRecents(file string) {
	absPath, err := filepath.Abs(file)
	if err != nil {
		return
	}
	recentsPath := recentsFilePath()
	data, err := os.ReadFile(recentsPath)
	if err != nil && !os.IsNotExist(err) {
		return
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	newline := []string{absPath}
	for _, line := range lines {
		if line != "" && line != absPath {
			newline = append(newline, line)
		}
	}
	if len(newline) > maxRecents {
		newline = newline[:maxRecents]
	}
	err = os.MkdirAll(filepath.Dir(recentsPath), dirPermissions)
	if err != nil {
		return
	}
	err = os.WriteFile(
		recentsPath,
		[]byte(strings.Join(newline, "\n")+"\n"),
		filePermissions,
	)
	if err != nil {
		return
	}
}

// prints a labeled error message to the terminal
func reportError(message string, err error) {
	fmt.Println(message, err)
}

// WindowComponent defines the data required to render a standard Goose framed window
type WindowComponent interface {
	WindowDimensions() (width int, height int)
	HeaderInfo() (file string, fallbackTitle string, label string)
	FooterInfo() (commands string, position string)
	Content() string
}

// renders a header bar with file path on the left and a brand label on the right
func renderHeader(width int, file string, fallbackTitle string, label string) string {
	const padding = 1
	innerWidth := max(width, 0)
	path := fallbackTitle
	if file != "" {
		if absolute, err := filepath.Abs(file); err == nil {
			path = absolute
		} else {
			path = file
		}
	}
	labelWidth := max(lipgloss.Width(label), 8)
	leftWidth := max(innerWidth-labelWidth, 0)
	path = text.TruncateWidth(path, max(leftWidth-padding, 0))
	left := lipgloss.NewStyle().
		Width(leftWidth).
		Foreground(hackerLipglossColor(colorForeground)).
		Background(hackerLipglossColor(colorSurface)).
		PaddingLeft(padding).
		MaxHeight(1).
		Render(path)
	right := lipgloss.NewStyle().
		Width(min(labelWidth, innerWidth)).
		Foreground(hackerLipglossColor(colorGreen)).
		Background(hackerLipglossColor(colorSurface)).
		Align(lipgloss.Right).
		Bold(true).
		MaxHeight(1).
		Render(text.TruncateWidth(label, innerWidth))
	return lipgloss.JoinHorizontal(
		lipgloss.Top,
		left,
		right,
	)
}

// renders a footer bar with commands on the left and position status on the right
func renderFooter(width int, commands string, position string) string {
	const padding = 1
	innerWidth := max(width, 0)
	posWidth := min(lipgloss.Width(position), innerWidth)
	leftWidth := max(innerWidth-posWidth, 0)
	commands = text.TruncateWidth(commands, max(leftWidth-padding, 0))
	left := lipgloss.NewStyle().
		Width(leftWidth).
		Foreground(hackerLipglossColor(colorMuted)).
		Background(hackerLipglossColor(colorSurface)).
		PaddingLeft(padding).
		MaxHeight(1).
		Render(commands)
	right := lipgloss.NewStyle().
		Width(posWidth).
		Foreground(hackerLipglossColor(colorAccent)).
		Background(hackerLipglossColor(colorSurface)).
		Align(lipgloss.Right).
		MaxHeight(1).
		Render(text.TruncateWidth(position, posWidth))
	return lipgloss.JoinHorizontal(
		lipgloss.Top,
		left,
		right,
	)
}

// renders a complete framed window with bordered header, content, and bordered footer
func renderWindow(width int, height int, header string, content string, footer string) string {
	headerBox := lipgloss.NewStyle().
		Width(max(width, 0)).
		Foreground(hackerLipglossColor(colorForeground)).
		Background(hackerLipglossColor(colorSurface)).
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(hackerLipglossColor(colorBorder)).
		BorderBottom(true).
		Render(header)
	contentBox := lipgloss.NewStyle().
		Width(max(width, 0)).
		Height(max(height-4, 0)).
		Foreground(hackerLipglossColor(colorForeground)).
		Background(hackerLipglossColor(colorBackground)).
		Render(content)
	footerBox := lipgloss.NewStyle().
		Width(max(width, 0)).
		Foreground(hackerLipglossColor(colorForeground)).
		Background(hackerLipglossColor(colorSurface)).
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(hackerLipglossColor(colorBorder)).
		BorderTop(true).
		Render(footer)
	return lipgloss.JoinVertical(
		lipgloss.Left,
		headerBox,
		contentBox,
		footerBox,
	)
}

// renders a complete framed window for any component implementing WindowComponent
func renderFramedWindow[T WindowComponent](component T) string {
	w, h := component.WindowDimensions()
	file, fallback, label := component.HeaderInfo()
	cmds, pos := component.FooterInfo()
	header := renderHeader(w, file, fallback, label)
	footer := renderFooter(w, cmds, pos)
	return renderWindow(w, h, header, component.Content(), footer)
}

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func fileExists(file string) bool {
	info, err := os.Stat(file)
	return err == nil && !info.IsDir()
}

func recentsFilePath() string {
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		return ""
	}

	return filepath.Join(cacheDir, "recents.goose")
}

func recentsExists() bool {
	_, err := os.Stat(recentsFilePath())
	return err == nil
}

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

func reportError(message string, err error) {
    fmt.Println(message, err)
}

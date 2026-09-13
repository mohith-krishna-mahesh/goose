package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
)

func openScratchBuffer() {
	file, err := os.CreateTemp(".", "goose-scratch-*")
	if err != nil {
		reportError(couldNotCreateBufferMessage, err)
		return
	}
	file.Close()
	startEditor(file.Name(), "")
}

func openFile(file string) {
	var data []byte
	var err error
	exists := fileExists(file)
	if exists {
		data, err = os.ReadFile(file)
		if err != nil {
			reportError(couldNotOpenFileMessage, err)
			return
		}
	} else {
		var f *os.File
		f, err = os.Create(file)
		if err != nil {
			reportError(couldNotCreateFileMessage, err)
			return
		}
		data = []byte{}
		f.Close()
	}
	updateRecents(file)
	startEditor(file, string(data))
}

func handleQuack(file string) {
	exists := fileExists(file)
	if exists {
		data, err := os.ReadFile(file)
		if err != nil {
			reportError(couldNotOpenFileMessage, err)
			return
		}
		updateRecents(file)
		startViewer(file, string(data))
	} else {
		fmt.Println(fileNotFoundMessage)
	}
}

func handleGander(n int) {
	if !recentsExists() {
		return
	}
	file, err := os.Open(recentsFilePath())
	if err != nil {
		reportError(couldNotOpenRecentsMessage, err)
		return
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for range n {
		if !scanner.Scan() {
			break
		}
		fmt.Println(filepath.Base(scanner.Text()))
	}
	if err := scanner.Err(); err != nil {
		reportError(couldNotOpenRecentsMessage, err)
	}
}

func handleHelp() {
	fmt.Println(helpMessage)
}

func handleUnknownCommand() {
	fmt.Println(unknownCommandMessage)
}

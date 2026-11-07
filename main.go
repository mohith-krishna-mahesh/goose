package main

import (
	"fmt"
	"os"
	"strconv"

	"golang.design/x/clipboard"
)

func main() {
	if err := clipboard.Init(); err != nil {
		fmt.Println("Clipboard unavailable:", err)
		return
	}
	args := os.Args
	switch len(args) {
	case 1:
		openScratchBuffer()
	case 2:
		switch args[1] {
		case "gander":
			handleGander(5)
		case "help":
			handleHelp()
		default:
			openFile(args[1])
		}
	case 3:
		if args[1] == "quack" {
			handleQuack(args[2])
		} else {
			handleUnknownCommand()
		}
	case 4:
		if args[1] == "gander" && args[2] == "-n" {
			n, err := strconv.Atoi(args[3])
			if err != nil {
				fmt.Println("Invalid Number")
				return
			}
			if n > 0 {
				handleGander(n)
			} else {
				handleUnknownCommand()
			}
		} else {
			handleUnknownCommand()
		}
	default:
		handleUnknownCommand()
	}
}

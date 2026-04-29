package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func runHardModeAssignment() {
	args := os.Args
	fmt.Println("Args:", args)

	if len(args) < 2 {
		fmt.Println("You must provide a file path as a command line argument")
		os.Exit(1)
	}

	var fileName string

	for _, arg := range args {
		if strings.HasSuffix(arg, ".txt") {
			fileName = arg
			break
		}
	}

	if fileName == "" {
		fmt.Println("No .txt file found in the command line arguments")
		os.Exit(1)
	}

	file, err := os.Open(fileName)
	if err != nil {
		fmt.Println("Error opening file:", err)
		os.Exit(1)
	}

	io.Copy(os.Stdout, file)
}

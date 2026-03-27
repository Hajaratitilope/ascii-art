package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: go run . \"text\"")
		os.Exit(1)
	}

	text := os.Args[1]
	if text == "\\n" {
		fmt.Println()
		return
	}
	output := GenerateAscii(text)

	fmt.Print(output)
}

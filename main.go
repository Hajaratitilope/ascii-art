package main

import (
	"fmt"
	"os"
)

func main() {

	if len(os.Args) != 3 {
		fmt.Println("Usage: go run . \"text\" banner")
		return
	}

	text := os.Args[1]
	banner := os.Args[2]

	output, err := GenerateAscii(text, banner)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Print(output)
}

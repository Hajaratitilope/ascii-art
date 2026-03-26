package main

import (
	"fmt"
	"os"
)

func main() {

	if len(os.Args) != 2 {
		fmt.Println("Usage: go run . \"text\"")
		return
	}

	text := os.Args[1]
	//banner := os.Args[2]

	output := GenerateAscii(text)
	// if err != nil {
	// 	fmt.Println("Error")
	// 	return
	// }

	fmt.Print(output)
}

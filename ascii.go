package main

import (
	"os"
	"strings"
	"fmt"
)

func GenerateAscii(text string) string {

	if text == "" {
		return ""
	}

	//fileName := banner + ".txt"

	data, err := os.ReadFile("thinkertoy.txt")
	if err != nil {
		fmt.Println("err")
	
	}

	lines := strings.Split(string(data), "\n")

	// split input by "\n"
	parts := strings.Split(text, "\\n")

	var result strings.Builder

	for _, part := range parts {

		if part == "" {
			result.WriteString("\n")
			continue
		}
		// print ASCII block for this part
		for i := 0; i < 8; i++ {

			for _, char := range part {

				index := (int(char) - 32) * 9 +1
				result.WriteString(lines[index+i])
			}

			result.WriteString("\n")
		}

		// add blank line between blocks (except last one)
		// if p != len(parts)-1 {
		// 	result.WriteString("\n")
		// }
	}

	return result.String()
}

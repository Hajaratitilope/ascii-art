package main

import (
	"os"
	"strings"
)

func GenerateAscii(text string, banner string) (string, error) {

	if text == "" {
		return "", nil
	}

	fileName := banner + ".txt"

	data, err := os.ReadFile(fileName)
	if err != nil {
		return "", err
	}

	lines := strings.Split(string(data), "\n")

	// split input by "\n"
	parts := strings.Split(text, "\\n")

	var result strings.Builder

	for p, part := range parts {

		// print ASCII block for this part
		for i := 0; i < 8; i++ {

			for _, char := range part {

				index := (int(char) - 32) * 9
				result.WriteString(lines[index+i])
			}

			result.WriteString("\n")
		}

		// add blank line between blocks (except last one)
		if p != len(parts)-1 {
			result.WriteString("\n")
		}
	}

	return result.String(), nil
}

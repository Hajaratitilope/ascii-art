package main

import (
	"os"
	"strings"
)

const (
	asciiHeight = 8
	charOffset  = 32
	blockSize   = 9
	bannerFile  = "standard.txt"
)

func GenerateAscii(text string) string {
	if text == "" {
		return ""
	}

	data, err := os.ReadFile(bannerFile)
	if err != nil {
		return "" // fail silently
	}

	lines := strings.Split(string(data), "\n")
	parts := strings.Split(text, "\\n")

	var result strings.Builder

	for _, part := range parts {
		if part == "" {
			result.WriteString("\n")
			continue
		}

		for row := 0; row < asciiHeight; row++ {
			for _, char := range part {
				index := (int(char)-charOffset)*blockSize + 1

				// guard against invalid characters
				if index+row >= len(lines) || index < 0 {
					continue
				}

				result.WriteString(lines[index+row])
			}
			result.WriteString("\n")
		}
	}

	return result.String()
}

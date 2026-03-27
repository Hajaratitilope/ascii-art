package main

import (
	"strings"
	"testing"
)

// Test that a single letter produces some ASCII output
func TestSingleLetter(t *testing.T) {

	output := GenerateAscii("A")

	if output == "" {
		t.Error("Expected ASCII output for letter A")
	}
}

// Test that empty input returns empty output
func TestEmptyInput(t *testing.T) {

	output := GenerateAscii("")

	if output != "" {
		t.Error("Expected empty output for empty input")
	}
}

// Test that a word works
func TestWordInput(t *testing.T) {

	output := GenerateAscii("HELLO")

	if output == "" {
		t.Error("Expected ASCII output for word HELLO")
	}
}

// Test that a sentence with spaces works
func TestSentenceInput(t *testing.T) {

	output := GenerateAscii("HELLO WORLD")

	if output == "" {
		t.Error("Expected ASCII output for sentence")
	}
}

// ASCII letters should always be 8 lines tall
func TestAsciiHeight(t *testing.T) {

	output := GenerateAscii("HI")

	lines := strings.Split(strings.TrimSuffix(output, "\n"), "\n")

	if len(lines) != 8 {
		t.Errorf("Expected 8 lines, got %d", len(lines))
	}
}

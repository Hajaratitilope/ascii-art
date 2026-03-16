package main

import (
	"strings"
	"testing"
)

// Test that a single letter produces some ASCII output
func TestSingleLetter(t *testing.T) {

	output, err := GenerateAscii("A", "standard")
	if err != nil {
		t.Fatal("Unexpected error:", err)
	}

	if output == "" {
		t.Error("Expected ASCII output for letter A")
	}
}

// Test that using an invalid banner returns an error
func TestInvalidBanner(t *testing.T) {

	_, err := GenerateAscii("A", "banana")

	if err == nil {
		t.Error("Expected an error for invalid banner name")
	}
}

// Test that empty input returns empty output
func TestEmptyInput(t *testing.T) {

	output, err := GenerateAscii("", "standard")
	if err != nil {
		t.Fatal(err)
	}

	if output != "" {
		t.Error("Expected empty output for empty input")
	}
}

// Test that a word works
func TestWordInput(t *testing.T) {

	output, err := GenerateAscii("HELLO", "standard")
	if err != nil {
		t.Fatal(err)
	}

	if output == "" {
		t.Error("Expected ASCII output for word HELLO")
	}
}

// Test that a sentence with spaces works
func TestSentenceInput(t *testing.T) {

	output, err := GenerateAscii("HELLO WORLD", "standard")
	if err != nil {
		t.Fatal(err)
	}

	if output == "" {
		t.Error("Expected ASCII output for sentence")
	}
}

// ASCII letters should always be 8 lines tall
func TestAsciiHeight(t *testing.T) {

	output, err := GenerateAscii("HI", "standard")
	if err != nil {
		t.Fatal(err)
	}

	lines := strings.Split(strings.TrimSuffix(output, "\n"), "\n")

	if len(lines) != 8 {
		t.Errorf("Expected 8 lines, got %d", len(lines))
	}
}

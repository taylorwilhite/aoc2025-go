package utils

import (
	"log"
	"os"
	"strings"
)

// Splits an input `filePath` into an array of lines
func GetInputLines(filePath string) []string {
	data, err := os.ReadFile(filePath)
	if err != nil {
		log.Fatalf("Error reading file: %s", err)
	}

	// Split the file into lines
	lines := strings.Split(string(data), "\n")

	return lines
}

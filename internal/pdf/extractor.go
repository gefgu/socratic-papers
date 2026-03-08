package pdf

import (
	"fmt"
	"os"
	"strings"

	pdfapi "github.com/pdfcpu/pdfcpu/pkg/api"
)

// ExtractText extracts text content from a PDF file
func ExtractText(pdfPath string) (string, error) {
	// Create a temporary output file for extracted text
	tmpfile, err := os.CreateTemp("", "pdf-extract-*.txt")
	if err != nil {
		return "", fmt.Errorf("failed to create temp file: %w", err)
	}
	defer os.Remove(tmpfile.Name())
	tmpfile.Close()

	// Extract text using pdfcpu to temp file
	err = pdfapi.ExtractContentFile(pdfPath, tmpfile.Name(), nil, nil)
	if err != nil {
		return "", fmt.Errorf("failed to extract PDF text: %w", err)
	}

	// Read extracted text
	data, err := os.ReadFile(tmpfile.Name())
	if err != nil {
		return "", fmt.Errorf("failed to read extracted text: %w", err)
	}

	text := string(data)
	if strings.TrimSpace(text) == "" {
		return "", fmt.Errorf("no text content found in PDF (might be image-based)")
	}

	return text, nil
}

// TruncateText truncates text to approximately maxChars characters
// while trying to preserve complete sentences
func TruncateText(text string, maxChars int) string {
	if len(text) <= maxChars {
		return text
	}

	truncated := text[:maxChars]

	// Try to find the last sentence boundary
	lastPeriod := strings.LastIndex(truncated, ". ")
	if lastPeriod > maxChars/2 { // Only use if we're not losing too much
		return truncated[:lastPeriod+1]
	}

	// Otherwise, find last space
	lastSpace := strings.LastIndex(truncated, " ")
	if lastSpace > 0 {
		return truncated[:lastSpace] + "..."
	}

	return truncated + "..."
}

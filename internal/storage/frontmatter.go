package storage

import (
	"bytes"
	"fmt"
	"os"
	"strings"

	"socratic-papers/internal/models"

	"gopkg.in/yaml.v3"
)

const frontmatterDelimiter = "---"

// ParseNote reads a markdown file with YAML frontmatter and returns a Note
func ParseNote(filePath string) (*models.Note, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read note file: %w", err)
	}

	note := &models.Note{
		FilePath: filePath,
	}

	content := string(data)
	
	// Check if file starts with frontmatter delimiter
	if !strings.HasPrefix(content, frontmatterDelimiter+"\n") {
		// No frontmatter, treat entire file as content
		note.Content = content
		return note, nil
	}

	// Find end of frontmatter
	parts := strings.SplitN(content[4:], "\n"+frontmatterDelimiter+"\n", 2)
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid frontmatter format")
	}

	frontmatter := parts[0]
	note.Content = parts[1]

	// Parse YAML frontmatter
	if err := yaml.Unmarshal([]byte(frontmatter), note); err != nil {
		return nil, fmt.Errorf("failed to parse frontmatter: %w", err)
	}

	return note, nil
}

// SaveNote writes a Note to a markdown file with YAML frontmatter
func SaveNote(note *models.Note) error {
	var buf bytes.Buffer

	// Write frontmatter
	buf.WriteString(frontmatterDelimiter + "\n")
	
	encoder := yaml.NewEncoder(&buf)
	encoder.SetIndent(2)
	if err := encoder.Encode(note); err != nil {
		return fmt.Errorf("failed to encode frontmatter: %w", err)
	}
	encoder.Close()
	
	buf.WriteString(frontmatterDelimiter + "\n")

	// Write content
	buf.WriteString(note.Content)

	// Write to file
	if err := os.WriteFile(note.FilePath, buf.Bytes(), 0644); err != nil {
		return fmt.Errorf("failed to write note file: %w", err)
	}

	return nil
}

// UpdateFrontmatter updates only the frontmatter of an existing note file
func UpdateFrontmatter(note *models.Note) error {
	// Read current content
	existingNote, err := ParseNote(note.FilePath)
	if err != nil {
		return err
	}

	// Preserve content, update metadata
	note.Content = existingNote.Content

	// Save with updated frontmatter
	return SaveNote(note)
}
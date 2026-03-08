package storage

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"socratic-papers/internal/models"
)

var noteFilePattern = regexp.MustCompile(`^(.+)_v(\d+)\.md$`)

// LoadPapersIndex reads papers/index.md and returns a list of papers
func LoadPapersIndex(indexPath string) ([]*models.Paper, error) {
	file, err := os.Open(indexPath)
	if err != nil {
		if os.IsNotExist(err) {
			absPath, _ := filepath.Abs(indexPath)
			fmt.Fprintf(os.Stderr, "Error: Papers index not found at: %s\n", absPath)
			fmt.Fprintf(os.Stderr, "  Current directory: %s\n", filepath.Dir(absPath))
			fmt.Fprintf(os.Stderr, "  Expected location: %s\n", indexPath)
			fmt.Fprintf(os.Stderr, "\nTo fix:\n")
			fmt.Fprintf(os.Stderr, "  1. Run 'socratic-papers init' to create the file structure\n")
			fmt.Fprintf(os.Stderr, "  2. Or create papers/index.md manually in the current directory\n")
			return []*models.Paper{}, nil
		}
		return nil, fmt.Errorf("failed to open index file: %w", err)
	}
	defer file.Close()

	var papers []*models.Paper
	scanner := bufio.NewScanner(file)

	lineNum := 0
	headerSeen := false
	separatorSeen := false

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)

		// Skip empty lines
		if trimmed == "" {
			continue
		}

		// Skip comments
		if strings.HasPrefix(trimmed, "#") {
			continue
		}

		// Detect header line
		if !headerSeen && strings.Contains(trimmed, "DOI") && strings.Contains(trimmed, "Filename") {
			headerSeen = true
			fmt.Fprintf(os.Stderr, "Debug: Found header at line %d\n", lineNum)
			continue
		}

		// Detect separator line (|-----|)
		if headerSeen && !separatorSeen && strings.Contains(trimmed, "---") {
			separatorSeen = true
			fmt.Fprintf(os.Stderr, "Debug: Found separator at line %d\n", lineNum)
			continue
		}

		// Skip lines before we've seen both header and separator
		if !headerSeen || !separatorSeen {
			continue
		}

		// Parse data row
		if !strings.HasPrefix(trimmed, "|") {
			fmt.Fprintf(os.Stderr, "Warning: Line %d doesn't start with '|', skipping: %s\n", lineNum, trimmed)
			continue
		}

		// Split by | and filter out empty parts
		parts := strings.Split(line, "|")
		if len(parts) < 4 {
			fmt.Fprintf(os.Stderr, "Warning: Line %d has only %d columns (expected at least 3), skipping: %s\n", lineNum, len(parts)-2, trimmed)
			continue
		}

		// Extract fields (skip first empty part from leading |)
		doi := strings.TrimSpace(parts[1])
		filename := strings.TrimSpace(parts[2])
		title := ""
		if len(parts) > 3 {
			title = strings.TrimSpace(parts[3])
		}

		// Validate required fields
		if doi == "" {
			fmt.Fprintf(os.Stderr, "Warning: Line %d has empty DOI, skipping\n", lineNum)
			continue
		}
		if filename == "" {
			fmt.Fprintf(os.Stderr, "Warning: Line %d has empty filename for DOI %s, skipping\n", lineNum, doi)
			continue
		}

		fmt.Fprintf(os.Stderr, "Debug: Found paper at line %d: DOI=%s, File=%s\n", lineNum, doi, filename)

		papers = append(papers, &models.Paper{
			DOI:      doi,
			Filename: filename,
			Title:    title,
			Notes:    []*models.Note{},
		})
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading index file: %w", err)
	}

	if len(papers) == 0 {
		fmt.Fprintf(os.Stderr, "Warning: No papers found in %s. Make sure the file has:\n", indexPath)
		fmt.Fprintf(os.Stderr, "  1. A header row with DOI, Filename, and Title columns\n")
		fmt.Fprintf(os.Stderr, "  2. A separator row with dashes (|-----|-----|-----| )\n")
		fmt.Fprintf(os.Stderr, "  3. Data rows starting with '|'\n")
		fmt.Fprintf(os.Stderr, "\nExample format:\n")
		fmt.Fprintf(os.Stderr, "| DOI | Filename | Title |\n")
		fmt.Fprintf(os.Stderr, "|-----|----------|-------|\n")
		fmt.Fprintf(os.Stderr, "| 10.1234/example | paper.pdf | My Paper |\n")
	} else {
		fmt.Fprintf(os.Stderr, "Successfully loaded %d paper(s) from %s\n", len(papers), indexPath)
	}

	return papers, nil
}

// LoadNotesForPaper loads all note versions for a given paper DOI
func LoadNotesForPaper(notesDir, doi string) ([]*models.Note, error) {
	// Sanitize DOI for filesystem (replace / with _)
	safeDOI := strings.ReplaceAll(doi, "/", "_")

	entries, err := os.ReadDir(notesDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []*models.Note{}, nil
		}
		return nil, fmt.Errorf("failed to read notes directory: %w", err)
	}

	var notes []*models.Note
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		matches := noteFilePattern.FindStringSubmatch(entry.Name())
		if matches == nil {
			continue
		}

		noteDOI := matches[1]
		if noteDOI != safeDOI {
			continue
		}

		version, _ := strconv.Atoi(matches[2])
		notePath := filepath.Join(notesDir, entry.Name())

		note, err := ParseNote(notePath)
		if err != nil {
			// Log warning but continue
			fmt.Fprintf(os.Stderr, "Warning: failed to parse note %s: %v\n", entry.Name(), err)
			continue
		}

		// Ensure version is set from filename if not in frontmatter
		if note.Version == 0 {
			note.Version = version
		}

		notes = append(notes, note)
	}

	return notes, nil
}

// GetNotePath returns the file path for a note
func GetNotePath(notesDir, doi string, version int) string {
	safeDOI := strings.ReplaceAll(doi, "/", "_")
	filename := fmt.Sprintf("%s_v%d.md", safeDOI, version)
	return filepath.Join(notesDir, filename)
}

// SavePapersIndex writes papers index to markdown table format
func SavePapersIndex(indexPath string, papers []*models.Paper) error {
	var buf strings.Builder

	buf.WriteString("| DOI | Filename | Title |\n")
	buf.WriteString("|-----|----------|-------|\n")

	for _, paper := range papers {
		buf.WriteString(fmt.Sprintf("| %s | %s | %s |\n",
			paper.DOI, paper.Filename, paper.Title))
	}

	if err := os.WriteFile(indexPath, []byte(buf.String()), 0644); err != nil {
		return fmt.Errorf("failed to write index file: %w", err)
	}

	return nil
}

package commands

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// AddPaper adds a new paper to papers/index.md
func AddPaper(args []string) error {
	// Parse flags
	fs := flag.NewFlagSet("add", flag.ExitOnError)
	doi := fs.String("doi", "", "DOI of the paper (required)")
	filename := fs.String("filename", "", "PDF filename in papers/ directory (required)")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: socratic-papers add --doi <doi> --filename <filename>\n\n")
		fmt.Fprintf(os.Stderr, "Add a new paper to papers/index.md\n\n")
		fmt.Fprintf(os.Stderr, "Flags:\n")
		fs.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExample:\n")
		fmt.Fprintf(os.Stderr, "  socratic-papers add --doi 10.1234/example.2024 --filename my_paper.pdf\n")
	}

	if err := fs.Parse(args); err != nil {
		return err
	}

	// Validate required flags
	if *doi == "" {
		return fmt.Errorf("--doi flag is required")
	}
	if *filename == "" {
		return fmt.Errorf("--filename flag is required")
	}

	// Find workspace root
	workspaceRoot, err := GetWorkspaceRoot()
	if err != nil {
		return err
	}

	// Validate that PDF file exists
	papersDir := filepath.Join(workspaceRoot, "papers")
	pdfPath := filepath.Join(papersDir, *filename)
	if _, err := os.Stat(pdfPath); os.IsNotExist(err) {
		return fmt.Errorf("PDF file not found: %s\nMake sure the file exists in %s", *filename, papersDir)
	}

	// Generate title from filename (convert to title case)
	title := generateTitle(*filename)

	// Add to index.md
	indexPath := filepath.Join(papersDir, "index.md")
	if err := appendToIndex(indexPath, *doi, title, *filename); err != nil {
		return err
	}

	fmt.Printf("✓ Successfully added paper to index.md:\n")
	fmt.Printf("  DOI:      %s\n", *doi)
	fmt.Printf("  Title:    %s\n", title)
	fmt.Printf("  Filename: %s\n", *filename)

	return nil
}

// generateTitle converts filename to title case
// Example: "my_paper_on_topic.pdf" -> "My Paper On Topic"
func generateTitle(filename string) string {
	// Remove extension
	name := strings.TrimSuffix(filename, filepath.Ext(filename))

	// Replace underscores and hyphens with spaces
	name = strings.ReplaceAll(name, "_", " ")
	name = strings.ReplaceAll(name, "-", " ")

	// Convert to title case
	words := strings.Fields(name)
	for i, word := range words {
		if len(word) > 0 {
			// Capitalize first letter, lowercase the rest
			words[i] = strings.ToUpper(string(word[0])) + strings.ToLower(word[1:])
		}
	}

	return strings.Join(words, " ")
}

// appendToIndex adds a new paper entry to index.md
func appendToIndex(indexPath, doi, title, filename string) error {
	// Check if index.md exists
	if _, err := os.Stat(indexPath); os.IsNotExist(err) {
		// Create new index.md with header
		return createIndexWithPaper(indexPath, doi, title, filename)
	}

	// Check if paper already exists
	exists, err := paperExistsInIndex(indexPath, doi)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("paper with DOI %s already exists in index.md", doi)
	}

	// Append to existing file
	f, err := os.OpenFile(indexPath, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("failed to open index.md: %w", err)
	}
	defer f.Close()

	// Write new row (order: DOI | Filename | Title)
	row := fmt.Sprintf("| %s | %s | %s |\n", doi, filename, title)
	if _, err := f.WriteString(row); err != nil {
		return fmt.Errorf("failed to write to index.md: %w", err)
	}

	return nil
}

// createIndexWithPaper creates a new index.md with header and first paper
func createIndexWithPaper(indexPath, doi, title, filename string) error {
	f, err := os.Create(indexPath)
	if err != nil {
		return fmt.Errorf("failed to create index.md: %w", err)
	}
	defer f.Close()

	// Write header (order: DOI | Filename | Title)
	content := fmt.Sprintf(`# Papers Index

| DOI | Filename | Title |
|-----|----------|-------|
| %s | %s | %s |
`, doi, filename, title)

	if _, err := f.WriteString(content); err != nil {
		return fmt.Errorf("failed to write to index.md: %w", err)
	}

	return nil
}

// paperExistsInIndex checks if a paper with the given DOI already exists
func paperExistsInIndex(indexPath, doi string) (bool, error) {
	f, err := os.Open(indexPath)
	if err != nil {
		return false, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Check if it's a table row with the DOI
		if strings.HasPrefix(line, "|") {
			parts := strings.Split(line, "|")
			if len(parts) >= 2 {
				rowDOI := strings.TrimSpace(parts[1])
				if rowDOI == doi {
					return true, nil
				}
			}
		}
	}

	return false, scanner.Err()
}

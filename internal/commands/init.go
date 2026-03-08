package commands

import (
	"fmt"
	"os"
	"path/filepath"

	"socratic-papers/internal/config"
	"socratic-papers/internal/models"
	"socratic-papers/internal/storage"
)

// InitProject scaffolds a new Socratic Papers project
func InitProject(dir string) error {
	// Create papers directory
	papersDir := filepath.Join(dir, "papers")
	if err := os.MkdirAll(papersDir, 0755); err != nil {
		return fmt.Errorf("failed to create papers directory: %w", err)
	}

	// Create index.md with template
	indexPath := filepath.Join(papersDir, "index.md ")
	if _, err := os.Stat(indexPath); os.IsNotExist(err) {
		template := `| DOI | Filename | Title |
|-----|----------|-------|
| 10.1234/example | example.pdf | Example Paper Title |

Add your papers above following the format.
`
		if err := os.WriteFile(indexPath, []byte(template), 0644); err != nil {
			return fmt.Errorf("failed to create index.md: %w", err)
		}
	}

	// Create notes directory
	notesDir := filepath.Join(dir, "notes")
	if err := os.MkdirAll(notesDir, 0755); err != nil {
		return fmt.Errorf("failed to create notes directory: %w", err)
	}

	// Create .git keep in notes
	gitkeepPath := filepath.Join(notesDir, ".gitkeep")
	if _, err := os.Stat(gitkeepPath); os.IsNotExist(err) {
		if err := os.WriteFile(gitkeepPath, []byte(""), 0644); err != nil {
			return fmt.Errorf("failed to create .gitkeep: %w", err)
		}
	}

	// Create config file
	configPath := filepath.Join(dir, ".socratic-papers.yaml")
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		cfg := config.DefaultConfig()
		cfg.GeminiAPIKey = "" // User needs to set this

		if err := config.SaveConfig(configPath, cfg); err != nil {
			return fmt.Errorf("failed to create config file: %w", err)
		}
	}

	fmt.Println("✓ Created papers/ directory")
	fmt.Println("✓ Created papers/index.md")
	fmt.Println("✓ Created notes/ directory")
	fmt.Println("✓ Created .socratic-papers.yaml")
	fmt.Println()
	fmt.Println("Next steps:")
	fmt.Println("1. Add your PDF files to the papers/ directory")
	fmt.Println("2. Update papers/index.md with DOI and filename mappings")
	fmt.Println("3. Set your Gemini API key:")
	fmt.Println("   - Edit .socratic-papers.yaml, OR")
	fmt.Println("   - Set GEMINI_API_KEY environment variable")
	fmt.Println("4. Run 'socratic-papers' to start the CLI")

	return nil
}

// LoadWorkspace loads all papers and notes from the current directory
func LoadWorkspace(dir string) ([]*models.Paper, error) {
	indexPath := filepath.Join(dir, "papers", "index.md")
	notesDir := filepath.Join(dir, "notes")

	papers, err := storage.LoadPapersIndex(indexPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load papers index: %w", err)
	}

	// Load notes for each paper
	for _, paper := range papers {
		notes, err := storage.LoadNotesForPaper(notesDir, paper.DOI)
		if err != nil {
			return nil, fmt.Errorf("failed to load notes for %s: %w", paper.DOI, err)
		}
		paper.Notes = notes
	}

	return papers, nil
}

// GetWorkspaceRoot finds the workspace root by looking for .socratic-papers.yaml
// If not found, it falls back to the current directory and checks if papers/ exists
func GetWorkspaceRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	startDir := dir

	// Check current directory and parents for config
	for {
		configPath := filepath.Join(dir, ".socratic-papers.yaml")
		if _, err := os.Stat(configPath); err == nil {
			return dir, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			break // Reached filesystem root
		}
		dir = parent
	}

	// No config found, check if current directory has papers/ folder
	papersDir := filepath.Join(startDir, "papers")
	if _, err := os.Stat(papersDir); err == nil {
		fmt.Fprintf(os.Stderr, "Info: No .socratic-papers.yaml found, using current directory: %s\n", startDir)
		fmt.Fprintf(os.Stderr, "Tip: Run 'socratic-papers init' to create configuration file\n")
		return startDir, nil
	}

	// No config and no papers/ folder
	return "", fmt.Errorf("not in a Socratic Papers workspace\n  Options:\n    1. Run 'socratic-papers init' to create a new workspace\n    2. Navigate to an existing workspace directory\n    3. Create a 'papers/' folder with index.md manually")
}

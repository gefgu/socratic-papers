package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"socratic-papers/internal/commands"
	"socratic-papers/internal/config"
	"socratic-papers/internal/gemini"
	"socratic-papers/internal/models"
	"socratic-papers/internal/pdf"
	"socratic-papers/internal/storage"
	"socratic-papers/internal/tui"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	// Parse command
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "init":
			dir := "."
			if len(os.Args) > 2 {
				dir = os.Args[2]
			}
			return commands.InitProject(dir)
		case "add":
			return commands.AddPaper(os.Args[2:])
		case "help", "-h", "--help":
			printHelp()
			return nil
		case "leitner":
			return runLeitnerMode()
		default:
			return fmt.Errorf("unknown command: %s", os.Args[1])
		}
	}

	// Default: run main TUI
	return runMainTUI()
}

func printHelp() {
	fmt.Println("Socratic Papers - Academic paper management with spaced repetition")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  socratic-papers                            Launch interactive TUI")
	fmt.Println("  socratic-papers init [dir]                 Initialize a new project")
	fmt.Println("  socratic-papers add --doi <doi> --filename <file>   Add paper to index.md")
	fmt.Println("  socratic-papers leitner                    Open Leitner box view directly")
	fmt.Println("  socratic-papers help                       Show this help")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  socratic-papers add --doi 10.1234/example.2024 --filename my_paper.pdf")
	fmt.Println()
	fmt.Println("In the TUI:")
	fmt.Println("  enter:  Create/view notes for selected paper")
	fmt.Println("  l:      Open Leitner box view")
	fmt.Println("  q:      Quit")
}

func runMainTUI() error {
	// Find workspace root
	workspaceRoot, err := commands.GetWorkspaceRoot()
	if err != nil {
		return err
	}

	// Load config (may not exist if using papers/ directly)
	configPath := filepath.Join(workspaceRoot, ".socratic-papers.yaml")
	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		// Config doesn't exist, use defaults
		fmt.Fprintf(os.Stderr, "Info: Using default configuration\n")
		cfg = config.DefaultConfig()
	}

	// Load papers
	papers, err := commands.LoadWorkspace(workspaceRoot)
	if err != nil {
		return err
	}

	if len(papers) == 0 {
		fmt.Println("No papers found in papers/index.md")
		fmt.Println("Add your papers to papers/index.md to get started.")
		return nil
	}

	// Start with paper list
	p := tea.NewProgram(tui.NewPaperListModel(papers), tea.WithAltScreen())
	finalModel, err := p.Run()
	if err != nil {
		return err
	}

	// Handle user choice
	m := finalModel.(tui.PaperListModel)

	if m.ShouldShowLeitner() {
		return runLeitnerView(workspaceRoot, cfg, papers)
	}

	if choice := m.GetChoice(); choice != nil {
		return handlePaperChoice(workspaceRoot, cfg, choice)
	}

	return nil
}

func runLeitnerMode() error {
	workspaceRoot, err := commands.GetWorkspaceRoot()
	if err != nil {
		return err
	}

	configPath := filepath.Join(workspaceRoot, ".socratic-papers.yaml")
	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		// Config doesn't exist, use defaults
		fmt.Fprintf(os.Stderr, "Info: Using default configuration\n")
		cfg = config.DefaultConfig()
	}

	papers, err := commands.LoadWorkspace(workspaceRoot)
	if err != nil {
		return err
	}

	return runLeitnerView(workspaceRoot, cfg, papers)
}

func runLeitnerView(workspaceRoot string, cfg *config.Config, papers []*models.Paper) error {
	p := tea.NewProgram(tui.NewLeitnerModel(papers), tea.WithAltScreen())
	finalModel, err := p.Run()
	if err != nil {
		return err
	}

	m := finalModel.(tui.LeitnerModel)

	if m.ShouldBackToMain() {
		return runMainTUI()
	}

	if choice := m.GetChoice(); choice != nil {
		return handleNoteReview(workspaceRoot, cfg, choice)
	}

	return nil
}

func handlePaperChoice(workspaceRoot string, cfg *config.Config, paper *models.Paper) error {
	// Check if notes exist
	latest := paper.GetLatestNote()

	if latest == nil {
		// Create first note
		return createNewNote(workspaceRoot, cfg, paper)
	}

	// Show note menu
	fmt.Println("\nOptions for", paper.DOI)
	fmt.Println("1. View latest note (read-only)")
	fmt.Println("2. Edit latest note")
	fmt.Println("3. Create new version")
	fmt.Println("4. Take quiz")
	fmt.Println("5. Back")
	fmt.Print("\nChoice: ")

	var choice string
	fmt.Scanln(&choice)

	switch choice {
	case "1":
		return viewNote(latest)
	case "2":
		return editNote(cfg, latest)
	case "3":
		return createNoteVersion(workspaceRoot, cfg, paper, latest.Version+1)
	case "4":
		return handleNoteReview(workspaceRoot, cfg, latest)
	default:
		return nil
	}
}

func createNewNote(workspaceRoot string, cfg *config.Config, paper *models.Paper) error {
	notesDir := filepath.Join(workspaceRoot, "notes")
	notePath := storage.GetNotePath(notesDir, paper.DOI, 1)

	note := &models.Note{
		DOI:            paper.DOI,
		Version:        1,
		CreatedAt:      time.Now(),
		LastVisitedAt:  time.Now(),
		LeitnerBox:     1,
		NextReviewDate: models.CalculateNextReviewDate(1, cfg.BoxIntervals),
		Content:        fmt.Sprintf("# Notes for %s\n\n", paper.Title),
		FilePath:       notePath,
	}

	if err := storage.SaveNote(note); err != nil {
		return err
	}

	fmt.Printf("Created %s\n", notePath)

	// Open in editor
	return editNote(cfg, note)
}

func createNoteVersion(workspaceRoot string, cfg *config.Config, paper *models.Paper, version int) error {
	notesDir := filepath.Join(workspaceRoot, "notes")

	// Load previous version for content
	prevVersion := paper.GetLatestNote()
	if prevVersion == nil {
		return fmt.Errorf("no previous version found")
	}

	notePath := storage.GetNotePath(notesDir, paper.DOI, version)

	note := &models.Note{
		DOI:            paper.DOI,
		Version:        version,
		CreatedAt:      time.Now(),
		LastVisitedAt:  time.Now(),
		LeitnerBox:     prevVersion.LeitnerBox,
		NextReviewDate: prevVersion.NextReviewDate,
		LastQuizScore:  prevVersion.LastQuizScore,
		Content:        prevVersion.Content,
		FilePath:       notePath,
	}

	if err := storage.SaveNote(note); err != nil {
		return err
	}

	fmt.Printf("Created version %d: %s\n", version, notePath)

	return editNote(cfg, note)
}

func viewNote(note *models.Note) error {
	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Printf("DOI: %s (v%d)\n", note.DOI, note.Version)
	fmt.Printf("Last visited: %s\n", note.LastVisitedAt.Format("2006-01-02 15:04"))
	fmt.Println(strings.Repeat("=", 80))
	fmt.Println(note.Content)
	fmt.Println(strings.Repeat("=", 80))

	// Update last visited time
	note.LastVisitedAt = time.Now()
	storage.UpdateFrontmatter(note)

	return nil
}

func editNote(cfg *config.Config, note *models.Note) error {
	editor := cfg.Editor
	cmd := exec.Command(editor, note.FilePath)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to open editor: %w", err)
	}

	// Update last visited time
	note.LastVisitedAt = time.Now()
	return storage.UpdateFrontmatter(note)
}

func handleNoteReview(workspaceRoot string, cfg *config.Config, note *models.Note) error {
	// Validate config
	if err := cfg.Validate(); err != nil {
		return err
	}

	fmt.Println("Generating quiz questions...")

	// Extract PDF text
	papersDir := filepath.Join(workspaceRoot, "papers")

	// Find paper for this DOI
	papers, err := commands.LoadWorkspace(workspaceRoot)
	if err != nil {
		return err
	}

	var paper *models.Paper
	for _, p := range papers {
		if p.DOI == note.DOI {
			paper = p
			break
		}
	}

	if paper == nil {
		return fmt.Errorf("paper not found for DOI: %s", note.DOI)
	}

	pdfPath := filepath.Join(papersDir, paper.Filename)
	pdfText, err := pdf.ExtractText(pdfPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Could not extract PDF text: %v\n", err)
		pdfText = ""
	}

	// Truncate PDF text to avoid token limits
	pdfText = pdf.TruncateText(pdfText, 8000)

	// Initialize Gemini client
	client, err := gemini.NewClient(cfg.GeminiAPIKey)
	if err != nil {
		return err
	}
	defer client.Close()

	ctx := context.Background()

	// Generate questions
	questions, err := client.GenerateQuestions(ctx, pdfText, note.Content, cfg.QuizQuestionCount)
	if err != nil {
		return err
	}

	if len(questions) == 0 {
		return fmt.Errorf("no questions generated")
	}

	// Run quiz TUI
	quizModel := tui.NewQuizModel(questions)
	p := tea.NewProgram(quizModel, tea.WithAltScreen())
	finalModel, err := p.Run()
	if err != nil {
		return err
	}

	m := finalModel.(tui.QuizModel)
	if !m.IsDone() {
		return nil
	}

	answers := m.GetAnswers()

	// Evaluate answers
	fmt.Println("\nEvaluating your answers...")
	score, feedback, err := client.EvaluateAnswers(ctx, questions, answers, pdfText, note.Content)
	if err != nil {
		return err
	}

	// Show results
	(&m).SetResults(score, feedback)
	p2 := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p2.Run(); err != nil {
		return err
	}

	// Update note metadata
	note.LastQuizScore = &score
	note.LastVisitedAt = time.Now()

	// Update Leitner box based on score
	if score >= 0.8 {
		note.PromoteBox()
	} else if score < 0.6 {
		note.DemoteBox()
	}
	// 0.6-0.8: keep in same box

	note.NextReviewDate = models.CalculateNextReviewDate(note.LeitnerBox, cfg.BoxIntervals)

	if err := storage.UpdateFrontmatter(note); err != nil {
		return err
	}

	fmt.Printf("\nNote updated: Box %d, next review %s\n",
		note.LeitnerBox,
		note.NextReviewDate.Format("2006-01-02"))

	return nil
}

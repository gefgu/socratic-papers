package tui

import (
	"fmt"
	"strings"

	"socratic-papers/internal/models"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	boxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("63")).
			Padding(1, 2)

	box1Color = lipgloss.Color("196") // Red - needs review soon
	box2Color = lipgloss.Color("214") // Orange - medium term
	box3Color = lipgloss.Color("46")  // Green - mastered
)

type leitnerNoteItem struct {
	note *models.Note
	box  int
}

func (i leitnerNoteItem) FilterValue() string { return i.note.DOI }
func (i leitnerNoteItem) Title() string {
	title := i.note.DOI
	if i.note.IsDueForReview() {
		title += " ⏰ DUE"
	}
	return title
}
func (i leitnerNoteItem) Description() string {
	return fmt.Sprintf("Version %d | Last visited: %s | Next review: %s",
		i.note.Version,
		i.note.LastVisitedAt.Format("2006-01-02"),
		i.note.NextReviewDate.Format("2006-01-02"))
}

type LeitnerModel struct {
	boxes       *models.LeitnerBoxes
	currentBox  int
	list        list.Model
	choice      *models.Note
	quitting    bool
	backToMain  bool
	width       int
	height      int
}

func NewLeitnerModel(papers []*models.Paper) LeitnerModel {
	// Collect all latest notes
	var allNotes []*models.Note
	for _, paper := range papers {
		if latest := paper.GetLatestNote(); latest != nil {
			allNotes = append(allNotes, latest)
		}
	}

	boxes := models.NewLeitnerBoxes(allNotes)
	
	// Start with box 1
	items := makeBoxItems(boxes.Box1, 1)
	l := list.New(items, list.NewDefaultDelegate(), 0, 0)
	l.Title = "Box 1: Review every 1 day"
	l.Styles.Title = titleStyle

	return LeitnerModel{
		boxes:      boxes,
		currentBox: 1,
		list:       l,
	}
}

func (m LeitnerModel) Init() tea.Cmd {
	return nil
}

func (m LeitnerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.list.SetWidth(msg.Width)
		m.list.SetHeight(msg.Height - 10) // Leave room for box display
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.quitting = true
			return m, tea.Quit

		case "esc":
			m.backToMain = true
			return m, tea.Quit

		case "1":
			m.currentBox = 1
			m.list.Title = "Box 1: Review every 1 day"
			m.list.SetItems(makeBoxItems(m.boxes.Box1, 1))
			return m, nil

		case "2":
			m.currentBox = 2
			m.list.Title = "Box 2: Review every 3 days"
			m.list.SetItems(makeBoxItems(m.boxes.Box2, 2))
			return m, nil

		case "3":
			m.currentBox = 3
			m.list.Title = "Box 3: Review every 7 days"
			m.list.SetItems(makeBoxItems(m.boxes.Box3, 3))
			return m, nil

		case "enter":
			// Select note for quiz
			if i, ok := m.list.SelectedItem().(leitnerNoteItem); ok {
				m.choice = i.note
				return m, tea.Quit
			}
		}
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m LeitnerModel) View() string {
	if m.quitting {
		return "Goodbye!\n"
	}

	var s strings.Builder

	// Show box overview
	s.WriteString("\n")
	s.WriteString(m.renderBoxOverview())
	s.WriteString("\n\n")

	// Show current box list
	s.WriteString(m.list.View())
	s.WriteString("\n")

	// Help text
	s.WriteString(helpStyle.Render("1/2/3: switch boxes | enter: quiz | esc: back | q: quit"))

	return s.String()
}

func (m LeitnerModel) renderBoxOverview() string {
	box1 := boxStyle.Copy().BorderForeground(box1Color).
		Render(fmt.Sprintf("Box 1\n%d papers\n%d due", 
			len(m.boxes.Box1), 
			countDue(m.boxes.Box1)))

	box2 := boxStyle.Copy().BorderForeground(box2Color).
		Render(fmt.Sprintf("Box 2\n%d papers\n%d due", 
			len(m.boxes.Box2), 
			countDue(m.boxes.Box2)))

	box3 := boxStyle.Copy().BorderForeground(box3Color).
		Render(fmt.Sprintf("Box 3\n%d papers\n%d due", 
			len(m.boxes.Box3), 
			countDue(m.boxes.Box3)))

	return lipgloss.JoinHorizontal(lipgloss.Top, box1, "  ", box2, "  ", box3)
}

func (m LeitnerModel) GetChoice() *models.Note {
	return m.choice
}

func (m LeitnerModel) ShouldBackToMain() bool {
	return m.backToMain
}

func makeBoxItems(notes []*models.Note, box int) []list.Item {
	items := make([]list.Item, len(notes))
	for i, note := range notes {
		items[i] = leitnerNoteItem{note: note, box: box}
	}
	return items
}

func countDue(notes []*models.Note) int {
	count := 0
	for _, note := range notes {
		if note.IsDueForReview() {
			count++
		}
	}
	return count
}

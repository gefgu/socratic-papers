package tui

import (
	"fmt"

	"socratic-papers/internal/models"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	titleStyle        = lipgloss.NewStyle().MarginLeft(2)
	itemStyle         = lipgloss.NewStyle().PaddingLeft(4)
	selectedItemStyle = lipgloss.NewStyle().PaddingLeft(2).Foreground(lipgloss.Color("170"))
	paginationStyle   = list.DefaultStyles().PaginationStyle.PaddingLeft(4)
	helpStyle         = list.DefaultStyles().HelpStyle.PaddingLeft(4).PaddingBottom(1)
)

type paperItem struct {
	paper *models.Paper
}

func (i paperItem) FilterValue() string { return i.paper.DOI }
func (i paperItem) Title() string {
	title := i.paper.Title
	if title == "" {
		title = i.paper.Filename
	}

	// Add indicators
	indicators := ""
	if len(i.paper.Notes) > 0 {
		indicators += " 📝"
		latest := i.paper.GetLatestNote()
		if latest != nil && latest.IsDueForReview() {
			indicators += " ⏰"
		}
	}

	return title + indicators
}

func (i paperItem) Description() string {
	desc := fmt.Sprintf("DOI: %s", i.paper.DOI)
	if len(i.paper.Notes) > 0 {
		desc += fmt.Sprintf(" | %d note(s)", len(i.paper.Notes))
	}
	return desc
}

type PaperListModel struct {
	list        list.Model
	papers      []*models.Paper
	choice      *models.Paper
	quitting    bool
	showLeitner bool
}

func NewPaperListModel(papers []*models.Paper) PaperListModel {
	items := make([]list.Item, len(papers))
	for i, paper := range papers {
		items[i] = paperItem{paper: paper}
	}

	l := list.New(items, list.NewDefaultDelegate(), 0, 0)
	l.Title = "Socratic Papers"
	l.Styles.Title = titleStyle
	l.Styles.PaginationStyle = paginationStyle
	l.Styles.HelpStyle = helpStyle

	return PaperListModel{
		list:   l,
		papers: papers,
	}
}

func (m PaperListModel) Init() tea.Cmd {
	return nil
}

func (m PaperListModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.list.SetWidth(msg.Width)
		m.list.SetHeight(msg.Height - 2)
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.quitting = true
			return m, tea.Quit

		case "l":
			// Switch to Leitner view
			m.showLeitner = true
			return m, nil

		case "enter":
			// Select paper
			if i, ok := m.list.SelectedItem().(paperItem); ok {
				m.choice = i.paper
				return m, tea.Quit
			}
		}
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m PaperListModel) View() string {
	if m.quitting {
		return "Goodbye!\n"
	}

	return "\n" + m.list.View()
}

func (m PaperListModel) GetChoice() *models.Paper {
	return m.choice
}

func (m PaperListModel) ShouldShowLeitner() bool {
	return m.showLeitner
}

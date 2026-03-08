package tui

import (
	"fmt"
	"strings"

	"socratic-papers/internal/gemini"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	questionStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("86"))

	answerStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("240")).
			Padding(0, 1)

	feedbackStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("170")).
			Padding(1, 2).
			MarginTop(1)
)

type QuizModel struct {
	questions      []gemini.Question
	answers        []string
	currentQ       int
	textarea       textarea.Model
	viewport       viewport.Model
	score          float64
	feedback       string
	showingResults bool
	done           bool
	width          int
	height         int
}

func NewQuizModel(questions []gemini.Question) QuizModel {
	ta := textarea.New()
	ta.Placeholder = "Type your answer here..."
	ta.Focus()
	ta.SetWidth(80)
	ta.SetHeight(5)

	vp := viewport.New(80, 20)

	return QuizModel{
		questions: questions,
		answers:   make([]string, len(questions)),
		currentQ:  0,
		textarea:  ta,
		viewport:  vp,
	}
}

func (m QuizModel) Init() tea.Cmd {
	return textarea.Blink
}

func (m QuizModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.textarea.SetWidth(msg.Width - 10)
		m.viewport.Width = msg.Width - 4
		m.viewport.Height = msg.Height - 15
		return m, nil

	case tea.KeyMsg:
		if m.showingResults {
			switch msg.String() {
			case "ctrl+c", "q", "enter":
				m.done = true
				return m, tea.Quit
			}

			var cmd tea.Cmd
			m.viewport, cmd = m.viewport.Update(msg)
			return m, cmd
		}

		switch msg.String() {
		case "ctrl+c":
			m.done = true
			return m, tea.Quit

		case "ctrl+n":
			// Save current answer and move to next question
			m.answers[m.currentQ] = m.textarea.Value()
			if m.currentQ < len(m.questions)-1 {
				m.currentQ++
				m.textarea.SetValue(m.answers[m.currentQ])
			}
			return m, nil

		case "ctrl+p":
			// Save current answer and move to previous question
			m.answers[m.currentQ] = m.textarea.Value()
			if m.currentQ > 0 {
				m.currentQ--
				m.textarea.SetValue(m.answers[m.currentQ])
			}
			return m, nil

		case "ctrl+s":
			// Submit all answers
			m.answers[m.currentQ] = m.textarea.Value()
			m.showingResults = true
			// In real usage, this would trigger evaluation
			return m, nil
		}
	}

	if !m.showingResults {
		var cmd tea.Cmd
		m.textarea, cmd = m.textarea.Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m QuizModel) View() string {
	if m.showingResults {
		return m.renderResults()
	}

	var s strings.Builder

	// Title
	s.WriteString(titleStyle.Render("Quiz Session"))
	s.WriteString("\n\n")

	// Progress
	progress := fmt.Sprintf("Question %d of %d", m.currentQ+1, len(m.questions))
	s.WriteString(lipgloss.NewStyle().Faint(true).Render(progress))
	s.WriteString("\n\n")

	// Current question
	q := m.questions[m.currentQ]
	s.WriteString(questionStyle.Render(fmt.Sprintf("Q%d: %s", q.Number, q.Question)))
	s.WriteString("\n\n")

	// Answer textarea
	s.WriteString(m.textarea.View())
	s.WriteString("\n\n")

	// Help
	help := "ctrl+n: next | ctrl+p: prev | ctrl+s: submit | ctrl+c: cancel"
	s.WriteString(helpStyle.Render(help))

	return s.String()
}

func (m QuizModel) renderResults() string {
	var s strings.Builder

	s.WriteString(titleStyle.Render("Quiz Results"))
	s.WriteString("\n\n")

	// Score
	scoreText := fmt.Sprintf("Score: %.0f%%", m.score*100)
	scoreColor := lipgloss.Color("46") // Green
	if m.score < 0.6 {
		scoreColor = lipgloss.Color("196") // Red
	} else if m.score < 0.8 {
		scoreColor = lipgloss.Color("214") // Orange
	}

	s.WriteString(lipgloss.NewStyle().
		Bold(true).
		Foreground(scoreColor).
		Render(scoreText))
	s.WriteString("\n\n")

	// Feedback in viewport
	m.viewport.SetContent(m.feedback)
	s.WriteString(m.viewport.View())
	s.WriteString("\n\n")

	// Help
	s.WriteString(helpStyle.Render("Press enter or q to continue"))

	return s.String()
}

func (m QuizModel) IsDone() bool {
	return m.done
}

func (m QuizModel) GetAnswers() []string {
	return m.answers
}

func (m *QuizModel) SetResults(score float64, feedback string) {
	m.score = score
	m.feedback = feedback
}

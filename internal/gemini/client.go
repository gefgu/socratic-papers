package gemini

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

// Client wraps the Gemini API client
type Client struct {
	client *genai.Client
	model  *genai.GenerativeModel
}

// NewClient creates a new Gemini API client
func NewClient(apiKey string) (*Client, error) {
	ctx := context.Background()

	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return nil, fmt.Errorf("failed to create Gemini client: %w", err)
	}

	model := client.GenerativeModel("gemini-flash-latest")
	model.SetTemperature(1)

	return &Client{
		client: client,
		model:  model,
	}, nil
}

// Close closes the Gemini client
func (c *Client) Close() error {
	return c.client.Close()
}

// Question represents a generated quiz question
type Question struct {
	Number   int
	Question string
	Context  string // Optional context/hint
}

// GenerateQuestions generates comprehension questions based on paper and notes
func (c *Client) GenerateQuestions(ctx context.Context, pdfText, noteContent string, count int) ([]Question, error) {
	prompt := buildQuizPrompt(pdfText, noteContent, count)

	resp, err := c.model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return nil, fmt.Errorf("failed to generate questions: %w", err)
	}

	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		return nil, fmt.Errorf("no response from Gemini API")
	}

	// Extract text from response
	var responseText string
	for _, part := range resp.Candidates[0].Content.Parts {
		if text, ok := part.(genai.Text); ok {
			responseText += string(text)
		}
	}

	questions := parseQuestions(responseText)
	return questions, nil
}

// EvaluateAnswers evaluates user answers and returns a score
func (c *Client) EvaluateAnswers(ctx context.Context, questions []Question, answers []string, pdfText, noteContent string) (float64, string, error) {
	prompt := buildEvaluationPrompt(questions, answers, pdfText, noteContent)

	resp, err := c.model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return 0, "", fmt.Errorf("failed to evaluate answers: %w", err)
	}

	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		return 0, "", fmt.Errorf("no response from Gemini API")
	}

	// Extract text from response
	var responseText string
	for _, part := range resp.Candidates[0].Content.Parts {
		if text, ok := part.(genai.Text); ok {
			responseText += string(text)
		}
	}

	// Parse score and feedback from response
	score, feedback := parseEvaluation(responseText)
	return score, feedback, nil
}

func buildQuizPrompt(pdfText, noteContent string, count int) string {
	var prompt strings.Builder

	prompt.WriteString(fmt.Sprintf("You are helping a student review an academic paper using the Socratic method. Generate exactly %d thought-provoking comprehension questions.\n\n", count))

	prompt.WriteString("Paper excerpt:\n")
	prompt.WriteString(pdfText)
	prompt.WriteString("\n\n")

	if noteContent != "" {
		prompt.WriteString("Student's notes:\n")
		prompt.WriteString(noteContent)
		prompt.WriteString("\n\n")
	}

	prompt.WriteString(fmt.Sprintf("Generate exactly %d questions that:\n", count))
	prompt.WriteString("1. Test understanding of key concepts\n")
	prompt.WriteString("2. Encourage critical thinking\n")
	prompt.WriteString("3. Reference the student's notes when relevant\n")
	prompt.WriteString("4. Are open-ended but have clear good answers\n\n")
	prompt.WriteString("Format each question as:\n")
	prompt.WriteString("Q1: [question text]\n")
	prompt.WriteString("Q2: [question text]\n")
	prompt.WriteString("etc.\n")

	return prompt.String()
}

func buildEvaluationPrompt(questions []Question, answers []string, pdfText, noteContent string) string {
	var prompt strings.Builder

	prompt.WriteString("Evaluate these answers to questions about an academic paper.\n\n")

	prompt.WriteString("Paper context:\n")
	prompt.WriteString(pdfText[:min(2000, len(pdfText))]) // Limit context size
	prompt.WriteString("\n\n")

	for i, q := range questions {
		prompt.WriteString(fmt.Sprintf("Q%d: %s\n", i+1, q.Question))
		if i < len(answers) {
			prompt.WriteString(fmt.Sprintf("A%d: %s\n", i+1, answers[i]))
		}
		prompt.WriteString("\n")
	}

	prompt.WriteString("Provide:\n")
	prompt.WriteString("1. A score from 0.0 to 1.0\n")
	prompt.WriteString("2. Brief feedback on each answer\n")
	prompt.WriteString("3. Overall assessment\n\n")
	prompt.WriteString("Format: SCORE: 0.X\nFEEDBACK:\n[your feedback]")

	return prompt.String()
}

func parseQuestions(responseText string) []Question {
	var questions []Question
	lines := strings.Split(responseText, "\n")

	questionNum := 0
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// Match Q1:, Q2:, etc.
		if strings.HasPrefix(line, "Q") && strings.Contains(line, ":") {
			questionNum++
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				questions = append(questions, Question{
					Number:   questionNum,
					Question: strings.TrimSpace(parts[1]),
				})
			}
		}
	}

	return questions
}

func parseEvaluation(responseText string) (float64, string) {
	lines := strings.Split(responseText, "\n")
	score := 0.5 // Default to middle score
	feedback := responseText

	for i, line := range lines {
		if strings.HasPrefix(strings.ToUpper(line), "SCORE:") {
			// Extract score
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				scoreStr := strings.TrimSpace(parts[1])
				fmt.Sscanf(scoreStr, "%f", &score)
			}

			// Everything after this is feedback
			if i+1 < len(lines) {
				feedback = strings.Join(lines[i+1:], "\n")
			}
			break
		}
	}

	return score, strings.TrimSpace(feedback)
}

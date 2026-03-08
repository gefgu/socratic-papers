package models

import "time"

// Paper represents a research paper with its metadata
type Paper struct {
	DOI      string
	Filename string
	Title    string
	Notes    []*Note
}

// Note represents a versioned note for a paper
type Note struct {
	DOI            string    `yaml:"doi"`
	Version        int       `yaml:"version"`
	CreatedAt      time.Time `yaml:"created_at"`
	LastVisitedAt  time.Time `yaml:"last_visited_at"`
	LeitnerBox     int       `yaml:"leitner_box"`
	NextReviewDate time.Time `yaml:"next_review_date"`
	LastQuizScore  *float64  `yaml:"last_quiz_score,omitempty"`
	Content        string    `yaml:"-"` // Markdown content below frontmatter
	FilePath       string    `yaml:"-"` // Full path to the note file
}

// IsNoteFile checks if a filename matches the note pattern: doi_v{N}.md
func IsNoteFile(filename string) bool {
	// Simple check - can be enhanced with regex later
	return len(filename) > 6 && filename[len(filename)-3:] == ".md"
}

// GetLatestNote returns the note with the highest version number
func (p *Paper) GetLatestNote() *Note {
	if len(p.Notes) == 0 {
		return nil
	}
	
	latest := p.Notes[0]
	for _, note := range p.Notes {
		if note.Version > latest.Version {
			latest = note
		}
	}
	return latest
}

// IsDueForReview checks if a note is due for review based on next review date
func (n *Note) IsDueForReview() bool {
	return time.Now().After(n.NextReviewDate)
}

// PromoteBox moves the note to the next Leitner box (max 3)
func (n *Note) PromoteBox() {
	if n.LeitnerBox < 3 {
		n.LeitnerBox++
	}
}

// DemoteBox moves the note back to box 1
func (n *Note) DemoteBox() {
	n.LeitnerBox = 1
}

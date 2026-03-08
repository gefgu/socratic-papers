package models

import "time"

// LeitnerBoxes represents the 3-box spaced repetition system
type LeitnerBoxes struct {
	Box1 []*Note // Review every 1 day
	Box2 []*Note // Review every 3 days
	Box3 []*Note // Review every 7 days
}

// NewLeitnerBoxes creates and populates Leitner boxes from notes
func NewLeitnerBoxes(notes []*Note) *LeitnerBoxes {
	boxes := &LeitnerBoxes{
		Box1: make([]*Note, 0),
		Box2: make([]*Note, 0),
		Box3: make([]*Note, 0),
	}

	for _, note := range notes {
		switch note.LeitnerBox {
		case 1:
			boxes.Box1 = append(boxes.Box1, note)
		case 2:
			boxes.Box2 = append(boxes.Box2, note)
		case 3:
			boxes.Box3 = append(boxes.Box3, note)
		default:
			// Default to box 1 for invalid values
			note.LeitnerBox = 1
			boxes.Box1 = append(boxes.Box1, note)
		}
	}

	return boxes
}

// GetDueNotes returns all notes that are due for review
func (lb *LeitnerBoxes) GetDueNotes() []*Note {
	var due []*Note
	
	for _, note := range lb.Box1 {
		if note.IsDueForReview() {
			due = append(due, note)
		}
	}
	for _, note := range lb.Box2 {
		if note.IsDueForReview() {
			due = append(due, note)
		}
	}
	for _, note := range lb.Box3 {
		if note.IsDueForReview() {
			due = append(due, note)
		}
	}
	
	return due
}

// CalculateNextReviewDate calculates when to review next based on box and intervals
func CalculateNextReviewDate(box int, intervals []int) time.Time {
	if box < 1 || box > len(intervals) {
		box = 1
	}
	days := intervals[box-1]
	return time.Now().AddDate(0, 0, days)
}
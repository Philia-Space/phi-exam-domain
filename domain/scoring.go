package domain

import "math"

// CalculatePercentage computes the rounded percentage of correct answers.
func CalculatePercentage(correct, total int) int {
	if total == 0 {
		return 0
	}
	return int(math.Round(float64(correct) / float64(total) * 100))
}

// SectionBreakdown maps each section to the number of correct answers.
type SectionBreakdown map[Section]int

// AnswerDetail pairs a question's section with whether it was answered correctly.
type AnswerDetail struct {
	Section   Section
	IsCorrect bool
}

// CalculateSectionBreakdown tallies correct answers per section.
func CalculateSectionBreakdown(answers []AnswerDetail) SectionBreakdown {
	breakdown := make(SectionBreakdown)
	for _, a := range answers {
		if a.IsCorrect {
			breakdown[a.Section]++
		}
	}
	return breakdown
}

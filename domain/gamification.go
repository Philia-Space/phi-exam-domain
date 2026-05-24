package domain

// CalculateXP returns XP earned for a result. 10 XP per correct answer.
func CalculateXP(correctCount int) int {
	return correctCount * 10
}

// RankThresholds defines the XP required for each rank.
var RankThresholds = []struct {
	Name  string
	MinXP int
}{
	{"Beginner", 0},
	{"Apprentice", 500},
	{"Scholar", 1500},
	{"Master", 5000},
	{"Sensei", 10000},
}

// CalculateRank returns the rank name for a given XP total.
func CalculateRank(xp int) string {
	rank := RankThresholds[0].Name
	for _, r := range RankThresholds {
		if xp >= r.MinXP {
			rank = r.Name
		}
	}
	return rank
}

// NextRank returns the next rank above the current one, or nil if max rank.
func NextRank(xp int) *struct {
	Name  string
	MinXP int
} {
	for i, r := range RankThresholds {
		if xp < r.MinXP {
			if i == 0 {
				return &RankThresholds[0]
			}
			return &RankThresholds[i]
		}
	}
	return nil
}

// LevelDifficulty returns a numeric difficulty for comparing JLPT levels.
// N5=1 (easiest), N1=5 (hardest). Used for BestLevel comparison.
func LevelDifficulty(level JLPTLevel) int {
	switch level {
	case N5:
		return 1
	case N4:
		return 2
	case N3:
		return 3
	case N2:
		return 4
	case N1:
		return 5
	default:
		return 0
	}
}

// IsHarderLevel returns true if level a is harder than level b.
func IsHarderLevel(a, b JLPTLevel) bool {
	return LevelDifficulty(a) > LevelDifficulty(b)
}

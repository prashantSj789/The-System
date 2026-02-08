package level

// XPRequiredForLevel returns the total XP required to reach the given level.
// Non-linear growth: quadratic with a linear term to smooth early progression.
func XPRequiredForLevel(level int) int {
	if level <= 0 {
		return 0
	}
	return (level * level * 100) + (level * 50)
}

// LevelForTotalXP derives a level from total accumulated XP.
func LevelForTotalXP(totalXP int) int {
	if totalXP <= 0 {
		return 0
	}

	level := 0
	for {
		next := level + 1
		if XPRequiredForLevel(next) > totalXP {
			return level
		}
		level = next
	}
}

// Progress represents level state derived from total XP.
type Progress struct {
	Level       int
	TotalXP     int
	OverflowXP  int
	NextLevelXP int
}

// ProgressForTotalXP returns current level and overflow XP into that level.
func ProgressForTotalXP(totalXP int) Progress {
	if totalXP < 0 {
		totalXP = 0
	}

	level := LevelForTotalXP(totalXP)
	currentLevelXP := XPRequiredForLevel(level)
	nextLevelXP := XPRequiredForLevel(level + 1)
	overflow := totalXP - currentLevelXP
	if overflow < 0 {
		overflow = 0
	}

	return Progress{
		Level:       level,
		TotalXP:     totalXP,
		OverflowXP:  overflow,
		NextLevelXP: nextLevelXP,
	}
}

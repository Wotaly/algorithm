package algorithm

import (
	"math"
)

func CalculateGlobalScore(m RankMetrics) float64 {
	engagement := float64(m.Likes*1 + m.Replies*27 + m.Reposts*20 + m.Quotes*30)
	gravity := 1.8
	timeFactor := math.Pow(m.HoursOld+2, gravity)
	score := engagement / timeFactor

	switch {
	case m.HoursOld <= 0.25:
		score *= 3.0
	case m.HoursOld <= 1:
		score *= 2.2
	case m.HoursOld <= 3:
		score *= 1.7
	case m.HoursOld <= 6:
		score *= 1.35
	case m.HoursOld <= 12:
		score *= 1.15
	case m.HoursOld >= 36:
		score *= 0.45
	case m.HoursOld >= 24:
		score *= 0.7
	}

	return score
}

func CalculatePersonalizedScore(globalScore float64, hoursOld float64, isOshimen bool) float64 {
	score := globalScore

	if isOshimen {
		score *= 1.5
	}

	if hoursOld < 1.0 {
		score *= 1.2
	}

	return score
}

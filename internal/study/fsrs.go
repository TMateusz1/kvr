package study

import "math"

// FSRS-4.5 default weights w[0..18].
var fsrsWeights = [19]float64{
	0.4072, 1.1829, 3.1262, 15.4722,
	7.2102, 0.5316, 1.0651, 0.0234,
	1.616, 0.1544, 1.0824, 1.9813,
	0.0953, 0.2975, 2.2042, 0.2407,
	2.9466, 0.5034, 0.6567,
}

const (
	fsrsRetention = 0.9
	fsrsFactor    = 19.0 / 81.0
	fsrsDecay     = -0.5
)

func (s sideState) reviewFSRS(rating int, now int64) sideState {
	if rating == RatingAgain && s.reviews > 0 {
		s.lapses++
	}
	if s.reviews == 0 || s.stability <= 0 {
		s.stability = fsrsWeights[rating-1]
		s.difficulty = fsrsInitialDifficulty(rating)
	} else {
		elapsed := math.Max(0, float64(now-s.lastReview)/daySeconds)
		r := math.Pow(1+fsrsFactor*elapsed/s.stability, fsrsDecay)
		s.difficulty = fsrsNextDifficulty(s.difficulty, rating)
		switch {
		case rating == RatingAgain:
			s.stability = fsrsForgetStability(s.difficulty, s.stability, r)
		case elapsed < 1:
			// Same-day recall uses the short-term FSRS update.
			s.stability *= math.Exp(fsrsWeights[17] * (float64(rating-3) + fsrsWeights[18]))
		default:
			s.stability = fsrsRecallStability(s.difficulty, s.stability, r, rating)
		}
	}
	s.reviews++
	s.lastReview = now
	if rating == RatingAgain {
		s.interval = 0
		s.due = now + againDelay
	} else {
		s.interval = fsrsInterval(s.stability)
		s.due = now + int64(s.interval)*daySeconds
	}
	return s
}

func fsrsInitialDifficulty(rating int) float64 {
	d := fsrsWeights[4] - math.Exp(fsrsWeights[5]*float64(rating-1)) + 1
	return math.Min(10, math.Max(1, d))
}

func fsrsNextDifficulty(d float64, rating int) float64 {
	next := d - fsrsWeights[6]*float64(rating-3)
	next = d + (next-d)*(10-d)/9
	next = fsrsWeights[7]*fsrsInitialDifficulty(RatingGood) + (1-fsrsWeights[7])*next
	return math.Min(10, math.Max(1, next))
}

func fsrsRecallStability(d, s, r float64, rating int) float64 {
	hard, easy := 1.0, 1.0
	if rating == RatingHard {
		hard = fsrsWeights[15]
	}
	if rating == RatingEasy {
		easy = fsrsWeights[16]
	}
	return s * (1 + math.Exp(fsrsWeights[8])*(11-d)*math.Pow(s, -fsrsWeights[9])*(math.Exp(fsrsWeights[10]*(1-r))-1)*hard*easy)
}

func fsrsForgetStability(d, s, r float64) float64 {
	return fsrsWeights[11] * math.Pow(d, -fsrsWeights[12]) * (math.Pow(s+1, fsrsWeights[13]) - 1) * math.Exp(fsrsWeights[14]*(1-r))
}

// fsrsInterval solves the forgetting curve for desired retention; with
// retention 0.9 and decay -0.5 the interval in days equals stability.
func fsrsInterval(s float64) int {
	days := math.Round(s / fsrsFactor * (math.Pow(fsrsRetention, 1/fsrsDecay) - 1))
	return int(math.Min(36500, math.Max(1, days)))
}

// BootstrapFSRS replays chronological history for one side so cards
// switching from SM-2 start with accurate FSRS state.
func BootstrapFSRS(events []HistoryEvent, reverse bool) (stability, difficulty float64, lapses int, lastReview int64) {
	var s sideState
	for _, e := range events {
		if e.Reverse != reverse || e.Rating < RatingAgain || e.Rating > RatingEasy {
			continue
		}
		s = s.reviewFSRS(e.Rating, e.At)
	}
	return s.stability, s.difficulty, s.lapses, s.lastReview
}

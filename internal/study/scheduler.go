package study

import (
	"fmt"
	"math"
)

// Review ratings accepted by Schedule.
const (
	RatingAgain = 1
	RatingHard  = 2
	RatingGood  = 3
	RatingEasy  = 4
)

const (
	DefaultEase = 2.5
	minEase     = 1.3
	againDelay  = 10 * 60
	daySeconds  = 24 * 60 * 60
)

// Scheduler algorithms accepted by ScheduleOptions.
const (
	SchedulerSM2  = "sm2"
	SchedulerFSRS = "fsrs"
)

// ScheduleOptions selects the card side and the scheduling algorithm.
type ScheduleOptions struct {
	Reverse   bool
	Scheduler string // "sm2" (default if empty) or "fsrs"
}

// sideState mirrors one direction's scheduling fields so both schedulers
// can treat forward and reverse identically.
type sideState struct {
	due        int64
	interval   int
	ease       float64
	reviews    int
	stability  float64
	difficulty float64
	lapses     int
	lastReview int64
}

// Schedule applies a rating to the forward side of a copy of c using SM-2.
// It is pure: the caller supplies now (Unix seconds) and persists the result.
func Schedule(c Card, rating int, now int64) (Card, error) {
	return ScheduleWith(c, rating, now, ScheduleOptions{})
}

// ScheduleWith applies a rating to one side of a copy of c, leaving the
// other side's scheduling state untouched.
func ScheduleWith(c Card, rating int, now int64, opts ScheduleOptions) (Card, error) {
	if rating < RatingAgain || rating > RatingEasy {
		return Card{}, fmt.Errorf("invalid rating %d: must be 1 (again) to 4 (easy)", rating)
	}
	var s sideState
	if opts.Reverse {
		if c.RevEase == 0 {
			c.RevEase = DefaultEase
		}
		s = sideState{
			due: c.RevDue, interval: c.RevInterval, ease: c.RevEase, reviews: c.RevReviews,
			stability: c.RevStability, difficulty: c.RevDifficulty, lapses: c.RevLapses, lastReview: c.RevLastReview,
		}
	} else {
		s = sideState{
			due: c.Due, interval: c.Interval, ease: c.Ease, reviews: c.Reviews,
			stability: c.Stability, difficulty: c.Difficulty, lapses: c.Lapses, lastReview: c.LastReview,
		}
	}
	if opts.Scheduler == SchedulerFSRS {
		s = s.reviewFSRS(rating, now)
	} else {
		s = s.reviewSM2(rating, now)
	}
	if opts.Reverse {
		c.RevDue, c.RevInterval, c.RevEase, c.RevReviews = s.due, s.interval, s.ease, s.reviews
		c.RevStability, c.RevDifficulty, c.RevLapses, c.RevLastReview = s.stability, s.difficulty, s.lapses, s.lastReview
	} else {
		c.Due, c.Interval, c.Ease, c.Reviews = s.due, s.interval, s.ease, s.reviews
		c.Stability, c.Difficulty, c.Lapses, c.LastReview = s.stability, s.difficulty, s.lapses, s.lastReview
	}
	c.Leech = c.IsLeech()
	return c, nil
}

func (s sideState) reviewSM2(rating int, now int64) sideState {
	if rating == RatingAgain && s.reviews > 0 {
		s.lapses++
	}
	s.reviews++
	s.lastReview = now
	switch rating {
	case RatingAgain:
		s.ease = math.Max(minEase, s.ease-0.2)
		s.interval = 0
		s.due = now + againDelay
	case RatingHard:
		s.ease = math.Max(minEase, s.ease-0.15)
		s.interval = grow(s.interval, 1, 1.2)
		s.due = now + int64(s.interval)*daySeconds
	case RatingGood:
		s.interval = grow(s.interval, 3, s.ease)
		s.due = now + int64(s.interval)*daySeconds
	case RatingEasy:
		s.ease += 0.15
		s.interval = grow(s.interval, 5, s.ease*1.3)
		s.due = now + int64(s.interval)*daySeconds
	}
	return s
}

// grow returns first for a card without an interval, otherwise ease-driven
// growth that always advances the schedule by at least one day.
func grow(interval, first int, factor float64) int {
	if interval <= 0 {
		return first
	}
	next := int(math.Round(float64(interval) * factor))
	if next <= interval {
		next = interval + 1
	}
	return min(next, 36500)
}

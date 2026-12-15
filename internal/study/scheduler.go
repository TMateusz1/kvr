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

// Schedule applies a rating to a copy of c. It is pure: the caller supplies
// now (Unix seconds) and persists the result.
func Schedule(c Card, rating int, now int64) (Card, error) {
	c.Reviews++
	switch rating {
	case RatingAgain:
		c.Ease = math.Max(minEase, c.Ease-0.2)
		c.Interval = 0
		c.Due = now + againDelay
	case RatingHard:
		c.Ease = math.Max(minEase, c.Ease-0.15)
		c.Interval = grow(c.Interval, 1, 1.2)
		c.Due = now + int64(c.Interval)*daySeconds
	case RatingGood:
		c.Interval = grow(c.Interval, 3, c.Ease)
		c.Due = now + int64(c.Interval)*daySeconds
	case RatingEasy:
		c.Ease += 0.15
		c.Interval = grow(c.Interval, 5, c.Ease*1.3)
		c.Due = now + int64(c.Interval)*daySeconds
	default:
		return Card{}, fmt.Errorf("invalid rating %d: must be 1 (again) to 4 (easy)", rating)
	}
	return c, nil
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

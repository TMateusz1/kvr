package study

import (
	"math"
	"testing"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestScheduleInitialIntervals(t *testing.T) {
	now := int64(1_700_000_000)
	fresh := Card{Due: now, Interval: 0, Ease: DefaultEase}
	for _, tc := range []struct {
		rating int
		days   int
	}{
		{RatingHard, 1},
		{RatingGood, 3},
		{RatingEasy, 5},
	} {
		got, err := Schedule(fresh, tc.rating, now)
		if err != nil {
			t.Fatalf("rating %d: %v", tc.rating, err)
		}
		if got.Interval != tc.days {
			t.Errorf("rating %d: interval = %d, want %d", tc.rating, got.Interval, tc.days)
		}
		if want := now + int64(tc.days)*daySeconds; got.Due != want {
			t.Errorf("rating %d: due = %d, want %d", tc.rating, got.Due, want)
		}
		if got.Reviews != 1 {
			t.Errorf("rating %d: reviews = %d, want 1", tc.rating, got.Reviews)
		}
	}
}

func TestScheduleAgain(t *testing.T) {
	now := int64(1_700_000_000)
	c := Card{Due: now - 50, Interval: 12, Ease: 2.5, Reviews: 4}
	got, err := Schedule(c, RatingAgain, now)
	if err != nil {
		t.Fatal(err)
	}
	if got.Due != now+againDelay {
		t.Errorf("due = %d, want %d (10 minutes)", got.Due, now+againDelay)
	}
	if got.Interval != 0 {
		t.Errorf("interval = %d, want 0", got.Interval)
	}
	if !almostEqual(got.Ease, 2.3) {
		t.Errorf("ease = %v, want 2.3", got.Ease)
	}
	if got.Reviews != 5 {
		t.Errorf("reviews = %d, want 5", got.Reviews)
	}
}

func TestScheduleGrowth(t *testing.T) {
	now := int64(1_700_000_000)
	for _, tc := range []struct {
		name     string
		card     Card
		rating   int
		interval int
		ease     float64
	}{
		{"good grows by ease", Card{Interval: 3, Ease: 2.5}, RatingGood, 8, 2.5},
		{"easy grows by ease with bonus", Card{Interval: 5, Ease: 2.5}, RatingEasy, 17, 2.65},
		{"hard grows conservatively", Card{Interval: 4, Ease: 2.5}, RatingHard, 5, 2.35},
		{"hard always advances", Card{Interval: 1, Ease: 2.5}, RatingHard, 2, 2.35},
		{"good always advances", Card{Interval: 1, Ease: minEase}, RatingGood, 2, minEase},
	} {
		got, err := Schedule(tc.card, tc.rating, now)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if got.Interval != tc.interval {
			t.Errorf("%s: interval = %d, want %d", tc.name, got.Interval, tc.interval)
		}
		if !almostEqual(got.Ease, tc.ease) {
			t.Errorf("%s: ease = %v, want %v", tc.name, got.Ease, tc.ease)
		}
		if want := now + int64(tc.interval)*daySeconds; got.Due != want {
			t.Errorf("%s: due = %d, want %d", tc.name, got.Due, want)
		}
	}
}

func TestScheduleEaseFloor(t *testing.T) {
	now := int64(1_700_000_000)
	c := Card{Interval: 2, Ease: minEase}
	for _, rating := range []int{RatingAgain, RatingHard} {
		got, err := Schedule(c, rating, now)
		if err != nil {
			t.Fatal(err)
		}
		if !almostEqual(got.Ease, minEase) {
			t.Errorf("rating %d: ease = %v, want floor %v", rating, got.Ease, minEase)
		}
	}
}

func TestScheduleInvalidRating(t *testing.T) {
	for _, rating := range []int{-1, 0, 5} {
		if _, err := Schedule(Card{Ease: DefaultEase}, rating, 0); err == nil {
			t.Errorf("rating %d: want error", rating)
		}
	}
}

func TestScheduleDoesNotMutateInput(t *testing.T) {
	c := Card{ID: 1, Due: 100, Interval: 3, Ease: 2.5, Reviews: 2}
	before := c
	if _, err := Schedule(c, RatingGood, 1_000); err != nil {
		t.Fatal(err)
	}
	if c != before {
		t.Errorf("input card mutated: %+v, want %+v", c, before)
	}
}

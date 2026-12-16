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
		if _, err := ScheduleWith(Card{}, rating, 0, ScheduleOptions{Reverse: true, Scheduler: SchedulerFSRS}); err == nil {
			t.Errorf("rating %d: ScheduleWith want error", rating)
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

func TestScheduleUpdatesStatus(t *testing.T) {
	now := int64(1_700_000_000)
	c := Card{Interval: 5, Ease: DefaultEase, Reviews: 3, Lapses: 1}
	got, err := Schedule(c, RatingAgain, now)
	if err != nil {
		t.Fatal(err)
	}
	if got.LastReview != now {
		t.Errorf("lastReview = %d, want %d", got.LastReview, now)
	}
	if got.Lapses != 2 {
		t.Errorf("lapses = %d, want 2", got.Lapses)
	}
	if got.Leech {
		t.Errorf("leech = true, want false below threshold")
	}
	// A first review (Reviews == 0) rating Again must not count as a lapse.
	fresh, err := Schedule(Card{Ease: DefaultEase}, RatingAgain, now)
	if err != nil {
		t.Fatal(err)
	}
	if fresh.Lapses != 0 {
		t.Errorf("first-review lapses = %d, want 0", fresh.Lapses)
	}
}

func TestScheduleWithReverseIndependence(t *testing.T) {
	now := int64(1_700_000_000)
	for _, scheduler := range []string{SchedulerSM2, SchedulerFSRS} {
		c := Card{
			Due: now, Interval: 4, Ease: 2.5, Reviews: 3, Stability: 8, Difficulty: 5, Lapses: 1, LastReview: now - 4*daySeconds,
			RevDue: now, RevInterval: 6, RevEase: 2.4, RevReviews: 2, RevStability: 12, RevDifficulty: 6, RevLapses: 2, RevLastReview: now - 6*daySeconds,
		}
		fwd, err := ScheduleWith(c, RatingGood, now, ScheduleOptions{Scheduler: scheduler})
		if err != nil {
			t.Fatal(err)
		}
		if fwd.RevDue != c.RevDue || fwd.RevInterval != c.RevInterval || fwd.RevEase != c.RevEase ||
			fwd.RevReviews != c.RevReviews || fwd.RevStability != c.RevStability || fwd.RevDifficulty != c.RevDifficulty ||
			fwd.RevLapses != c.RevLapses || fwd.RevLastReview != c.RevLastReview {
			t.Errorf("%s forward review changed reverse state: %+v", scheduler, fwd)
		}
		rev, err := ScheduleWith(c, RatingGood, now, ScheduleOptions{Reverse: true, Scheduler: scheduler})
		if err != nil {
			t.Fatal(err)
		}
		if rev.Due != c.Due || rev.Interval != c.Interval || rev.Ease != c.Ease || rev.Reviews != c.Reviews ||
			rev.Stability != c.Stability || rev.Difficulty != c.Difficulty || rev.Lapses != c.Lapses || rev.LastReview != c.LastReview {
			t.Errorf("%s reverse review changed forward state: %+v", scheduler, rev)
		}
		if rev.RevReviews != c.RevReviews+1 || rev.RevLastReview != now {
			t.Errorf("%s reverse review did not advance reverse side: %+v", scheduler, rev)
		}
	}
}

func TestScheduleWithReverseSM2(t *testing.T) {
	now := int64(1_700_000_000)
	opts := ScheduleOptions{Reverse: true, Scheduler: SchedulerSM2}
	got, err := ScheduleWith(Card{}, RatingGood, now, opts)
	if err != nil {
		t.Fatal(err)
	}
	if !almostEqual(got.RevEase, DefaultEase) {
		t.Errorf("revEase = %v, want initialized to %v", got.RevEase, DefaultEase)
	}
	if got.RevInterval != 3 || got.RevDue != now+3*daySeconds {
		t.Errorf("first reverse good: interval = %d due = %d, want 3 / %d", got.RevInterval, got.RevDue, now+3*daySeconds)
	}
	again, err := ScheduleWith(got, RatingAgain, now+3*daySeconds, opts)
	if err != nil {
		t.Fatal(err)
	}
	if again.RevLapses != 1 || again.RevInterval != 0 || again.RevDue != now+3*daySeconds+againDelay {
		t.Errorf("reverse again: lapses = %d interval = %d due = %d", again.RevLapses, again.RevInterval, again.RevDue)
	}
	if !almostEqual(again.RevEase, DefaultEase-0.2) {
		t.Errorf("revEase = %v, want %v", again.RevEase, DefaultEase-0.2)
	}
}

func TestIsLeech(t *testing.T) {
	for _, tc := range []struct {
		lapses, revLapses int
		want              bool
	}{
		{0, 0, false},
		{LeechThreshold - 1, LeechThreshold - 1, false},
		{LeechThreshold, 0, true},
		{0, LeechThreshold, true},
		{LeechThreshold + 3, 0, true},
	} {
		c := Card{Lapses: tc.lapses, RevLapses: tc.revLapses}
		if got := c.IsLeech(); got != tc.want {
			t.Errorf("IsLeech(lapses=%d, revLapses=%d) = %v, want %v", tc.lapses, tc.revLapses, got, tc.want)
		}
	}
	// Schedule flags the card once Again pushes lapses to the threshold.
	c := Card{Interval: 5, Ease: DefaultEase, Reviews: 20, Lapses: LeechThreshold - 1}
	got, err := Schedule(c, RatingAgain, 1_000)
	if err != nil {
		t.Fatal(err)
	}
	if got.Lapses != LeechThreshold || !got.Leech {
		t.Errorf("lapses = %d leech = %v, want %d / true", got.Lapses, got.Leech, LeechThreshold)
	}
}

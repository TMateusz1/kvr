package study

import (
	"math"
	"testing"
)

func fsrsOpts(reverse bool) ScheduleOptions {
	return ScheduleOptions{Reverse: reverse, Scheduler: SchedulerFSRS}
}

func TestFSRSInitialReviews(t *testing.T) {
	now := int64(1_700_000_000)
	for _, tc := range []struct {
		rating     int
		interval   int
		stability  float64
		difficulty float64
	}{
		{RatingAgain, 0, 0.4072, 7.2102},
		{RatingHard, 1, 1.1829, 6.5085},
		{RatingGood, 3, 3.1262, 5.3146},
		{RatingEasy, 15, 15.4722, 3.2829},
	} {
		got, err := ScheduleWith(Card{}, tc.rating, now, fsrsOpts(false))
		if err != nil {
			t.Fatalf("rating %d: %v", tc.rating, err)
		}
		if got.Interval != tc.interval {
			t.Errorf("rating %d: interval = %d, want %d", tc.rating, got.Interval, tc.interval)
		}
		wantDue := now + int64(tc.interval)*daySeconds
		if tc.rating == RatingAgain {
			wantDue = now + againDelay
		}
		if got.Due != wantDue {
			t.Errorf("rating %d: due = %d, want %d", tc.rating, got.Due, wantDue)
		}
		if !almostEqual(got.Stability, tc.stability) {
			t.Errorf("rating %d: stability = %v, want %v", tc.rating, got.Stability, tc.stability)
		}
		if math.Abs(got.Difficulty-tc.difficulty) > 1e-3 {
			t.Errorf("rating %d: difficulty = %v, want ~%v", tc.rating, got.Difficulty, tc.difficulty)
		}
		if got.Reviews != 1 || got.LastReview != now || got.Lapses != 0 {
			t.Errorf("rating %d: reviews = %d lastReview = %d lapses = %d", tc.rating, got.Reviews, got.LastReview, got.Lapses)
		}
	}
}

func TestFSRSReinitializesWithoutStability(t *testing.T) {
	now := int64(1_700_000_000)
	c := Card{Reviews: 3, Ease: DefaultEase, Interval: 9, LastReview: now - 9*daySeconds}
	got, err := ScheduleWith(c, RatingGood, now, fsrsOpts(false))
	if err != nil {
		t.Fatal(err)
	}
	if !almostEqual(got.Stability, fsrsWeights[RatingGood-1]) || got.Difficulty < 1 || got.Difficulty > 10 {
		t.Errorf("stability = %v difficulty = %v, want fresh FSRS state", got.Stability, got.Difficulty)
	}
}

func TestFSRSSubsequentGrowth(t *testing.T) {
	now := int64(1_700_000_000)
	base := Card{Reviews: 5, Stability: 10, Difficulty: 5, Interval: 10, Due: now, LastReview: now - 10*daySeconds}
	var prev float64
	for _, rating := range []int{RatingHard, RatingGood, RatingEasy} {
		got, err := ScheduleWith(base, rating, now, fsrsOpts(false))
		if err != nil {
			t.Fatalf("rating %d: %v", rating, err)
		}
		if got.Stability <= base.Stability || got.Stability <= prev {
			t.Errorf("rating %d: stability = %v, want growth beyond %v and %v", rating, got.Stability, base.Stability, prev)
		}
		prev = got.Stability
		// At 0.9 desired retention the interval in days equals rounded stability.
		if got.Interval != int(math.Round(got.Stability)) {
			t.Errorf("rating %d: interval = %d, want %d", rating, got.Interval, int(math.Round(got.Stability)))
		}
		if got.Due != now+int64(got.Interval)*daySeconds {
			t.Errorf("rating %d: due = %d, want %d", rating, got.Due, now+int64(got.Interval)*daySeconds)
		}
		if got.Reviews != base.Reviews+1 || got.LastReview != now || got.Lapses != 0 {
			t.Errorf("rating %d: reviews = %d lastReview = %d lapses = %d", rating, got.Reviews, got.LastReview, got.Lapses)
		}
	}
}

func TestFSRSLapseAndRecovery(t *testing.T) {
	now := int64(1_700_000_000)
	c := Card{Reviews: 6, Stability: 20, Difficulty: 5, Lapses: 1, Interval: 20, LastReview: now - 20*daySeconds}
	lapsed, err := ScheduleWith(c, RatingAgain, now, fsrsOpts(false))
	if err != nil {
		t.Fatal(err)
	}
	if lapsed.Interval != 0 || lapsed.Due != now+againDelay {
		t.Errorf("lapse: interval = %d due = %d, want 0 / %d", lapsed.Interval, lapsed.Due, now+againDelay)
	}
	if lapsed.Lapses != 2 {
		t.Errorf("lapses = %d, want 2", lapsed.Lapses)
	}
	if lapsed.Stability <= 0 || lapsed.Stability >= c.Stability {
		t.Errorf("stability = %v, want shrunk but positive", lapsed.Stability)
	}
	if lapsed.Difficulty <= c.Difficulty {
		t.Errorf("difficulty = %v, want harder than %v", lapsed.Difficulty, c.Difficulty)
	}
	recovered, err := ScheduleWith(lapsed, RatingGood, now+daySeconds, fsrsOpts(false))
	if err != nil {
		t.Fatal(err)
	}
	if recovered.Stability <= lapsed.Stability {
		t.Errorf("recovery stability = %v, want growth beyond %v", recovered.Stability, lapsed.Stability)
	}
	if recovered.Interval < 1 || recovered.Due != now+daySeconds+int64(recovered.Interval)*daySeconds {
		t.Errorf("recovery: interval = %d due = %d", recovered.Interval, recovered.Due)
	}
	if recovered.Lapses != 2 {
		t.Errorf("recovery lapses = %d, want 2", recovered.Lapses)
	}
}

func TestFSRSIntervalCap(t *testing.T) {
	now := int64(1_700_000_000)
	c := Card{Reviews: 10, Stability: 100000, Difficulty: 5, LastReview: now - daySeconds}
	got, err := ScheduleWith(c, RatingGood, now, fsrsOpts(false))
	if err != nil {
		t.Fatal(err)
	}
	if got.Interval != 36500 || got.Due != now+36500*daySeconds {
		t.Errorf("interval = %d due = %d, want cap 36500 / %d", got.Interval, got.Due, now+36500*daySeconds)
	}
}

func TestFSRSDifficultyBounds(t *testing.T) {
	now := int64(1_700_000_000)
	for _, rating := range []int{RatingAgain, RatingEasy} {
		c := Card{}
		for i := 0; i < 40; i++ {
			var err error
			c, err = ScheduleWith(c, rating, now+int64(i)*daySeconds, fsrsOpts(false))
			if err != nil {
				t.Fatal(err)
			}
			if c.Difficulty < 1 || c.Difficulty > 10 {
				t.Fatalf("rating %d step %d: difficulty = %v out of [1, 10]", rating, i, c.Difficulty)
			}
		}
	}
}

func TestBootstrapFSRS(t *testing.T) {
	t0 := int64(1_700_000_000)
	events := []HistoryEvent{
		{At: t0, Rating: RatingGood},
		{At: t0 + daySeconds, Rating: RatingGood, Reverse: true},
		{At: t0 + 3*daySeconds, Rating: RatingGood},
		{At: t0 + 10*daySeconds, Rating: RatingAgain},
		{At: t0 + 11*daySeconds, Rating: RatingGood},
		{At: t0 + 12*daySeconds, Rating: RatingEasy, Reverse: true},
	}
	// Bootstrap must match live FSRS scheduling of the same-side events.
	var c Card
	for _, e := range events {
		if e.Reverse {
			continue
		}
		var err error
		c, err = ScheduleWith(c, e.Rating, e.At, fsrsOpts(false))
		if err != nil {
			t.Fatal(err)
		}
	}
	s, d, lapses, last := BootstrapFSRS(events, false)
	if s != c.Stability || d != c.Difficulty || lapses != c.Lapses || last != c.LastReview {
		t.Errorf("bootstrap = (%v, %v, %d, %d), want live (%v, %v, %d, %d)", s, d, lapses, last, c.Stability, c.Difficulty, c.Lapses, c.LastReview)
	}
	if lapses != 1 || last != t0+11*daySeconds {
		t.Errorf("lapses = %d lastReview = %d, want 1 / %d", lapses, last, t0+11*daySeconds)
	}
	s, d, lapses, last = BootstrapFSRS(events, true)
	if s <= 0 || d < 1 || d > 10 || lapses != 0 || last != t0+12*daySeconds {
		t.Errorf("reverse bootstrap = (%v, %v, %d, %d), want only reverse events applied", s, d, lapses, last)
	}
	for _, events := range [][]HistoryEvent{nil, {{At: 5, Rating: 0}}} {
		if s, d, lapses, last := BootstrapFSRS(events, false); s != 0 || d != 0 || lapses != 0 || last != 0 {
			t.Errorf("bootstrap of %v = (%v, %v, %d, %d), want zero state", events, s, d, lapses, last)
		}
	}
}

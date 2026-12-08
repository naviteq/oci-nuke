package resources

import (
	"testing"
	"time"
)

// expectedDeletionWindow is what a Remove() must ask OCI for, written out independently of
// scheduledDeletionTime: an hour past the requested days, or an hour short of the 30-day ceiling.
func expectedDeletionWindow(days int) time.Duration {
	if days == 30 {
		return 30*24*time.Hour - time.Hour
	}
	return time.Duration(days)*24*time.Hour + time.Hour
}

func TestScheduledDeletionTime(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 5, 6, 1, 52, 0, time.UTC)
	for _, tc := range []struct {
		name            string
		days, floorDays int
		want            time.Duration
	}{
		// The case NR-1595 hit: a one-day secret window computed as exactly 24h arrived short.
		{name: "secret floor is padded past one day", days: 1, floorDays: 1, want: 25 * time.Hour},
		{name: "below the floor clamps up, then pads", days: 0, floorDays: 1, want: 25 * time.Hour},
		{name: "vault floor is padded past seven days", days: 7, floorDays: 7, want: 7*24*time.Hour + time.Hour},
		{name: "a window inside the bounds is padded", days: 14, floorDays: 7, want: 14*24*time.Hour + time.Hour},
		{name: "the ceiling is pulled in", days: 30, floorDays: 1, want: 30*24*time.Hour - time.Hour},
		{name: "above the ceiling clamps down, then pulls in", days: 45, floorDays: 7, want: 30*24*time.Hour - time.Hour},
	} {
		got := scheduledDeletionTime(now, tc.days, tc.floorDays).Sub(now)
		if got != tc.want {
			t.Errorf("%s: scheduledDeletionTime(now, %d, %d) = now + %v, want now + %v", tc.name, tc.days, tc.floorDays, got, tc.want)
		}

		floor := time.Duration(tc.floorDays) * 24 * time.Hour
		if got <= floor || got >= 30*24*time.Hour {
			t.Errorf("%s: now + %v touches OCI's bounds (%v, 720h)", tc.name, got, floor)
		}
	}
}

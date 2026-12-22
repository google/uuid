package uuid

import (
	"testing"
	"time"
)

func TestNewV6WithTime(t *testing.T) {
	testCases := map[string]string{
		"test with current date":                      time.Now().Format(time.RFC3339),                                // now
		"test with past date":                         time.Now().Add(-1 * time.Hour * 24 * 365).Format(time.RFC3339), // 1 year ago
		"test with future date":                       time.Now().Add(time.Hour * 24 * 365).Format(time.RFC3339),      // 1 year from now
		"test with different timezone":                "2021-09-01T12:00:00+04:00",
		"test with negative timezone":                 "2021-09-01T12:00:00-12:00",
		"test with future date in different timezone": "2124-09-23T12:43:30+09:00",
	}

	for testName, inputTime := range testCases {
		t.Run(testName, func(t *testing.T) {
			customTime, err := time.Parse(time.RFC3339, inputTime)
			if err != nil {
				t.Errorf("time.Parse returned unexpected error %v", err)
			}
			id, err := NewV6WithTime(&customTime)
			if err != nil {
				t.Errorf("NewV6WithTime returned unexpected error %v", err)
			}

			if id.Version() != 6 {
				t.Errorf("got %d, want version 6", id.Version())
			}
			unixTime := time.Unix(id.Time().UnixTime())
			// Compare the times in UTC format, since the input time might have different timezone,
			// and the result is always in system timezone
			if customTime.UTC().Format(time.RFC3339) != unixTime.UTC().Format(time.RFC3339) {
				t.Errorf("got %s, want %s", unixTime.Format(time.RFC3339), customTime.Format(time.RFC3339))
			}
		})
	}
}

// Times outside the int64 UnixNano range (before 1678 or after 2262) are
// still representable in a Version 6 UUID, whose 60-bit timestamp counts
// 100ns intervals since 15 Oct 1582. NewV6WithTime must encode them
// faithfully instead of silently wrapping around.
func TestNewV6WithTimeOutsideUnixNanoRange(t *testing.T) {
	for _, year := range []int{1600, 1670, 2300, 3000} {
		customTime := time.Date(year, 6, 15, 12, 0, 0, 123456700, time.UTC)
		id, err := NewV6WithTime(&customTime)
		if err != nil {
			t.Fatalf("year %d: NewV6WithTime returned unexpected error %v", year, err)
		}
		if id.Version() != 6 {
			t.Errorf("year %d: got version %d, want version 6", year, id.Version())
		}
		sec, nsec := id.Time().UnixTime()
		if got := time.Unix(sec, nsec).UTC(); !got.Equal(customTime) {
			t.Errorf("year %d: got %s, want %s", year, got.Format(time.RFC3339Nano), customTime.Format(time.RFC3339Nano))
		}
	}
}

func TestNewV6FromTimeGeneratesUniqueUUIDs(t *testing.T) {
	now := time.Now()
	ids := make([]string, 0)
	runs := 26000

	for i := 0; i < runs; i++ {
		now = now.Add(time.Nanosecond) // Without this line, we can generate only 16384 UUIDs for the same timestamp
		id, err := NewV6WithTime(&now)
		if err != nil {
			t.Errorf("NewV6WithTime returned unexpected error %v", err)
		}
		if id.Version() != 6 {
			t.Errorf("got %d, want version 6", id.Version())
		}

		// Make sure we add only unique values
		if !contains(t, ids, id.String()) {
			ids = append(ids, id.String())
		}
	}

	// Check we added all the UIDs
	if len(ids) != runs {
		t.Errorf("got %d UUIDs, want %d", len(ids), runs)
	}
}

func BenchmarkNewV6WithTime(b *testing.B) {
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			now := time.Now()
			_, err := NewV6WithTime(&now)
			if err != nil {
				b.Fatal(err)
			}
		}
	})
}

func contains(t *testing.T, arr []string, str string) bool {
	t.Helper()

	for _, a := range arr {
		if a == str {
			return true
		}
	}

	return false
}

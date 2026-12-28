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

func TestNewV6WithTimeFullTimestampRange(t *testing.T) {
	const maxTimestamp = (1 << 60) - 1
	last := time.Unix(maxTimestamp/10000000-g1582, (maxTimestamp%10000000)*100).UTC()
	first := time.Date(1582, 10, 15, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name  string
		value time.Time
	}{
		{"first", first},
		{"past", time.Date(1600, 1, 2, 3, 4, 5, 123456789, time.UTC)},
		{"before Unix epoch", time.Unix(-1, 999999999)},
		{"Unix epoch", time.Unix(0, 0)},
		{"ordinary time", time.Date(2026, 12, 28, 1, 2, 3, 123456789, time.UTC)},
		{"future", time.Date(2500, 1, 2, 3, 4, 5, 123456789, time.UTC)},
		{"last", last},
		{"last fractional nanoseconds", last.Add(99 * time.Nanosecond)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			id, err := NewV6WithTime(&tc.value)
			if err != nil {
				t.Fatal(err)
			}
			want := tc.value.Truncate(100 * time.Nanosecond)
			if got := time.Unix(id.Time().UnixTime()); !got.Equal(want) {
				t.Errorf("decoded %s, want %s", got.UTC(), want.UTC())
			}
			if id.Version() != 6 || id.Variant() != RFC4122 {
				t.Errorf("unexpected version or variant: %v", id)
			}
		})
	}
}

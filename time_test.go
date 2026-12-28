package uuid

import (
	"testing"
	"time"
)

func TestGetTime(t *testing.T) {
	now := time.Now()
	tt := map[string]struct {
		input        func() *time.Time
		expectedTime int64
	}{
		"it should return the current time": {
			input: func() *time.Time {
				return nil
			},
			expectedTime: now.Unix(),
		},
		"it should return the provided time": {
			input: func() *time.Time {
				parsed, err := time.Parse(time.RFC3339, "2024-10-15T09:32:23Z")
				if err != nil {
					t.Errorf("timeParse unexpected error: %v", err)
				}
				return &parsed
			},
			expectedTime: 1728984743,
		},
	}

	for name, tc := range tt {
		t.Run(name, func(t *testing.T) {
			result, _, err := getTime(tc.input())
			if err != nil {
				t.Errorf("getTime unexpected error: %v", err)
			}
			sec, _ := result.UnixTime()
			if sec != tc.expectedTime {
				t.Errorf("expected %v, got %v", tc.expectedTime, result)
			}
		})
	}
}

func TestGeneratedUUIDTimeRange(t *testing.T) {
	oldNow := timeNow
	oldLast, oldSeq := lasttime, clockSeq
	defer func() {
		timeNow = oldNow
		lasttime, clockSeq = oldLast, oldSeq
	}()

	for _, tc := range []struct {
		name  string
		value time.Time
	}{
		{"past", time.Date(1600, 1, 2, 3, 4, 5, 123456789, time.UTC)},
		{"before Unix epoch", time.Unix(-1, 999999999)},
		{"ordinary time", time.Date(2026, 12, 28, 1, 2, 3, 123456789, time.UTC)},
		{"future", time.Date(2500, 1, 2, 3, 4, 5, 123456789, time.UTC)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			timeNow = func() time.Time { return tc.value }
			want := tc.value.Truncate(100 * time.Nanosecond)
			for _, generator := range []struct {
				version  Version
				generate func() (UUID, error)
			}{
				{1, NewUUID},
				{6, NewV6},
			} {
				id, err := generator.generate()
				if err != nil {
					t.Fatal(err)
				}
				if id.Version() != generator.version || id.Variant() != RFC4122 {
					t.Errorf("unexpected version or variant: %v", id)
				}
				if got := time.Unix(id.Time().UnixTime()); !got.Equal(want) {
					t.Errorf("v%s decoded %s, want %s", generator.version, got.UTC(), want.UTC())
				}
			}
			const localID = 0x12345678
			id, err := NewDCESecurity(Group, localID)
			if err != nil {
				t.Fatal(err)
			}
			if id.Version() != 2 || id.Variant() != RFC4122 || id.Domain() != Group || id.ID() != localID {
				t.Errorf("unexpected DCE Security UUID: %v", id)
			}
			// DCE Security replaces the low 32 time bits with the local ID.
			const timeMask = ^Time(0xffffffff)
			wantTimestamp := Time((want.Unix()+g1582)*10000000 + int64(want.Nanosecond()/100))
			if got := id.Time() & timeMask; got != wantTimestamp&timeMask {
				t.Errorf("v2 timestamp high bits = %x, want %x", got, wantTimestamp&timeMask)
			}
		})
	}
}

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

func TestUnixTimeBeforeEpoch(t *testing.T) {
	tests := []struct {
		name      string
		t         Time
		sec, nsec int64
	}{
		{"epoch", Time(g1582ns100), 0, 0},
		{"100ns after epoch", Time(g1582ns100 + 1), 0, 100},
		{"100ns before epoch", Time(g1582ns100 - 1), -1, 999999900},
		{"1s before epoch", Time(g1582ns100 - 10000000), -1, 0},
		{"1.5s before epoch", Time(g1582ns100 - 15000000), -2, 500000000},
		{"gregorian epoch", Time(0), -12219292800, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sec, nsec := tt.t.UnixTime()
			if sec != tt.sec || nsec != tt.nsec {
				t.Errorf("UnixTime() = (%d, %d), want (%d, %d)", sec, nsec, tt.sec, tt.nsec)
			}
		})
	}
}

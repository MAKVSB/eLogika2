package utils

import (
	"testing"
	"time"
)

func TestValidateTimeRange(t *testing.T) {
	earlier := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	later := time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC)

	cases := []struct {
		name     string
		timeFrom *time.Time
		timeTo   *time.Time
		wantErr  bool
	}{
		{name: "both empty", timeFrom: nil, timeTo: nil, wantErr: false},
		{name: "only from", timeFrom: &earlier, timeTo: nil, wantErr: false},
		{name: "only to", timeFrom: nil, timeTo: &later, wantErr: false},
		{name: "sane range", timeFrom: &earlier, timeTo: &later, wantErr: false},
		{name: "same bounds", timeFrom: &earlier, timeTo: &earlier, wantErr: false},
		{name: "inverted range", timeFrom: &later, timeTo: &earlier, wantErr: true},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := ValidateTimeRange(c.timeFrom, c.timeTo)
			if c.wantErr && err == nil {
				t.Fatalf("expected error for %s", c.name)
			}
			if !c.wantErr && err != nil {
				t.Fatalf("unexpected error for %s: %+v", c.name, err)
			}
			if err != nil && err.Code != 422 {
				t.Fatalf("expected code 422, got %d", err.Code)
			}
		})
	}
}

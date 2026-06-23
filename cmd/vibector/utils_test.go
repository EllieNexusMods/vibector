package main

import (
	"testing"
	"time"
)

func TestParseSinceFrom(t *testing.T) {
	now := time.Date(2024, 6, 15, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name    string
		spec    string
		want    time.Time
		wantErr bool
	}{
		{name: "empty means no filter", spec: "", want: time.Time{}},
		{name: "whitespace means no filter", spec: "   ", want: time.Time{}},
		{name: "days", spec: "30d", want: now.AddDate(0, 0, -30)},
		{name: "weeks", spec: "4w", want: now.AddDate(0, 0, -28)},
		{name: "months", spec: "6m", want: now.AddDate(0, -6, 0)},
		{name: "years", spec: "1y", want: now.AddDate(-1, 0, 0)},
		{name: "unknown unit", spec: "6h", wantErr: true},
		{name: "no number", spec: "m", wantErr: true},
		{name: "zero not allowed", spec: "0d", wantErr: true},
		{name: "negative not allowed", spec: "-3m", wantErr: true},
		{name: "garbage", spec: "abc", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseSinceFrom(now, tt.spec)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("parseSinceFrom(%q) expected error, got none (result %v)", tt.spec, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseSinceFrom(%q) unexpected error: %v", tt.spec, err)
			}
			if !got.Equal(tt.want) {
				t.Errorf("parseSinceFrom(%q) = %v, want %v", tt.spec, got, tt.want)
			}
		})
	}
}

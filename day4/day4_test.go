package day4_test

import (
	"raidline/aoc2026/day4"
	"testing"
)

func TestExA(t *testing.T) {
	tests := []struct {
		name    string // description of this test case
		lines   []string
		want    int
		wantErr bool
	}{
		{
			name: "T1",
			lines: []string{
				"rgbrgbrgbr",
				"?rv",
				"o??v???y",
				"??bg?v??",
				"??b?????",
				"???",
			},
			want:    16,
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := day4.ExA(tt.lines)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("ExA() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("ExA() succeeded unexpectedly")
			}
			if got != tt.want {
				t.Errorf("ExA() = %v, want %v", got, tt.want)
			}
		})
	}
}

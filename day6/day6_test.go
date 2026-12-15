package day6_test

import (
	"raidline/aoc2026/day6"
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
				"7-8",
				"6-9,8",
				"1-4,6",
				"5-7,6,2",
				"9-2,4",
				"3-1",
				"8-3",
			},
			want:    6,
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := day6.ExA(tt.lines)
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

func TestExB(t *testing.T) {
	tests := []struct {
		name    string // description of this test case
		lines   []string
		want    int
		wantErr bool
	}{
		{
			name: "T1",
			lines: []string{
				"7-8",
				"6-9,8",
				"1-4,6",
				"5-7,6,2",
				"9-2,4",
				"3-1",
				"8-3",
			},
			want:    6,
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := day6.ExB(tt.lines)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("ExB() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("ExB() succeeded unexpectedly")
			}

			if got != tt.want {
				t.Errorf("ExB() = %v, want %v", got, tt.want)
			}
		})
	}
}

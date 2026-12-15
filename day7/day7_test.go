package day7_test

import (
	"raidline/aoc2026/day7"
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
			lines: []string{"A is at 10606,13707",
				"B is +17,-161 from A",
				"C is -91,+60 from D",
				"E is at 10379,13888",
				"G is +0,-0 from H",
				"SHOVEL is between F and C",
				"F is at 9960,13817",
				"D is between E and B"},
			want:    0,
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := day7.ExA(tt.lines)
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
		name    string
		lines   []string
		want    int
		wantErr bool
	}{
		{
			name: "circular dependency",
			lines: []string{
				"A is at 0,0",
				"B is +4,+6 from X",
				"X is in between A and B",
			},
			want:    0,
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := day7.ExB(tt.lines)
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

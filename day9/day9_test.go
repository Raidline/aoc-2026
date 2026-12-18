package day9_test

import (
	"raidline/aoc2026/day9"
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
				"...#..",
				"......",
				"F...F.",
				"L..7..",
				"......",
				"...#..",
			},
			want:    290521,
			wantErr: false,
		},
		{
			name: "T2",
			lines: []string{
				"F-7",
				"|#|",
				"L-J",
			},
			want:    50104,
			wantErr: false,
		},
		{
			name: "T2",
			lines: []string{
				"..........",
				".|.F..|...",
				"..|....-..",
				"...L.F-..J",
				"L...#...-.",
				".....-...|",
				"..7#L..|..",
				"|.........",
				"..||..-.-.",
				"..........",
			},
			want:    1853455,
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := day9.ExA(tt.lines)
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
		name  string
		lines []string
		want  int
	}{
		{
			name: "T1",
			lines: []string{
				"...#..",
				"......",
				"F...F.",
				"L..7..",
				"......",
				"...#..",
			},
			want: 662985,
		},
		{
			name: "T2",
			lines: []string{
				"..........",
				".|.F..|...",
				"..|....-..",
				"...L.F-..J",
				"L...#...-.",
				".....-...|",
				"..7#L..|..",
				"|.........",
				"..||..-.-.",
				"..........",
			},
			want: 2663193,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := day9.ExB(tt.lines)
			if err != nil {
				t.Fatalf("ExB() failed: %v", err)
			}
			if got != tt.want {
				t.Errorf("ExB() = %v, want %v", got, tt.want)
			}
		})
	}
}

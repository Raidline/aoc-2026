package day2_test

import (
	"raidline/aoc2026/day2"
	"testing"
)

func TestExA(t *testing.T) {
	tests := []struct {
		name    string
		lines   []string
		want    int
		wantErr bool
	}{
		{
			name:    "T1",
			lines:   []string{"obbvb"},
			want:    16,
			wantErr: false,
		}, {
			name:    "T2",
			lines:   []string{"roygbv"},
			want:    11,
			wantErr: false,
		}, {
			name:    "T3",
			lines:   []string{"vbgyor"},
			want:    30,
			wantErr: false,
		}, {
			name:    "T4",
			lines:   []string{"vvvvvv"},
			want:    35,
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := day2.ExA(tt.lines)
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
		name string // description of this test case
		// Named input parameters for target function.
		lines   []string
		want    int
		wantErr bool
	}{
		{
			name:    "T1",
			lines:   []string{"rybryb"},
			want:    32,
			wantErr: false,
		},
		{
			name:    "T2",
			lines:   []string{"vrvbvg"},
			want:    33,
			wantErr: false,
		}, {
			name:    "T3",
			lines:   []string{"groovyyoyo"},
			want:    55,
			wantErr: false,
		}, {
			name:    "T4",
			lines:   []string{"roygbvroygbvroygbv"},
			want:    103,
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := day2.ExB(tt.lines)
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

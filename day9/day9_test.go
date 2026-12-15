package day9_test

import (
	"raidline/aoc2026/day9"
	"testing"
)

func TestExA(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		lines   []string
		want    int
		wantErr bool
	}{
		// TODO: Add test cases.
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
			// TODO: update the condition below to compare got with tt.want.
			if true {
				t.Errorf("ExA() = %v, want %v", got, tt.want)
			}
		})
	}
}

package day8_test

import (
	"raidline/aoc2026/day8"
	"strings"
	"testing"
	"time"
)

const (
	hugeStart = "1000000000"
	hugeWant  = "bcaedcca"
)

func TestExB_HugeStart(t *testing.T) {
	lines := []string{
		"Seed: abcde",
		"Password start: " + hugeStart,
		"Password length: 8",
	}

	type result struct {
		got string
		err error
	}
	done := make(chan result, 1)
	go func() {
		got, err := day8.ExB(lines)
		done <- result{got, err}
	}()

	select {
	case r := <-done:
		if r.err != nil {
			t.Fatalf("ExB() failed: %v", r.err)
		}
		if r.got != hugeWant {
			t.Errorf("ExB() = %q, want %q", r.got, hugeWant)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("ExB() too slow: naive approach does not scale to a huge start position")
	}
}

func TestExA(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		lines   []string
		want    string
		wantErr bool
	}{
		{
			name: "T1",
			lines: []string{
				"Seed: abcde",
				"Password start: 60",
				"Password length: 8",
			},
			want:    "dceacbed",
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := day8.ExA(tt.lines)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("ExA() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("ExA() succeeded unexpectedly")
			}
			if !strings.EqualFold(got, tt.want) {
				t.Errorf("ExA() = %v, want %v", got, tt.want)
			}
		})
	}
}

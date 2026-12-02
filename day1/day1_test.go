package day1

import "testing"

func TestExA(t *testing.T) {
	tests := []struct {
		name    string
		lines   []string
		want    int
		wantErr bool
	}{
		{
			name:  "ex1",
			lines: []string{"57", "57", "55", "57", "76", "78", "57", "45", "43", "78", "43", "76", "43", "78", "57", "45", "57", "76", "43", "43", "76"},
			want:  186276,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := ExA(tt.lines)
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

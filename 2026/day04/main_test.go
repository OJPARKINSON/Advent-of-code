package main

import "testing"

func TestMinInstructions(t *testing.T) {
	tests := []struct {
		in   string
		want int
	}{
		{"rgbrgbrgbr", 3},
		{"?rv", 2},
		{"o??v???y", 5},
		{"??bg?v??", 4},
		{"??b?????", 1},
		{"???", 1},
	}
	for _, tt := range tests {
		if got := minInstructions(tt.in); got != tt.want {
			t.Errorf("minInstructions(%q) = %d, want %d", tt.in, got, tt.want)
		}
	}
}

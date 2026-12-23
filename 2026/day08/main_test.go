package main

import (
	"testing"
)

func BenchmarkPart1(b *testing.B) {
	tests := []struct {
		name              string // description of this test case
		rows              []string
		useStringsBuilder bool
		want              string
	}{
		{
			name:              "with strings builder",
			rows:              []string{"Seed: nhvfdcbj", "Password start: 1241", "Password length: 16"},
			useStringsBuilder: true,
			want:              "jbcdhvdfvbcdfnjb",
		},
		{
			name:              "without strings builder",
			rows:              []string{"Seed: nhvfdcbj", "Password start: 1241", "Password length: 16"},
			useStringsBuilder: false,
			want:              "jbcdhvdfvbcdfnjb",
		},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			for b.Loop() {
				got := part1(tt.rows)
				if got != tt.want {
					b.Errorf("part1() = %v, want %v", got, tt.want)
				}
			}
		})
	}
}

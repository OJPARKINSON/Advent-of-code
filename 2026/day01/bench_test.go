package main

import (
	"cmp"
	"testing"
)

func BenchmarkSortSlice(b *testing.B) {
	for b.Loop() {
		if findContainerTypes(func(i, j gizmo) int {
			return cmp.Compare(j.count, i.count)
		}) != 84238448 {
			b.Fail()
		}
	}
}

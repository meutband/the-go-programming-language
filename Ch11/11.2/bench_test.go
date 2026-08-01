package intset

import (
	"math/rand"
	"testing"
)

const max = 32000

func addRandom(set IntSet, n int) {
	for i := 0; i < n; i++ {
		set.Add(rand.Intn(max))
	}
}

func benchHas(b *testing.B, set IntSet, n int) {
	addRandom(set, n)
	for i := 0; i < b.N; i++ {
		set.Has(rand.Intn(max))
	}
}

func benchAdd(b *testing.B, set IntSet, n int) {
	for i := 0; i < b.N; i++ {
		for j := 0; j < n; j++ {
			set.Add(rand.Intn(max))
		}
	}
}

func randInts(n int) []int {
	ints := make([]int, n)
	for i := 0; i < n; i++ {
		ints[i] = rand.Intn(max)
	}
	return ints
}

func benchUnionWith(bm *testing.B, a, b IntSet, n int) {
	addRandom(a, n)
	addRandom(b, n)
	for i := 0; i < bm.N; i++ {
		a.UnionWith(&b)
	}
}

func benchString(b *testing.B, set IntSet, n int) {
	addRandom(set, n)
	for i := 0; i < b.N; i++ {
		set.String()
	}
}

func BenchmarIntSetAdd10(b *testing.B) {
	benchAdd(b, IntSet{}, 10)
}

func BenchmarIntSetAdd100(b *testing.B) {
	benchAdd(b, IntSet{}, 100)
}

func BenchmarkIntSetAdd1000(b *testing.B) {
	benchAdd(b, IntSet{}, 1000)
}

func BenchmarkIntSetHas10(b *testing.B) {
	benchHas(b, IntSet{}, 10)
}

func BenchmarIntSetHas100(b *testing.B) {
	benchHas(b, IntSet{}, 100)
}

func BenchmarkIntSetHas1000(b *testing.B) {
	benchHas(b, IntSet{}, 1000)
}

func BenchmarkIntSetString10(b *testing.B) {
	benchString(b, IntSet{}, 10)
}

func BenchmarkIntSetString100(b *testing.B) {
	benchString(b, IntSet{}, 100)
}

func BenchmarkSetString1000(b *testing.B) {
	benchString(b, IntSet{}, 1000)
}

func BenchMarkIntSetUnionWith10(b *testing.B) {
	benchUnionWith(b, IntSet{}, IntSet{}, 10)
}

func BenchMarkIntSetUnionWith100(b *testing.B) {
	benchUnionWith(b, IntSet{}, IntSet{}, 100)
}

func BenchMarkIntSetUnionWith1000(b *testing.B) {
	benchUnionWith(b, IntSet{}, IntSet{}, 1000)
}

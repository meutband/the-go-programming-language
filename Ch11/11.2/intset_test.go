package intset

import (
	"strings"
	"testing"
)

func TestIntSet_Add(t *testing.T) {

	var x IntSet
	if len(x.words) != 0 {

	}
}

func TestLenZeroInitially(t *testing.T) {
	var x IntSet
	if len(x.words) != 0 {
		t.Errorf("length of IntSet: got %d, want 0", len(x.words))
	}
}

func TestLenAfterAddingElements(t *testing.T) {
	var s IntSet
	s.Add(0)
	s.Add(2000)
	if len(s.words) != 2 {
		t.Errorf("length of IntSet: got %d, want 2", len(s.words))
	}
}

func TestHas(t *testing.T) {
	var x IntSet
	x.Add(10)
	if !x.Has(10) {
		t.Errorf("value 10 not in set")
	}
	if x.Has(100) {
		t.Errorf("value 100 in set, needed to be missing")
	}
}

func TestUnion(t *testing.T) {
	var x, y IntSet
	x.Add(10)
	x.Add(12)
	y.Add(11)
	y.Add(12)
	x.UnionWith(&y)
	if len(x.words) != 1 {
		t.Errorf("length of IntSet: got %d, want 1", len(x.words))
	}
}

func TestString(t *testing.T) {
	var x IntSet
	x.Add(1)
	x.Add(2)
	x.Add(3)
	val := x.String()
	if !strings.Contains(val, "{1 2 3}") {
		t.Errorf("set list got '%s', wanted {1 2 3}", val)
	}
}

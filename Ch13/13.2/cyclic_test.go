package cyclic

import (
	"testing"
)

type cycle struct {
	next *cycle
}

func TestCyclic(t *testing.T) {
	a, b, c := cycle{}, cycle{}, cycle{}
	d, e, f := cycle{}, cycle{}, cycle{}
	a.next = &b
	b.next = &c
	d.next = &e
	e.next = &f
	f.next = &d

	aList := a
	dList := d

	tests := []struct {
		x    interface{}
		want bool
	}{
		{1, false},
		{nil, false},
		{dList, true},
		{aList, false},
		{[]cycle{dList}, true},
		{[]cycle{aList}, false},
		{map[cycle]int{aList: 1}, false},
		{map[cycle]int{dList: 1}, true},
		{map[int]cycle{1: aList}, false},
		{map[int]cycle{1: dList}, true},
		{&dList, true},
	}
	for _, tt := range tests {
		if got := Cyclic(tt.x); got != tt.want {
			t.Errorf("Cyclic(%v) = %v, want %v", tt.x, got, tt.want)
		}
	}
}

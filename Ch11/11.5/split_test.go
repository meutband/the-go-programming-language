package split_test

import (
	"strings"
	"testing"
)

func TestSplit(t *testing.T) {

	var tsts = []struct {
		str string
		sep string
		num int
	}{
		{"a:b:c", ":", 3},
		{"a:b:c", ",", 1},
	}

	for _, ts := range tsts {
		words := strings.Split(ts.str, ts.sep)
		if got := len(words); got != ts.num {
			t.Errorf("Split(%q, %q) returned %d words, want %d",
				ts.str, ts.sep, got, ts.num)
		}
	}
}

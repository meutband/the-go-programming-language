// This test file was created as source code from the book.

package sexpr

import (
	"bytes"
	"reflect"
	"testing"
)

func TestStreamingDecode(t *testing.T) {
	var count = 5
	type Movie struct {
		Title, Subtitle string
		Year            int
		Actor           map[string]string
		Oscars          []string
		Sequel          *string
	}
	strangelove := Movie{
		Title:    "Dr. Strangelove",
		Subtitle: "How I Learned to Stop Worrying and Love the Bomb",
		Year:     1964,
		Actor: map[string]string{
			"Dr. Strangelove":            "Peter Sellers",
			"Grp. Capt. Lionel Mandrake": "Peter Sellers",
			"Pres. Merkin Muffley":       "Peter Sellers",
			"Gen. Buck Turgidson":        "George C. Scott",
			"Brig. Gen. Jack D. Ripper":  "Sterling Hayden",
			`Maj. T.J. "King" Kong`:      "Slim Pickens",
		},
		Oscars: []string{
			"Best Actor (Nomin.)",
			"Best Adapted Screenplay (Nomin.)",
			"Best Director (Nomin.)",
			"Best Picture (Nomin.)",
		},
	}

	data, err := Marshal(strangelove)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}
	t.Logf("Marshal() = %s\n", data)

	fullData := bytes.Repeat(data, count)

	dec := NewDecoder(bytes.NewReader(fullData))
	movies := make([]Movie, 0, count)
	for dec.More() {
		var m Movie
		err := dec.Decode(&m)
		if err != nil {
			t.Errorf("Decoding %s error: %s", m.Title, err)
			return
		}
		movies = append(movies, m)
	}

	want := make([]Movie, count)
	for i := range want {
		want[i] = strangelove
	}

	if !reflect.DeepEqual(want, movies) {
		t.Error("not equal")
	}
}

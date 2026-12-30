// This test file was created as source code from the book.
// This file has been altered for the Exercise

package sexpr

import (
	"encoding/json"
	"reflect"
	"testing"
)

func Test(t *testing.T) {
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

	// Encode it
	data, err := Marshal(strangelove)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}
	t.Logf("Marshal() = %s\n", data)

	// Decode it
	var movie Movie
	if err := json.Unmarshal(data, &movie); err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}
	t.Logf("Unmarshal() = %+v\n", movie)

	// Check equality.
	if !reflect.DeepEqual(movie, strangelove) {
		t.Fatal("not equal")
	}

}

func TestBool(t *testing.T) {
	tests := []struct {
		v    bool
		want string
	}{
		{true, "true"},
		{false, "false"},
	}
	for _, test := range tests {
		data, err := Marshal(test.v)
		if err != nil {
			t.Errorf("Marshal: %s", err)
		}
		if string(data) != test.want {
			t.Errorf("Marshal(%t) got %s, wanted %s", test.v, data, test.want)
		}
	}
}

func TestFloat32(t *testing.T) {
	tests := []struct {
		v    float32
		want string
	}{
		{1.0, "1.0000"},
		{0, "0.0000"},
	}
	for _, test := range tests {
		data, err := Marshal(test.v)
		if err != nil {
			t.Errorf("Marshal: %s", err)
		}
		if string(data) != test.want {
			t.Errorf("Marshal(%v) got %s, wanted %s", test.v, data, test.want)
		}
	}
}

func TestFloat64(t *testing.T) {
	tests := []struct {
		v    float64
		want string
	}{
		{1.0, "1.0000"},
		{0, "0.0000"},
	}
	for _, test := range tests {
		data, err := Marshal(test.v)
		if err != nil {
			t.Errorf("Marshal: %s", err)
		}
		if string(data) != test.want {
			t.Errorf("Marshal(%4.4f) got %s, wanted %s", test.v, data, test.want)
		}
	}
}

func TestComplex64(t *testing.T) {
	tests := []struct {
		v    complex64
		want string
	}{
		{0 + 0i, "#C(0.0000 0.0000)"},
		{3 - 2i, "#C(3.0000 -2.0000)"},
	}
	for _, test := range tests {
		data, err := Marshal(test.v)
		if err != nil {
			t.Errorf("Marshal: %s", err)
		}
		if string(data) != test.want {
			t.Errorf("Marshal(%v) got %s, wanted %s", test.v, data, test.want)
		}
	}
}

func TestComplex128(t *testing.T) {
	tests := []struct {
		v    complex128
		want string
	}{
		{0 + 0i, "#C(0.0000 0.0000)"},
		{3 - 2i, "#C(3.0000 -2.0000)"},
	}
	for _, test := range tests {
		data, err := Marshal(test.v)
		if err != nil {
			t.Errorf("Marshal: %s", err)
		}
		if string(data) != test.want {
			t.Errorf("Marshal(%v) got %s, wanted %s", test.v, data, test.want)
		}
	}
}

func TestInterface(t *testing.T) {
	type Interface interface{}
	type Wrapper struct {
		i Interface
	}
	w := Wrapper{3}
	data, err := Marshal(w)
	if err != nil {
		t.Errorf("Marshal: %s", err)
	}

	want := `{"i": {"sexpr.Interface": 3}}`
	if string(data) != want {
		t.Errorf("Marshal(%v) got %s, wanted %s", w, data, want)
	}
}

package sexpr

import (
	"reflect"
	"testing"
)

func TestUnmarshalInt(t *testing.T) {
	tests := []struct {
		input string
		out   interface{}
		want  interface{}
	}{
		{"0", new(int), 0},
		{"42", new(int), 42},
		{"1964", new(int), 1964},
		{"127", new(int8), int8(127)},
	}
	for _, test := range tests {
		if err := Unmarshal([]byte(test.input), test.out); err != nil {
			t.Errorf("Unmarshal(%q) into %T: %v", test.input, test.out, err)
			continue
		}
		got := reflect.ValueOf(test.out).Elem().Interface()
		if !reflect.DeepEqual(got, test.want) {
			t.Errorf("Unmarshal(%q) into %T = %v, want %v", test.input, test.out, got, test.want)
		}
	}
}

func TestUnmarshalFloat(t *testing.T) {
	tests := []struct {
		input string
		out   interface{}
		want  interface{}
	}{
		{"1.0000", new(float64), 1.0},
		{"3.1416", new(float64), 3.1416},
		{"2.5", new(float32), float32(2.5)},
	}
	for _, test := range tests {
		if err := Unmarshal([]byte(test.input), test.out); err != nil {
			t.Errorf("Unmarshal(%q) into %T: %v", test.input, test.out, err)
			continue
		}
		got := reflect.ValueOf(test.out).Elem().Interface()
		if !reflect.DeepEqual(got, test.want) {
			t.Errorf("Unmarshal(%q) into %T = %v, want %v", test.input, test.out, got, test.want)
		}
	}
}

func TestUnmarshalBool(t *testing.T) {
	tests := []struct {
		input string
		out   interface{}
		want  interface{}
	}{
		{"t", new(bool), true},
		{"nil", new(bool), false},
	}
	for _, test := range tests {
		if err := Unmarshal([]byte(test.input), test.out); err != nil {
			t.Errorf("Unmarshal(%q) into %T: %v", test.input, test.out, err)
			continue
		}
		got := reflect.ValueOf(test.out).Elem().Interface()
		if !reflect.DeepEqual(got, test.want) {
			t.Errorf("Unmarshal(%q) into %T = %v, want %v", test.input, test.out, got, test.want)
		}
	}
}

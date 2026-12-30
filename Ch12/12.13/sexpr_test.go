package sexpr

import (
	"reflect"
	"testing"
)

func TestMarshalFields(t *testing.T) {
	type Data struct {
		Data1 bool
		Data2 string
		Data3 bool `sexpr:"test"`
	}
	tests := []struct {
		d    Data
		want string
	}{
		{
			Data{Data1: true, Data2: "test string", Data3: false},
			"((Data1 t)\n (Data2 \"test string\")\n (test nil))",
		},
		{
			Data{Data1: false, Data2: "test 2 string", Data3: true},
			"((Data1 nil)\n (Data2 \"test 2 string\")\n (test t))",
		},
	}

	for _, tt := range tests {
		data, err := Marshal(tt.d)
		s := string(data)
		if err != nil {
			t.Errorf("Marshal(%s) error: %s", s, err)
		}
		if s != tt.want {
			t.Errorf("Marshal(%#v) got %s, wanted %s", tt.d, s, tt.want)
		}
	}
}
func TestUnMarshalFields(t *testing.T) {
	type Data struct {
		Data1 bool
		Data2 string
		Data3 bool `sexpr:"test"`
	}
	tests := []struct {
		want Data
		d    []byte
	}{
		{
			Data{Data1: true, Data2: "test string", Data3: false},
			[]byte("((Data1 t) (Data2 \"test string\") (test nil))"),
		},
		{
			Data{Data1: false, Data2: "test 2 string", Data3: true},
			[]byte("((Data1 nil) (Data2 \"test 2 string\") (test t))"),
		},
	}

	for _, tt := range tests {
		var data Data
		err := Unmarshal(tt.d, &data)
		if err != nil {
			t.Errorf("Unmarshal(%s) error: %s", tt.d, err)
		}
		if !reflect.DeepEqual(tt.want, data) {
			t.Errorf("Unmarshal(%s) got %+v, wanted %+v", tt.d, data, tt.want)
		}
	}
}

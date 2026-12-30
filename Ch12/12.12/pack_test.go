package params

import (
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"
)

func TestValidationLT(t *testing.T) {
	type unpackedLT struct {
		LT int `http:"p1" validate:"lt100"`
	}
	tests := []struct {
		req       *http.Request
		want      unpackedLT
		errSubstr string
	}{
		{
			&http.Request{Form: url.Values{"p1": []string{"120"}}},
			unpackedLT{},
			"not less than",
		},
		{
			&http.Request{Form: url.Values{"p1": []string{"80"}}},
			unpackedLT{80},
			"",
		},
	}

	for _, test := range tests {
		var got unpackedLT
		err := Unpack(test.req, &got)
		if test.errSubstr != "" && !strings.Contains(err.Error(), test.errSubstr) {
			t.Errorf("Unpack(%v), error %q doesn't contain %q",
				test.req, err, test.errSubstr)
			continue
		}
		if test.errSubstr == "" && err != nil {
			t.Errorf("Unpack(%v): %s", test.req.Form, err)
		}
		if test.errSubstr == "" && !reflect.DeepEqual(test.want, got) {
			t.Errorf("Unpack(%v), got %v, want %v", test.req.Form, got, test.want)
		}
	}
}

func TestValidationLTE(t *testing.T) {
	type unpackedLTE struct {
		LTE int `http:"p2" validate:"lte50"`
	}
	tests := []struct {
		req       *http.Request
		want      unpackedLTE
		errSubstr string
	}{
		{
			&http.Request{Form: url.Values{"p2": []string{"50"}}},
			unpackedLTE{50},
			"",
		},
		{
			&http.Request{Form: url.Values{"p2": []string{"80"}}},
			unpackedLTE{},
			"not less than or equal to",
		},
	}

	for _, test := range tests {
		var got unpackedLTE
		err := Unpack(test.req, &got)
		if test.errSubstr != "" && !strings.Contains(err.Error(), test.errSubstr) {
			t.Errorf("Unpack(%v), error %q doesn't contain %q",
				test.req, err, test.errSubstr)
		}
		if test.errSubstr == "" && err != nil {
			t.Errorf("Unpack(%v): %s", test.req.Form, err)
		}
		if test.errSubstr == "" && !reflect.DeepEqual(test.want, got) {
			t.Errorf("Unpack(%v), got %v, want %v", test.req.Form, got, test.want)
		}
	}
}

func TestValidationGT(t *testing.T) {
	type unpackedGT struct {
		GT int `http:"p3" validate:"gt75"`
	}
	tests := []struct {
		req       *http.Request
		want      unpackedGT
		errSubstr string
	}{
		{
			&http.Request{Form: url.Values{"p3": []string{"20"}}},
			unpackedGT{},
			"not greater than",
		},
		{
			&http.Request{Form: url.Values{"p3": []string{"90"}}},
			unpackedGT{90},
			"",
		},
	}

	for _, test := range tests {
		var got unpackedGT
		err := Unpack(test.req, &got)
		if test.errSubstr != "" && !strings.Contains(err.Error(), test.errSubstr) {
			t.Errorf("Unpack(%v), error %q doesn't contain %q",
				test.req, err, test.errSubstr)
		}
		if test.errSubstr == "" && err != nil {
			t.Errorf("Unpack(%v): %s", test.req.Form, err)
		}
		if test.errSubstr == "" && !reflect.DeepEqual(test.want, got) {
			t.Errorf("Unpack(%v), got %v, want %v", test.req.Form, got, test.want)
		}
	}
}

func TestValidationGTE(t *testing.T) {
	type unpackedGTE struct {
		GTE int `http:"p4" validate:"gte25"`
	}
	tests := []struct {
		req       *http.Request
		want      unpackedGTE
		errSubstr string
	}{
		{
			&http.Request{Form: url.Values{"p4": []string{"10"}}},
			unpackedGTE{},
			"not greater than or equal",
		},
		{
			&http.Request{Form: url.Values{"p4": []string{"25"}}},
			unpackedGTE{25},
			"",
		},
	}

	for _, test := range tests {
		var got unpackedGTE
		err := Unpack(test.req, &got)
		if test.errSubstr != "" && !strings.Contains(err.Error(), test.errSubstr) {
			t.Errorf("Unpack(%v), error %q doesn't contain %q",
				test.req, err, test.errSubstr)
		}
		if test.errSubstr == "" && err != nil {
			t.Errorf("Unpack(%v): %s", test.req.Form, err)
		}
		if test.errSubstr == "" && !reflect.DeepEqual(test.want, got) {
			t.Errorf("Unpack(%v), got %v, want %v", test.req.Form, got, test.want)
		}
	}
}

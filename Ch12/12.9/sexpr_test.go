package sexpr

import (
	"io"
	"reflect"
	"strings"
	"testing"
)

// tokens reads every token from input until io.EOF or an error.
func tokens(input string) ([]Token, error) {
	dec := NewDecoder(strings.NewReader(input))
	var toks []Token
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			return toks, nil
		}
		if err != nil {
			return toks, err
		}
		toks = append(toks, tok)
	}
}

// Short names keep the expected-token tables readable.
var (
	start = StartList{}
	end   = EndList{}
)

func TestDecode(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []Token
	}{
		{
			name:  "empty input",
			input: "",
			want:  nil,
		},
		{
			name:  "empty list",
			input: "()",
			want:  []Token{start, end},
		},
		{
			name:  "list of atoms",
			input: `(foo "bar" 42)`,
			want:  []Token{start, Symbol("foo"), String("bar"), Int(42), end},
		},
		{
			name:  "nested lists",
			input: "(1 (2 (3)) 4)",
			want: []Token{
				start, Int(1),
				start, Int(2),
				start, Int(3), end,
				end,
				Int(4), end,
			},
		},
		{
			name:  "whitespace and newlines",
			input: "\n  (  a\n\tb  )  \n",
			want:  []Token{start, Symbol("a"), Symbol("b"), end},
		},
		{
			name:  "nil symbol",
			input: "(Sequel nil)",
			want:  []Token{start, Symbol("Sequel"), Symbol("nil"), end},
		},
		{
			name:  "escaped quotes in string",
			input: `("Maj. T.J. \"King\" Kong")`,
			want:  []Token{start, String(`Maj. T.J. "King" Kong`), end},
		},
		{
			name: "struct with map and slice",
			input: `((Title "Dr. Strangelove")
			          (Year 1964)
			          (Actor (("Dr. Strangelove" "Peter Sellers")))
			          (Oscars ("Best Actor (Nomin.)" "Best Picture (Nomin.)")))`,
			want: []Token{
				start,
				start, Symbol("Title"), String("Dr. Strangelove"), end,
				start, Symbol("Year"), Int(1964), end,
				start, Symbol("Actor"),
				start,
				start, String("Dr. Strangelove"), String("Peter Sellers"), end,
				end,
				end,
				start, Symbol("Oscars"),
				start, String("Best Actor (Nomin.)"), String("Best Picture (Nomin.)"), end,
				end,
				end,
			},
		},
		{
			name:  "sequence of top-level values",
			input: "(a 1) (b 2)\n(c 3)",
			want: []Token{
				start, Symbol("a"), Int(1), end,
				start, Symbol("b"), Int(2), end,
				start, Symbol("c"), Int(3), end,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := tokens(test.input)
			if err != nil {
				t.Fatalf("tokens(%q): unexpected error: %v (tokens so far: %v)", test.input, err, got)
			}
			if !reflect.DeepEqual(got, test.want) {
				t.Errorf("tokens(%q)\n got: %v\nwant: %v", test.input, got, test.want)
			}
		})
	}
}

func TestDecodeErrors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"top-level atom", "42"},
		{"atom after top-level list", "(a) b"},
		{"unexpected character", "(a . b)"},
		{"unterminated string", `("abc`},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := tokens(test.input)
			if err == nil {
				t.Errorf("tokens(%q) = %v, want an error", test.input, got)
			}
		})
	}
}

// TestDecodeIncremental checks that Token can be called one step at a time,
// the way a streaming caller would use it.
func TestDecodeIncremental(t *testing.T) {
	dec := NewDecoder(strings.NewReader(`(x "y")`))
	want := []Token{start, Symbol("x"), String("y"), end}
	for i, w := range want {
		tok, err := dec.Token()
		if err != nil {
			t.Fatalf("token %d: unexpected error: %v", i, err)
		}
		if tok != w {
			t.Fatalf("token %d = %v, want %v", i, tok, w)
		}
	}
	if tok, err := dec.Token(); err != io.EOF {
		t.Errorf("after last token got (%v, %v), want io.EOF", tok, err)
	}
}

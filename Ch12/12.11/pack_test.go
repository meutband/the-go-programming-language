package params

import "testing"

func TestPack(t *testing.T) {
	type Params struct {
		Param1 string `http:"p1"`
		Param2 int    `http:"p2"`
	}

	tests := []struct {
		p    Params
		want string
	}{
		{
			Params{"test1", 1},
			"p1=test1&p2=1",
		},
		{
			Params{"test2", 2},
			"p1=test2&p2=2",
		},
	}

	for _, tt := range tests {
		data, err := Pack(&tt.p)
		s := data.RawQuery
		if err != nil {
			t.Errorf("Pack error: %s", err)
		}
		if s != tt.want {
			t.Errorf("Pack result not equal, got %s want %s", data.String(), tt.want)
		}
	}
}

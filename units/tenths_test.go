package units

import "testing"

func TestParseTenths(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    Tenths
		wantErr bool
	}{
		{"integer", "5", 50, false},
		{"zero", "0", 0, false},
		{"one decimal", "5.5", 55, false},
		{"leading zero whole", "0.5", 5, false},
		{"trailing zero fraction", "1.0", 10, false},
		{"multi-digit whole", "123", 1230, false},

		{"empty", "", 0, true},
		{"negative", "-5", 0, true},
		{"negative decimal", "-5.5", 0, true},
		{"bare dot", ".", 0, true},
		{"leading dot", ".5", 0, true},
		{"trailing dot", "5.", 0, true},
		{"two decimal places", "1.50", 0, true},
		{"non-numeric whole", "abc", 0, true},
		{"non-numeric fraction", "1.a", 0, true},
		{"untrimmed", " 5 ", 0, true},

		{"leading plus", "+5", 50, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseTenths(tt.in)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ParseTenths(%q) err = %v, wantErr %v", tt.in, err, tt.wantErr)
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("ParseTenths(%q) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}

func TestTenthsToString(t *testing.T) {
	tests := []struct {
		name string
		in   Tenths
		want string
	}{
		{"whole number drops decimal", 50, "5"},
		{"zero", 0, "0"},
		{"with fraction", 55, "5.5"},
		{"sub-unit gets leading zero", 5, "0.5"},
		{"exact ten", 10, "1"},
		{"large with fraction", 1235, "123.5"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.in.ToString(); got != tt.want {
				t.Errorf("Tenths(%d).ToString() = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestParseToStringRoundTrip(t *testing.T) {
	for v := Tenths(0); v <= 2000; v++ {
		got, err := ParseTenths(v.ToString())
		if err != nil {
			t.Fatalf("ParseTenths(%q) unexpected err: %v", v.ToString(), err)
		}
		if got != v {
			t.Errorf("round trip of %d via %q = %d", v, v.ToString(), got)
		}
	}
}

func TestFromFloat(t *testing.T) {
	tests := []struct {
		name string
		in   float64
		want Tenths
	}{
		{"exact", 1.0, 10},
		{"one decimal", 2.3, 23},
		{"rounds half up", 1.05, 11},
		{"rounds down", 0.04, 0},
		{"rounds up at half", 0.05, 1},
		{"truncated precision", 2.34, 23},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FromFloat(tt.in); got != tt.want {
				t.Errorf("FromFloat(%v) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}

func TestToStringWithUnit(t *testing.T) {
	if got := Tenths(550).ToStringWithUnit(Kcal); got != "55 kcal" {
		t.Errorf("got %q", got)
	}
	if got := Tenths(55).ToStringWithUnit(Gram); got != "5.5 g" {
		t.Errorf("got %q", got)
	}
}

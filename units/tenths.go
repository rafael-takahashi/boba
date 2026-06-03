package units

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Tenths represents a fixed-point value stored as tenths of a unit.
// Used for grams and kilocalories alike — see spec.md "Numeric storage convention".
type Tenths int

func (t Tenths) ToString() string {
	r := t % 10
	if r == 0 {
		return strconv.Itoa(int(t) / 10)
	}
	return fmt.Sprintf("%d.%d", t/10, r)
}

func (t Tenths) ToStringWithUnit(u Unit) string {
	return fmt.Sprintf("%s %s", t.ToString(), u)
}

func ParseTenths(s string) (Tenths, error) {
	if s == "" {
		return 0, fmt.Errorf("empty value")
	}
	if strings.HasPrefix(s, "-") {
		return 0, fmt.Errorf("negative not allowed: %q", s)
	}
	whole, frac, hasDot := strings.Cut(s, ".")
	w, err := strconv.Atoi(whole)
	if err != nil {
		return 0, fmt.Errorf("invalid number: %q", s)
	}
	if !hasDot {
		return Tenths(w * 10), nil
	}
	if len(frac) != 1 {
		return 0, fmt.Errorf("at most one decimal place: %q", s)
	}
	f, err := strconv.Atoi(frac)
	if err != nil {
		return 0, fmt.Errorf("invalid number: %q", s)
	}
	return Tenths(w*10 + f), nil
}

func FromFloat(v float64) Tenths { return Tenths(math.Round(v * 10)) }

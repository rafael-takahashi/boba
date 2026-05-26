package units

import "fmt"

// Tenths represents a fixed-point value stored as tenths of a unit.
// Used for grams and kilocalories alike — see spec.md "Numeric storage convention".
type Tenths int

func (t Tenths) Whole() int { return int(t) / 10 }

func (t Tenths) String(u Unit) string {
	r := t % 10
	if r == 0 {
		return fmt.Sprintf("%d %s", t/10, u)
	}
	return fmt.Sprintf("%d.%d %s", t/10, r, u)
}

func FromWhole(n int) Tenths { return Tenths(n) * 10 }

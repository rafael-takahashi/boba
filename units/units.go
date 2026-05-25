package units

import "fmt"

// Tenths represents a fixed-point value stored as tenths of a unit.
// Used for grams and kilocalories alike — see spec.md "Numeric storage convention".
type Tenths int

func (t Tenths) Whole() int     { return int(t) / 10 }
func (t Tenths) String() string { return fmt.Sprintf("%d.%d", t/10, t%10) }
func FromWhole(n int) Tenths    { return Tenths(n) * 10 }

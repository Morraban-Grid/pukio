package domain

// Money is an amount expressed in the minor currency unit (cents).
// Using integers avoids floating point rounding errors.
type Money int64

// BasisPoints expresses a percentage with two decimals: 1800 means 18.00%.
const BasisPointsScale = 10000

// Percent returns m * bp / 10000 rounded half away from zero.
func (m Money) Percent(bp int) Money {
	v := int64(m) * int64(bp)
	if v >= 0 {
		return Money((v + BasisPointsScale/2) / BasisPointsScale)
	}
	return Money((v - BasisPointsScale/2) / BasisPointsScale)
}

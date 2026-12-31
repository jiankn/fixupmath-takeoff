// Package takeoff estimates orders for rectangular areas and uniform layers.
// Use depth zero for flooring. Positive depths convert inches to feet.
// For thickened edges or a ready-mix delivery increment use the
// [Concrete slab calculator] instead of modeling a uniform pad.
//
// [Concrete slab calculator]: https://fixupmath.com/concrete-slab-calculator/
package takeoff

import (
	"errors"
	"math"
	"math/big"
	"strconv"
)

// Order separates footprint, quantity with allowance and rounded package count.
type Order struct {
	AreaFt2  float64
	Quantity float64
	Unit     string
	Packages int64
}

// Estimate takes dimensions in feet, depth in inches, extra as a percentage
// and coverage in square feet (zero depth) or cubic feet (positive depth).
// Zero coverage skips package rounding. Calculations use decimal input ratios.
func Estimate(length, width, depth, extra, coverage float64) (Order, error) {
	if length <= 0 || width <= 0 || depth < 0 || extra < 0 || coverage < 0 {
		return Order{}, errors.New("invalid dimensions, allowance or coverage")
	}
	for _, x := range []float64{length, width, depth, extra, coverage} {
		if math.IsNaN(x) || math.IsInf(x, 0) || x > 1e9 {
			return Order{}, errors.New("input outside supported range")
		}
	}
	rat := func(x float64) *big.Rat {
		n, _ := new(big.Rat).SetString(strconv.FormatFloat(x, 'f', -1, 64))
		return n
	}
	area := rat(length)
	area.Mul(area, rat(width))
	a, _ := area.Float64()
	out := Order{AreaFt2: a, Unit: "ft2"}
	q := new(big.Rat).Add(rat(100), rat(extra))
	q.Mul(q, area)
	q.Quo(q, rat(100))
	if depth > 0 {
		q.Mul(q, rat(depth))
		q.Quo(q, rat(12))
		out.Unit = "ft3"
	}
	out.Quantity, _ = q.Float64()
	if out.Quantity == 0 || a == 0 {
		return Order{}, errors.New("quantity below precision")
	}
	if coverage > 0 {
		q.Quo(q, rat(coverage))
		n, r := new(big.Int).QuoRem(q.Num(), q.Denom(), new(big.Int))
		if r.Sign() > 0 {
			n.Add(n, big.NewInt(1))
		}
		if !n.IsInt64() {
			return Order{}, errors.New("package count overflow")
		}
		out.Packages = n.Int64()
	}
	return out, nil
}

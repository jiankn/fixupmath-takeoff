package takeoff

import (
	"math"
	"testing"
)

func TestEstimate(t *testing.T) {
	for _, x := range [][6]float64{{6, 9, 6, 5, .45, 63}, {10, 10, 4, 10, .6, 62}, {14, 11, 0, 10, 21, 9}, {36, 3, 3, 0, .5, 54}, {1, 1, 0, 0, 0, 0}} {
		r, e := Estimate(x[0], x[1], x[2], x[3], x[4])
		if e != nil || r.Packages != int64(x[5]) || r.AreaFt2 != x[0]*x[1] {
			t.Fatal(r, e)
		}
	}
	for _, x := range []float64{-1, math.NaN(), math.Inf(1)} {
		if _, e := Estimate(1, 1, x, 0, 0); e == nil {
			t.Fatal(x)
		}
	}
}

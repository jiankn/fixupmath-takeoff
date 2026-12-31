# FixUpMath Takeoff v1.0.0

A dependency-free Go library and offline CSV filter. Convert rectangular footprints into area or volume and calculate how many whole packages to buy. For beams and thickened edges use the [Concrete slab calculator](https://fixupmath.com/concrete-slab-calculator/).

~~~sh
go install github.com/jiankn/fixupmath-takeoff/cmd/takeoff@v1.0.0
takeoff < docs/jobs.csv > orders.json
~~~

In PowerShell use `Get-Content docs/jobs.csv | takeoff`. Use the [field guide](https://jiankn.github.io/fixupmath-takeoff/) for ten worked examples. Input must use the header shown in [jobs.csv](docs/jobs.csv). Length and width are positive feet. Depth is inches. Use depth zero for square feet. Positive depths produce cubic feet. Extra is a percentage, and coverage is square or cubic feet per package. Use zero coverage to skip packaging. Input bounds are 0 to 1 billion, with positive length and width. Results use decimal ratios for package rounding, float64 for reporting. Independent rows cannot share leftovers. Invalid records stop the batch before output.

~~~go
import takeoff "github.com/jiankn/fixupmath-takeoff"
// Inside a function
order, err := takeoff.Estimate(6,9,6,5,0.45) // 63 packages
~~~

Run `go test ./...` and `go vet ./...`. MIT licensed. [Source](https://github.com/jiankn/fixupmath-takeoff) and [issues](https://github.com/jiankn/fixupmath-takeoff/issues).

## Interactive worksheets

These worksheets explore purchasing decisions beyond a single CSV row. The browser forms calculate locally. Open the HTML files under examples to run offline.

- [Share cartons across rooms](https://fixupmath-cartons.pages.dev/) compares pooled leftovers with individually rounded orders. Try two 100 ft² rooms at 10% extra and 21 ft² per carton.
- [Gravel loads](https://fixupmath-gravel-api.jiankn.workers.dev/) converts volume into weight and trips. The [JSON example](https://fixupmath-gravel-api.jiankn.workers.dev/estimate?v=36,3,3,100,2000) accepts length and width in feet, depth in inches, density in lb/ft³ and load limit in lb. Run the module locally with Wrangler in examples/gravel.
- [Carpet roll comparison](https://fixupmath-carpet-rolls.vercel.app/) prices both cutting directions including trim. Verify the seam layout with your installer.
- [A bedding sand example](https://fixupmath-field-notes.blogspot.com/2026/12/why-12-by-12-patio-needs-24-or-26-bags.html) explains why an order changes from 24 to 26 bags.

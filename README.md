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

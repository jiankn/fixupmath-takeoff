# Checking CSV orders before delivery

FixUpMath Takeoff 1.0.0 reads one order per line. Keep the original measurements alongside the generated JSON. Two checks catch common purchasing errors.

## Verify the bag yield

~~~csv
name,length_ft,width_ft,depth_in,extra_pct,coverage
pad,6,9,6,5,0.45
~~~

Run `takeoff < pad.csv`. Expect 54 square feet, 28.35 cubic feet with allowance, and exactly 63 packages. A 64th package suggests the spreadsheet rounded a floating-point quotient upward. Compare the package label and pallet count with the [Concrete bag calculator](https://fixupmath.com/concrete-bag-calculator/). Changing only coverage to 0.6 gives 48 units.

## Check mixed units and unusable output

A six-inch pad must have depth 6. If an upstream export stores feet, multiply that column by 12 before passing it to takeoff. Depth 0 switches units to ft2. Check the Unit property before totaling quantities.

~~~sh
set -eu
takeoff < pad.csv > staged.json
python -c 'import json; rows=json.load(open("staged.json")); assert rows and all(x["Unit"]=="ft3" for x in rows)'
~~~

A rejected row exits nonzero. Keep the last accepted forecast in a separate file until both commands succeed. Match Name against the original work order and use a unique name for each pour. Two rows can have the same name and will still be separate orders.

## Combining deliveries

Two identical 10 × 10 ft pads four inches deep with 10% extra take 62 bags each at 0.6 cubic feet. A joint order uses 122.23 bags before rounding, or 123 total. Group only identical products delivered together. To retain precision, combine the dimensions before package rounding.

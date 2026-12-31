package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	takeoff "github.com/jiankn/fixupmath-takeoff"
	"io"
	"os"
	"strconv"
	"strings"
)

type item struct {
	Name string
	takeoff.Order
}

func run(in io.Reader, out io.Writer) error {
	r := csv.NewReader(in)
	r.FieldsPerRecord = 6
	h, e := r.Read()
	if e != nil || strings.Join(h, ",") != "name,length_ft,width_ft,depth_in,extra_pct,coverage" {
		return fmt.Errorf("expected name,length_ft,width_ft,depth_in,extra_pct,coverage")
	}
	rows := []item{}
	for i := 2; ; i++ {
		v, e := r.Read()
		if e == io.EOF {
			break
		}
		if e != nil {
			return e
		}
		if strings.TrimSpace(v[0]) == "" {
			return fmt.Errorf("missing name at record %d", i)
		}
		var x [5]float64
		for j, t := range v[1:] {
			x[j], e = strconv.ParseFloat(strings.TrimSpace(t), 64)
			if e != nil {
				return fmt.Errorf("record %d, %s: invalid number", i, h[j+1])
			}
		}
		result, e := takeoff.Estimate(x[0], x[1], x[2], x[3], x[4])
		if e != nil {
			return fmt.Errorf("record %d: %w", i, e)
		}
		rows = append(rows, item{v[0], result})
	}
	return json.NewEncoder(out).Encode(rows)
}
func main() {
	if e := run(os.Stdin, os.Stdout); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}

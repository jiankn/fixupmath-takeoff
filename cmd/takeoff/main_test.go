package main

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestRecipes(t *testing.T) {
	raw, e := os.ReadFile("../../docs/jobs.csv")
	if e != nil {
		t.Fatal(e)
	}
	var b bytes.Buffer
	if e = run(bytes.NewReader(raw), &b); e != nil {
		t.Fatal(e)
	}
	var rows []item
	if json.Unmarshal(b.Bytes(), &rows) != nil || len(rows) != 10 {
		t.Fatal(b.String())
	}
	for i, n := range []int64{62, 63, 54, 4, 13, 26, 26, 0, 9, 13} {
		if rows[i].Packages != n {
			t.Fatal(rows[i])
		}
	}
	b.Reset()
	if run(strings.NewReader(string(raw)+"bad,1,2,-1,0,1\n"), &b) == nil || b.Len() != 0 {
		t.Fatal("partial output")
	}
}

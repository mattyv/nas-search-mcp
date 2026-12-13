package hunch

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/mattyv/nas-search-mcp/internal/memoryapi"
)

func sample(t *testing.T) memoryapi.HunchResult {
	t.Helper()
	read := func(name string) []byte {
		b, err := os.ReadFile("testdata/" + name + ".json")
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	return memoryapi.HunchResult{Items: []memoryapi.HunchItem{
		{Key: "failure/state", Version: 7, Data: read("example")},
		{Key: "failure/actions", Version: 4, Data: read("design")},
	}}
}

func TestInvestigate(t *testing.T) {
	in := sample(t)
	out, err := Investigate(in)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Items) != 0 {
		t.Fatal("should return decisions without input matrices")
	}
	var doc struct {
		Inputs map[string]int
		Result struct {
			ActNow, RecommendedTest               string
			ExpectedLoss, PerfectInformationValue float64
			Tests                                 []struct {
				Test                 string
				Bits, YesProbability float64
				Robust, Central      struct {
					Net         float64
					IfYes, IfNo string
				}
			}
		}
	}
	if err := json.Unmarshal(out.Plan, &doc); err != nil {
		t.Fatal(err)
	}
	r := doc.Result
	if doc.Inputs["failure/state"] != 7 || doc.Inputs["failure/actions"] != 4 || r.ActNow != "local triage" || r.RecommendedTest != "Vendor probe fails" || r.ExpectedLoss != 11 || r.PerfectInformationValue != 10 || len(r.Tests) != 2 {
		t.Fatalf("unexpected plan: %s", out.Plan)
	}
	vendor, cache := r.Tests[0], r.Tests[1]
	if vendor.Test != r.RecommendedTest || vendor.Central.Net != 6.74 || vendor.Robust.Net != 4.225 || vendor.Robust.IfYes != "vendor escalation" || vendor.Robust.IfNo != "local triage" || vendor.YesProbability != .132 || cache.Bits <= vendor.Bits || cache.Central.Net != -1 {
		t.Fatalf("unexpected tests: %s", out.Plan)
	}
}

func TestInvestigateMalformed(t *testing.T) {
	for _, tc := range []struct {
		index    int
		from, to string
	}{
		{0, "open", "closed"}, {0, "0.45", "0.40"}, {0, "0.45", "null"}, {0, "runner", "cache"},
		{1, "0.95,0.99,1", "0.95,0.94,1"}, {1, "0.95,0.99,1", "0.95,0.99"},
		{1, "0.95,0.99,1", "0.99001,0.99,1"},
		{1, "0.95,0.99,1", "0.95,null,1"}, {1, "other", "extra"}, {1, "100", "1000001"},
		{1, `"cost":1`, `"cost":-1`}, {1, `"cost":1`, `"other":1`},
	} {
		r := sample(t)
		v := &r.Items[tc.index].Data
		*v = []byte(strings.Replace(string(*v), tc.from, tc.to, 1))
		if _, err := Investigate(r); !errors.Is(err, memoryapi.ErrInvalid) {
			t.Errorf("%+v got %v", tc, err)
		}
	}
}

func TestNoBenefitAtLargeLoss(t *testing.T) {
	in := sample(t)
	in.Items[1].Data = []byte(`{"loss":{"wait":{"cache":1000000,"runner":1000000,"vendor":1000000,"other":1000000}},"tests":{"costly":{"cost":1000000,"yes":{"cache":[0,1,1],"runner":[0,1,1],"vendor":[0,1,1],"other":[0,1,1]}}}}`)
	out, err := Investigate(in)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"net":-1000000`, `"recommendedTest":null`, `"bits":0`} {
		if !strings.Contains(string(out.Plan), want) {
			t.Errorf("missing %s in %s", want, out.Plan)
		}
	}
}

// Rounding the three thirds leaves a total of 9999 basis points. Equal
// losses must stay unchanged and the zero-cost test must not win a tie.
func TestNormalizeAndBreakTies(t *testing.T) {
	r := sample(t)
	r.Items[0].Data = []byte(`{"status":"open","hypotheses":[
 {"id":"a","status":"active","posterior":0.333333333},
 {"id":"b","status":"active","posterior":0.333333333},
 {"id":"other","status":"active","posterior":0.333333334},
 {"id":"old","status":"demoted","posterior":1}
 ]}`)
	r.Items[1].Data = []byte(`{
 "loss":{"z":{"a":10,"b":10,"other":10},"a":{"a":10,"b":10,"other":10}},
 "tests":{"check":{"cost":0,"yes":{"a":[0,1,1],"b":[1,1,1],"other":[0,0,0]}}}
 }`)
	out, err := Investigate(r)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Result struct {
			ActNow          string
			RecommendedTest *string
			ExpectedLoss    float64
			Tests           []score
		}
	}
	if err := json.Unmarshal(out.Plan, &doc); err != nil {
		t.Fatal(err)
	}
	p := doc.Result
	if p.ExpectedLoss != 10 || p.ActNow != "a" || p.RecommendedTest != nil || len(p.Tests) != 1 || p.Tests[0].Robust != (decision{IfYes: "a", IfNo: "a"}) {
		t.Fatal(string(out.Plan))
	}
}

func TestPlannerFieldErrors(t *testing.T) {
	for _, tc := range []struct {
		index    int
		from, to string
		want     []string
	}{
		{0, `"posterior":0.45`, `"weight":0.45`, []string{"snapshot.hypotheses[0].posterior", "weight"}},
		{0, `"status":"active",`, "", []string{"snapshot.hypotheses[0].status"}},
		{0, "0.40", `"unknown"`, []string{"snapshot.hypotheses[1].posterior"}},
		{0, `"hypotheses":`, `"hypotheses":{},"wrong":`, []string{"snapshot.hypotheses", "array"}},
		{0, "runner", "cache", []string{"snapshot.hypotheses[1].id", "duplicate"}},
		{0, "0.40", "0.35", []string{"snapshot.hypotheses", "sum"}},
		{1, `"loss":`, `"loss":[],"wrong":`, []string{"design.loss", "object", "array"}},
		{1, `"tests":`, `"tests":[],"wrong":`, []string{"design.tests", "object", "array"}},
		{1, `"vendor":100,`, "", []string{`design.loss["local triage"]["vendor"]`}},
		{1, `"vendor":100`, `"vendor":"100"`, []string{`design.loss["local triage"]["vendor"]`}},
		{1, `"cost":1`, `"cost":null`, []string{`design.tests["Cache replay fails"].cost`}},
		{1, `"yes":`, `"yes":[],"wrong":`, []string{`design.tests["Cache replay fails"].yes`, "object"}},
		{1, "[0.95,0.99,1]", "0.95", []string{`design.tests["Cache replay fails"].yes["cache"]`, "[low, central, high]"}},
		{1, "0.95,0.99,1", "0.95,null,1", []string{`design.tests["Cache replay fails"].yes["cache"][1]`}},
	} {
		in := sample(t)
		data := &in.Items[tc.index].Data
		*data = []byte(strings.Replace(string(*data), tc.from, tc.to, 1))
		_, err := Investigate(in)
		for _, want := range tc.want {
			if !errors.Is(err, memoryapi.ErrInvalid) || !strings.Contains(err.Error(), want) {
				t.Errorf("replace %q with %q: expected %q, got %v", tc.from, tc.to, want, err)
			}
		}
	}
}

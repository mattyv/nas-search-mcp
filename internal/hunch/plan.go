// Package hunch adapts two stored JSON components to the verified decision rules.
// Planning is read-only. It never runs a test or records an imagined observation.
package hunch

import (
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"slices"

	"github.com/mattyv/nas-search-mcp/internal/memoryapi"
	"github.com/mattyv/nas-search-mcp/internal/policy"
)

// On the 64-bit NAS, even the largest sum fits in int. The sum of rounded
// weights is at most 10004. A weighted test cost plus risk is bounded by
// 2 * 10004 * 10000 * 1000000000, well below MaxInt64.
const (
	probability = 10_000
	units       = 1_000
	maxCost     = 1_000_000
)

type object = map[string]any

type action struct {
	name string
	loss []int
}

type model struct {
	ids     []string
	weights []int
	total   int
	actions []action
}

func invalid(msg string) error { return fmt.Errorf("%w: %s", memoryapi.ErrInvalid, msg) }

// All losses hereafter share one denominator, including act-now policies.
func (m *model) value(n int) float64 { return float64(n) / float64(m.total*probability*units) }

func (m *model) baseline() (string, int, int) {
	risks := make([]int, len(m.actions))
	perfect := 0
	column := make([]int, len(m.actions))
	for h, w := range m.weights {
		for i, a := range m.actions {
			column[i] = w * a.loss[h] * probability
			risks[i] += column[i]
		}
		perfect += column[policy.HunchBest(column)]
	}
	i := policy.HunchBest(risks)
	return m.actions[i].name, risks[i], risks[i] - perfect
}

type decision struct {
	Net   float64 `json:"net"`
	IfYes string  `json:"ifYes"`
	IfNo  string  `json:"ifNo"`
}

type score struct {
	Test    string   `json:"test"`
	Cost    float64  `json:"cost"`
	Yes     float64  `json:"yesProbability"`
	Bits    float64  `json:"bits"`
	Central decision `json:"central"`
	Robust  decision `json:"robust"`
}

func entropy(p float64) float64 {
	if p == 0 || p == 1 {
		return 0
	}
	return -p*math.Log2(p) - (1-p)*math.Log2(1-p)
}

func (m *model) evaluate(name string, raw any, now string, base int) (score, int, error) {
	var s score
	path := fmt.Sprintf("design.tests[%q]", name)
	e, ok := raw.(object)
	if !ok {
		return s, 0, invalid(path + ": expected an object with cost and yes")
	}
	cost, err := milli(path+".cost", e["cost"])
	if err != nil {
		return s, 0, err
	}
	forecasts, err := m.row(path+".yes", e["yes"])
	if err != nil {
		return s, 0, err
	}
	s.Test = name
	s.Cost = float64(cost) / units
	bounds := make([][3]int, len(m.ids))
	yes := 0
	conditional := 0.0
	for h, id := range m.ids {
		field := fmt.Sprintf("%s.yes[%q]", path, id)
		row, _ := forecasts[id].([]any)
		if len(row) != 3 {
			return s, 0, invalid(field + ": expected an array [low, central, high]")
		}
		var values [3]float64
		for i, v := range row {
			x, ok := v.(float64)
			if !ok || x < 0 || x > 1 {
				return s, 0, invalid(fmt.Sprintf("%s[%d]: expected a probability from 0 to 1", field, i))
			}
			values[i] = x
			bounds[h][i] = int(math.Round(x * probability))
		}
		// Check the original ordering too. Rounding can mask an inverted interval.
		q := bounds[h]
		if !slices.IsSorted(values[:]) || !policy.HunchBounds(q[0], q[1], q[2]) {
			return s, 0, invalid(field + ": require low <= central <= high")
		}
		yes += m.weights[h] * q[1]
		conditional += float64(m.weights[h]) * entropy(float64(q[1])/probability)
	}
	s.Yes = float64(yes) / float64(m.total*probability)
	s.Bits = math.Max(0, entropy(s.Yes)-conditional/float64(m.total))
	// Lead with the best constant action so it wins ties. Evaluate every
	// outcome pair in sorted order, without conditioning on a forecast.
	best := func(worst bool) (decision, int) {
		risks := []int{base}
		pairs := []decision{{IfYes: now, IfNo: now}}
		for _, y := range m.actions {
			for _, n := range m.actions {
				risk := 0
				for h, q := range bounds {
					risk += m.weights[h] * policy.HunchRisk(y.loss[h], n.loss[h], q[0], q[1], q[2], worst)
				}
				risks = append(risks, risk)
				pairs = append(pairs, decision{IfYes: y.name, IfNo: n.name})
			}
		}
		i := policy.HunchBest(risks)
		net := base - risks[i] - cost*m.total*probability
		pairs[i].Net = m.value(net)
		return pairs[i], net
	}
	s.Central, _ = best(false)
	var net int
	s.Robust, net = best(true)
	return s, net, nil
}

// Investigate consumes the fresh snapshot and design read together by the
// memory store. The response identifies both versions without echoing data.
func Investigate(in memoryapi.HunchResult) (memoryapi.HunchResult, error) {
	var out memoryapi.HunchResult
	if len(in.Items) != 2 {
		return out, invalid("expected a Hunch snapshot and test design")
	}
	var m model
	if err := m.loadSnapshot(in.Items[0].Data); err != nil {
		return out, err
	}
	experiments, err := m.loadDesign(in.Items[1].Data)
	if err != nil {
		return out, err
	}
	action, base, ceiling := m.baseline()
	var tests, ranked []score
	var costs []int
	for _, name := range slices.Sorted(maps.Keys(experiments)) {
		t, net, err := m.evaluate(name, experiments[name], action, base)
		if err != nil {
			return out, err
		}
		tests = append(tests, t)
		costs = append(costs, -net)
	}
	var recommendation *string
	winner := policy.HunchBest(costs)
	if policy.HunchWorth(-costs[winner]) {
		name := tests[winner].Test
		recommendation = &name
	}
	for len(tests) > 0 {
		i := policy.HunchBest(costs)
		ranked = append(ranked, tests[i])
		tests = slices.Delete(tests, i, i+1)
		costs = slices.Delete(costs, i, i+1)
	}
	a, b := in.Items[0], in.Items[1]
	out.Plan, err = json.Marshal(map[string]any{
		"inputs": map[string]int{a.Key: a.Version, b.Key: b.Version},
		"result": map[string]any{
			"actNow": action, "expectedLoss": m.value(base), "perfectInformationValue": m.value(ceiling),
			"recommendedTest": recommendation, "tests": ranked,
		},
	})
	return out, err
}

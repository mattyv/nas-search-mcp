// Package hunch adapts two stored JSON components to the verified decision rules.
// Planning is read-only. It never runs a test or records an imagined observation.
package hunch

import (
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"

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

type snapshot struct {
	Status     string
	Hypotheses []struct {
		ID, Status string
		Posterior  *float64
	}
}

type experiment struct {
	Cost *float64
	Yes  map[string][]*float64
}

type design struct {
	Loss  map[string]map[string]*float64
	Tests map[string]experiment
}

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

func validName(s string) bool { return len(s) <= 160 && strings.TrimSpace(s) != "" }

func milli(v *float64) (int, error) {
	if v == nil || *v < 0 || *v > maxCost {
		return 0, invalid("costs and losses must be numbers from 0 to 1000000")
	}
	return int(math.Round(*v * units)), nil
}

func (m *model) load(s snapshot, d design) error {
	if !policy.HunchOpen(s.Status) {
		return invalid("use an open Hunch snapshot")
	}
	var sum float64
	for _, h := range s.Hypotheses {
		if !policy.HunchActive(h.Status) {
			continue
		}
		if len(m.ids) >= 8 || !validName(h.ID) || slices.Contains(m.ids, h.ID) || h.Posterior == nil || *h.Posterior < 0 || *h.Posterior > 1 {
			return invalid("use at most 8 unique active IDs with probabilities")
		}
		sum += *h.Posterior
		m.ids = append(m.ids, h.ID)
		w := int(math.Round(*h.Posterior * probability))
		m.weights = append(m.weights, w)
		m.total += w
	}
	if len(m.ids) < 2 || !slices.Contains(m.ids, "other") || math.Abs(sum-1) > 1e-8 {
		return invalid("include other and at least one active alternative with probabilities summing to one")
	}
	if len(d.Loss) < 1 || len(d.Loss) > 12 || len(d.Tests) < 1 || len(d.Tests) > 12 {
		return invalid("provide 1 to 12 actions and 1 to 12 tests")
	}
	for _, name := range slices.Sorted(maps.Keys(d.Loss)) {
		row := d.Loss[name]
		if !validName(name) || len(row) != len(m.ids) {
			return invalid("supply each named action's loss for every active ID")
		}
		a := action{name: name}
		for _, id := range m.ids {
			v, err := milli(row[id])
			if err != nil {
				return err
			}
			a.loss = append(a.loss, v)
		}
		m.actions = append(m.actions, a)
	}
	return nil
}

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

func (m *model) evaluate(name string, e experiment, now string, base int) (score, int, error) {
	var s score
	cost, err := milli(e.Cost)
	if err != nil {
		return s, 0, err
	}
	if !validName(name) || len(e.Yes) != len(m.ids) {
		return s, 0, invalid("provide yes forecasts for every active ID")
	}
	s.Test = name
	s.Cost = float64(cost) / units
	bounds := make([][3]int, len(m.ids))
	yes := 0
	conditional := 0.0
	for h, id := range m.ids {
		row := e.Yes[id]
		if len(row) != 3 {
			return s, 0, invalid("each forecast needs [low, central, high]")
		}
		for _, v := range row {
			if v == nil || *v < 0 || *v > 1 {
				return s, 0, invalid("forecast probabilities must lie in [0,1]")
			}
		}
		// Validate the original wire ordering before quantization can
		// collapse an inverted interval to a single point.
		if !slices.IsSorted([]float64{*row[0], *row[1], *row[2]}) {
			return s, 0, invalid("use ordered forecast bounds")
		}
		for i, v := range row {
			bounds[h][i] = int(math.Round(*v * probability))
		}
		q := bounds[h]
		if !policy.HunchBounds(q[0], q[1], q[2]) {
			return s, 0, invalid("use ordered forecast bounds")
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
	var s snapshot
	var d design
	if len(in.Items) != 2 || json.Unmarshal(in.Items[0].Data, &s) != nil || json.Unmarshal(in.Items[1].Data, &d) != nil {
		return out, invalid("expected a Hunch snapshot and test design")
	}
	var m model
	if err := m.load(s, d); err != nil {
		return out, err
	}
	action, base, ceiling := m.baseline()
	var tests, ranked []score
	var costs []int
	for _, name := range slices.Sorted(maps.Keys(d.Tests)) {
		t, net, err := m.evaluate(name, d.Tests[name], action, base)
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
	var err error
	out.Plan, err = json.Marshal(map[string]any{
		"inputs": map[string]int{a.Key: a.Version, b.Key: b.Version},
		"result": map[string]any{
			"actNow": action, "expectedLoss": m.value(base), "perfectInformationValue": m.value(ceiling),
			"recommendedTest": recommendation, "tests": ranked,
		},
	})
	return out, err
}

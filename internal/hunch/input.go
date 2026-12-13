package hunch

import (
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/mattyv/nas-search-mcp/internal/policy"
)

func validName(s string) bool { return len(s) <= 160 && strings.TrimSpace(s) != "" }

func milli(path string, raw any) (int, error) {
	v, ok := raw.(float64)
	if !ok || v < 0 || v > maxCost {
		return 0, invalid(path + ": expected a number from 0 to 1000000")
	}
	return int(math.Round(v * units)), nil
}

// Keep the JSON paths when decoding so an assistant can repair a single
// input without retrieving or repeating the entire planner design.
func (m *model) loadSnapshot(raw json.RawMessage) error {
	var s object
	if json.Unmarshal(raw, &s) != nil || s == nil {
		return invalid("snapshot: expected a JSON object with status and hypotheses")
	}
	status, _ := s["status"].(string)
	if !policy.HunchOpen(status) {
		return invalid(`snapshot.status: expected "open"`)
	}
	hs, ok := s["hypotheses"].([]any)
	if !ok {
		return invalid("snapshot.hypotheses: expected an array of objects with id, status and posterior")
	}
	var sum float64
	for i, item := range hs {
		path := fmt.Sprintf("snapshot.hypotheses[%d]", i)
		h, ok := item.(object)
		if !ok {
			return invalid(path + ": expected an object with id, status and posterior")
		}
		status, _ := h["status"].(string)
		if status == "" {
			return invalid(path + `.status: use "active" to include this hypothesis`)
		}
		if !policy.HunchActive(status) {
			continue
		}
		if len(m.ids) >= 8 {
			return invalid(path + ": at most 8 active hypotheses allowed")
		}
		id, _ := h["id"].(string)
		if !validName(id) {
			return invalid(path + ".id: expected a nonempty string up to 160 bytes")
		}
		if slices.Contains(m.ids, id) {
			return invalid(path + ".id: duplicate active hypothesis ID")
		}
		p, ok := h["posterior"].(float64)
		if !ok || p < 0 || p > 1 {
			if _, hasWeight := h["weight"]; hasWeight {
				return invalid(path + `.posterior: use "posterior" for the probability, "weight" is ignored`)
			}
			return invalid(path + ".posterior: expected a probability from 0 to 1")
		}
		sum += p
		m.ids = append(m.ids, id)
		w := int(math.Round(p * probability))
		m.weights = append(m.weights, w)
		m.total += w
	}
	if len(m.ids) < 2 || !slices.Contains(m.ids, "other") {
		return invalid(`snapshot.hypotheses: include active "other" and at least one active alternative`)
	}
	if math.Abs(sum-1) > 1e-8 {
		return invalid(fmt.Sprintf("snapshot.hypotheses: active posterior values must sum to 1 (got %.12g)", sum))
	}
	return nil
}

func named(path string, raw any) (object, error) {
	v, ok := raw.(object)
	if !ok {
		return nil, invalid(path + ": expected an object keyed by name, arrays are unsupported")
	}
	if len(v) < 1 || len(v) > 12 {
		return nil, invalid(path + ": provide 1 to 12 entries")
	}
	for name := range v {
		if !validName(name) {
			return nil, invalid(path + ": use nonempty names up to 160 bytes")
		}
	}
	return v, nil
}

func (m *model) row(path string, raw any) (object, error) {
	v, ok := raw.(object)
	if !ok {
		return nil, invalid(path + ": expected an object keyed by active hypothesis ID")
	}
	for _, id := range m.ids {
		if _, ok := v[id]; !ok {
			return nil, invalid(fmt.Sprintf("%s[%q]: missing active hypothesis", path, id))
		}
	}
	for _, id := range slices.Sorted(maps.Keys(v)) {
		if !slices.Contains(m.ids, id) {
			return nil, invalid(fmt.Sprintf("%s[%.160q]: unknown or inactive hypothesis", path, id))
		}
	}
	return v, nil
}

func (m *model) loadDesign(raw json.RawMessage) (object, error) {
	var d object
	if json.Unmarshal(raw, &d) != nil || d == nil {
		return nil, invalid("design: expected a JSON object with loss and tests")
	}
	losses, err := named("design.loss", d["loss"])
	if err != nil {
		return nil, err
	}
	for _, name := range slices.Sorted(maps.Keys(losses)) {
		path := fmt.Sprintf("design.loss[%q]", name)
		row, err := m.row(path, losses[name])
		if err != nil {
			return nil, err
		}
		a := action{name: name}
		for _, id := range m.ids {
			v, err := milli(fmt.Sprintf("%s[%q]", path, id), row[id])
			if err != nil {
				return nil, err
			}
			a.loss = append(a.loss, v)
		}
		m.actions = append(m.actions, a)
	}
	return named("design.tests", d["tests"])
}

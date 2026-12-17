package main

import (
	"fmt"
	"sort"
)

// GuideRequest is the practical question: what type, which signs, who crosses, what weather.
type GuideRequest struct {
	BridgeType string   `json:"bridge_type"` // suspension|arch|beam|cable-stayed|truss
	Signs      []string `json:"signs"`
	Crossing   string   `json:"crossing"` // pedestrian|vehicle|heavy
	Weather    string   `json:"weather"`  // calm|wind|rain|flood|ice
}

type TypeGuide struct {
	Type           string   `json:"type"`
	IntervalMonths int      `json:"interval_months"`
	Checks         []string `json:"checks"`
}

type GuideResult struct {
	Agent      string      `json:"agent"`
	Date       string      `json:"date"`
	BridgeType string      `json:"bridge_type"`
	Signs      []string    `json:"signs"`
	RiskScore  int         `json:"risk_score"`
	Decision   string      `json:"decision"` // proceed|caution|avoid
	Guides     []TypeGuide `json:"guides"`
}

// SignWeights: illustrative practical weights (0-100 scale).
var SignWeights = map[string]int{
	"sagging": 40, "exposed_rebar": 35, "flooding": 30, "cracks": 25,
	"loose_railing": 20, "ice": 20, "rust_stains": 15, "cracked_asphalt": 10,
}

var weatherWeights = map[string]int{"calm": 0, "rain": 5, "wind": 10, "ice": 15, "flood": 25}
var crossingWeights = map[string]int{"pedestrian": 0, "vehicle": 5, "heavy": 15}

// Guides returns preventive-maintenance guidance per bridge type.
func Guides() []TypeGuide {
	return []TypeGuide{
		{"suspension", 6, []string{"cables", "towers", "deck", "paint"}},
		{"arch", 12, []string{"arch_ribs", "masonry", "scour", "vegetation"}},
		{"beam", 12, []string{"beams", "bearings2", "guardrails", "lighting"}},
		{"cable-stayed", 6, []string{"cables", "towers", "dampers", "deck"}},
		{"truss", 6, []string{"truss_nodes", "bolts", "corrosion", "walkway"}},
	}
}

func DemoRequest() GuideRequest {
	return GuideRequest{BridgeType: "cable-stayed", Signs: []string{"rust_stains", "cracked_asphalt"},
		Crossing: "vehicle", Weather: "wind"}
}

// DecisionFor classifies a risk score.
func DecisionFor(score int) string {
	switch {
	case score >= 60:
		return "avoid"
	case score >= 25:
		return "caution"
	default:
		return "proceed"
	}
}

func Guide(req GuideRequest) (GuideResult, error) {
	known := false
	for _, g := range Guides() {
		if g.Type == req.BridgeType {
			known = true
		}
	}
	if !known {
		return GuideResult{}, fmt.Errorf("unknown bridge_type %q", req.BridgeType)
	}
	wx, ok := weatherWeights[req.Weather]
	if !ok {
		return GuideResult{}, fmt.Errorf("unknown weather %q", req.Weather)
	}
	cx, ok := crossingWeights[req.Crossing]
	if !ok {
		return GuideResult{}, fmt.Errorf("unknown crossing %q", req.Crossing)
	}
	score := wx + cx
	signs := append([]string{}, req.Signs...)
	for _, s := range signs {
		w, ok := SignWeights[s]
		if !ok {
			return GuideResult{}, fmt.Errorf("unknown sign %q", s)
		}
		score += w
	}
	if score > 100 {
		score = 100
	}
	sort.Strings(signs)
	if signs == nil {
		signs = []string{}
	}
	return GuideResult{Agent: "ara1076", Date: "2026-12-17", BridgeType: req.BridgeType,
		Signs: signs, RiskScore: score, Decision: DecisionFor(score), Guides: Guides()}, nil
}

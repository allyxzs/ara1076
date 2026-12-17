package main

import (
	"os"
	"strings"
	"testing"
)

func TestDemoGuide(t *testing.T) {
	res, err := Guide(DemoRequest())
	if err != nil {
		t.Fatal(err)
	}
	if res.RiskScore != 40 || res.Decision != "caution" {
		t.Fatalf("score=%d decision=%s", res.RiskScore, res.Decision)
	}
	if len(res.Guides) != 5 {
		t.Fatalf("guides=%d", len(res.Guides))
	}
}

func TestDecisions(t *testing.T) {
	if DecisionFor(0) != "proceed" || DecisionFor(24) != "proceed" {
		t.Fatal("proceed band")
	}
	if DecisionFor(25) != "caution" || DecisionFor(59) != "caution" {
		t.Fatal("caution band")
	}
	if DecisionFor(60) != "avoid" || DecisionFor(100) != "avoid" {
		t.Fatal("avoid band")
	}
	res, err := Guide(GuideRequest{BridgeType: "beam", Signs: []string{"sagging", "flooding"},
		Crossing: "heavy", Weather: "flood"})
	if err != nil || res.Decision != "avoid" || res.RiskScore != 100 {
		t.Fatalf("res=%+v err=%v", res, err)
	}
}

func TestGuideErrors(t *testing.T) {
	for _, req := range []GuideRequest{
		{BridgeType: "rope", Crossing: "vehicle", Weather: "calm"},
		{BridgeType: "beam", Crossing: "vehicle", Weather: "storm"},
		{BridgeType: "beam", Crossing: "train", Weather: "calm"},
		{BridgeType: "beam", Signs: []string{"ghosts"}, Crossing: "vehicle", Weather: "calm"},
	} {
		if _, err := Guide(req); err == nil {
			t.Fatalf("expected error for %+v", req)
		}
	}
}

func TestChartDeterministic(t *testing.T) {
	if ChartSVG() != ChartSVG() || !strings.Contains(ChartSVG(), "sagging") {
		t.Fatal("chart not deterministic")
	}
}

func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{`"en":{`, `"pt":{`, `"es":{`, "localStorage", "ara1076-lang",
		`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`} {
		if !strings.Contains(pageHTML, needle) {
			t.Fatalf("page missing %s", needle)
		}
	}
	for _, key := range []string{"title", "subtitle", "decision", "bytype", "analyze", "limits", "cables"} {
		if n := strings.Count(pageHTML, `"`+key+`":"`); n != 3 {
			t.Fatalf("key %s count %d", key, n)
		}
	}
}

func TestReadmesTrilingual(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, link := range []string{"README.pt-BR.md", "README.es.md", "assets/demo.gif", "127.0.0.1:10760"} {
			if !strings.Contains(string(raw), link) {
				t.Fatalf("%s missing %s", f, link)
			}
		}
	}
}

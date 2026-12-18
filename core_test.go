package main

import (
	"math"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestLeMond(t *testing.T) {
	if math.Abs(LeMondTarget(840)-741.72) > 0.01 {
		t.Fatalf("target %v", LeMondTarget(840))
	}
}
func TestDemoBest(t *testing.T) {
	s, err := Analyze(DemoMeasurements())
	if err != nil || s.Best != "Road A" || s.Count != 3 {
		t.Fatalf("%+v %v", s, err)
	}
	if s.Reports[0].Score < 90 {
		t.Fatalf("best score %v", s.Reports[0].Score)
	}
}
func TestLowSaddleRecommendsRaise(t *testing.T) {
	s, _ := Analyze(DemoMeasurements())
	found := false
	for _, r := range s.Reports {
		for _, rec := range r.Recommendations {
			if rec == "raise_saddle" {
				found = true
			}
		}
	}
	if !found {
		t.Fatal("expected raise_saddle")
	}
}
func TestValidation(t *testing.T) {
	if _, err := Analyze(nil); err == nil {
		t.Fatal("empty should fail")
	}
	bad := DemoMeasurements()
	bad[0].Comfort = 99
	if _, err := Analyze(bad); err == nil {
		t.Fatal("comfort range should fail")
	}
}
func TestChartDeterministic(t *testing.T) {
	a, b := ChartSVG(DemoMeasurements()), ChartSVG(DemoMeasurements())
	if a != b || !strings.Contains(a, "#22d3ee") {
		t.Fatal("chart not deterministic/accent")
	}
}
func i18nKeys(seg string) []string {
	re := regexp.MustCompile(`([A-Za-z_][A-Za-z0-9_]*):"`)
	var out []string
	for _, m := range re.FindAllStringSubmatch(seg, -1) {
		out = append(out, m[1])
	}
	return out
}
func TestPageTrilingualKeysEqual(t *testing.T) {
	for _, marker := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "ara1708-lang", "localStorage", "Bike Fit Notebook", "Caderno de Bike Fit", "Cuaderno de Bike Fit"} {
		if !strings.Contains(pageHTML, marker) {
			t.Fatalf("missing %s", marker)
		}
	}
	en := strings.Split(strings.Split(pageHTML, "en:{")[1], "},\npt:{")[0]
	pt := strings.Split(strings.Split(pageHTML, "pt:{")[1], "},\nes:{")[0]
	es := strings.Split(strings.Split(pageHTML, "es:{")[1], "}};")[0]
	ke, kp, ks := i18nKeys(en), i18nKeys(pt), i18nKeys(es)
	if strings.Join(ke, ",") != strings.Join(kp, ",") || strings.Join(ke, ",") != strings.Join(ks, ",") || len(ke) < 20 {
		t.Fatalf("keys differ en=%v pt=%v es=%v", ke, kp, ks)
	}
}
func TestReadmesExistAndLink(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		c := string(b)
		if !strings.Contains(c, "README.pt-BR.md") || !strings.Contains(c, "README.es.md") || !strings.Contains(c, "assets/demo.gif") {
			t.Fatalf("%s missing links", f)
		}
	}
}

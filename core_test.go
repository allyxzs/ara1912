package main

import "testing"

func TestDemo(t *testing.T) {
	res, err := planBeans(demoInput())
	if err != nil {
		t.Fatal(err)
	}
	if res.SoakWaterML != 1500 || res.CookWaterML != 1500 || res.PressureMin != 25 {
		t.Errorf("demo water/pressure: %+v", res)
	}
	if res.CookedG != 1200 || res.Servings != 10 || res.SaltG != 5 {
		t.Errorf("demo yield: %+v", res)
	}
	if len(res.Warnings) != 1 || res.Warnings[0] != "discard_soak" {
		t.Errorf("demo warnings: %v", res.Warnings)
	}
}

func TestShortSoakAndAltitude(t *testing.T) {
	res, _ := planBeans(BeansInput{Legume: "chickpeas", DryG: 500, SoakHours: 4, AltitudeM: 2000})
	// 35 + min(15, 8*1.5)=12 -> 47, *1.2 = 56.4
	if res.PressureMin != 56.4 {
		t.Errorf("pressure = %v, want 56.4", res.PressureMin)
	}
	found := map[string]bool{}
	for _, w := range res.Warnings {
		found[w] = true
	}
	if !found["short_soak"] || !found["altitude"] {
		t.Errorf("warnings: %v", res.Warnings)
	}
}

func TestNoSoakLegumes(t *testing.T) {
	res, _ := planBeans(BeansInput{Legume: "lentils", DryG: 400, SoakHours: 0})
	if res.SoakWaterML != 0 || res.PressureMin != 8 {
		t.Errorf("lentils: %+v", res)
	}
	if len(res.Warnings) != 1 || res.Warnings[0] != "no_soak_needed" {
		t.Errorf("warnings: %v", res.Warnings)
	}
}

func TestValidation(t *testing.T) {
	for _, in := range []BeansInput{
		{Legume: "kidney", DryG: 500},
		{Legume: "carioca", DryG: 0},
		{Legume: "carioca", DryG: 500, SoakHours: 99},
		{Legume: "carioca", DryG: 500, AltitudeM: 9000},
	} {
		if _, err := planBeans(in); err == nil {
			t.Errorf("expected error for %+v", in)
		}
	}
}

func TestGraficoDeterministic(t *testing.T) {
	if graficoSVG() != graficoSVG() {
		t.Fatal("grafico not deterministic")
	}
}

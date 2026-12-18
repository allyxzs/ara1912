package main

import (
	"fmt"
	"math"
)

// Beans and legumes planner: soaking, pressure cooking, seasoning.
type legumeSpec struct {
	soakHours   float64
	pressureMin float64
	yieldFactor float64
	cookWater   float64 // ml per dry gram
}

var legumes = map[string]legumeSpec{
	"black_beans": {12, 25, 2.4, 3.0},
	"carioca":     {12, 25, 2.4, 3.0},
	"chickpeas":   {12, 35, 2.2, 3.0},
	"lentils":     {0, 8, 2.5, 2.5},
	"soybeans":    {12, 45, 2.3, 3.5},
	"split_peas":  {0, 12, 2.6, 3.0},
}

type BeansInput struct {
	Legume    string  `json:"legume"`
	DryG      float64 `json:"dry_g"`
	SoakHours float64 `json:"soak_hours"`
	AltitudeM float64 `json:"altitude_m"`
}

type BeansResult struct {
	Legume       string   `json:"legume"`
	DryG         float64  `json:"dry_g"`
	SoakWaterML  float64  `json:"soak_water_ml"`
	CookWaterML  float64  `json:"cook_water_ml"`
	PressureMin  float64  `json:"pressure_min"`
	SaltG        float64  `json:"salt_g"`
	CookedG      float64  `json:"cooked_g"`
	Servings     int      `json:"servings"`
	Warnings     []string `json:"warnings"`
}

func demoInput() BeansInput {
	return BeansInput{Legume: "black_beans", DryG: 500, SoakHours: 12, AltitudeM: 0}
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }

func planBeans(in BeansInput) (BeansResult, error) {
	spec, ok := legumes[in.Legume]
	if !ok {
		return BeansResult{}, fmt.Errorf("unknown legume: %s", in.Legume)
	}
	if in.DryG <= 0 || in.DryG > 10000 {
		return BeansResult{}, fmt.Errorf("dry_g must be in (0, 10000]")
	}
	if in.SoakHours < 0 || in.SoakHours > 48 {
		return BeansResult{}, fmt.Errorf("soak_hours must be in [0, 48]")
	}
	if in.AltitudeM < 0 || in.AltitudeM > 5000 {
		return BeansResult{}, fmt.Errorf("altitude_m must be in [0, 5000]")
	}
	warnings := []string{}
	soakWater := 0.0
	if spec.soakHours > 0 {
		soakWater = round1(in.DryG * 3)
		if in.SoakHours < spec.soakHours {
			warnings = append(warnings, "short_soak")
		}
		if in.SoakHours > 0 {
			warnings = append(warnings, "discard_soak")
		}
	} else {
		warnings = append(warnings, "no_soak_needed")
	}
	pressure := spec.pressureMin
	if spec.soakHours > 0 && in.SoakHours < spec.soakHours {
		pressure += math.Min(15, (spec.soakHours-in.SoakHours)*1.5)
	}
	pressure *= 1 + in.AltitudeM/10000 // +10% per 1000 m
	if in.AltitudeM > 1000 {
		warnings = append(warnings, "altitude")
	}
	cooked := round1(in.DryG * spec.yieldFactor)
	servings := int(math.Floor(cooked / 120))
	if servings < 1 {
		servings = 1
	}
	return BeansResult{
		Legume: in.Legume, DryG: in.DryG, SoakWaterML: soakWater,
		CookWaterML: round1(in.DryG * spec.cookWater),
		PressureMin: round1(pressure), SaltG: round1(in.DryG * 0.01),
		CookedG: cooked, Servings: servings, Warnings: warnings,
	}, nil
}

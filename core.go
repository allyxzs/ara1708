package main

import (
	"fmt"
	"math"
	"sort"
)

type Measurement struct {
	Name            string  `json:"name"`
	InseamMM        float64 `json:"inseam_mm"`
	SaddleHeightMM  float64 `json:"saddle_height_mm"`
	SaddleSetbackMM float64 `json:"saddle_setback_mm"`
	ReachMM         float64 `json:"reach_mm"`
	StackMM         float64 `json:"stack_mm"`
	CrankMM         float64 `json:"crank_mm"`
	KneeAngleDeg    float64 `json:"knee_angle_deg"`
	Comfort         float64 `json:"comfort"`
}

type Report struct {
	Name            string   `json:"name"`
	Score           float64  `json:"score"`
	TargetSaddleMM  float64  `json:"target_saddle_mm"`
	SaddleDeltaMM   float64  `json:"saddle_delta_mm"`
	KneeAngleDeg    float64  `json:"knee_angle_deg"`
	Comfort         float64  `json:"comfort"`
	ReachMM         float64  `json:"reach_mm"`
	StackMM         float64  `json:"stack_mm"`
	SaddleHeightMM  float64  `json:"saddle_height_mm"`
	SaddleSetbackMM float64  `json:"saddle_setback_mm"`
	CrankMM         float64  `json:"crank_mm"`
	Recommendations []string `json:"recommendations"`
}

type Summary struct {
	Count     int      `json:"count"`
	Best      string   `json:"best"`
	MeanScore float64  `json:"mean_score"`
	Reports   []Report `json:"reports"`
}

func DemoMeasurements() []Measurement {
	return []Measurement{
		{Name: "Road A", InseamMM: 840, SaddleHeightMM: 742, SaddleSetbackMM: 62, ReachMM: 385, StackMM: 565, CrankMM: 172.5, KneeAngleDeg: 32, Comfort: 9},
		{Name: "Road B low", InseamMM: 840, SaddleHeightMM: 712, SaddleSetbackMM: 55, ReachMM: 395, StackMM: 555, CrankMM: 172.5, KneeAngleDeg: 42, Comfort: 6},
		{Name: "Gravel C", InseamMM: 840, SaddleHeightMM: 738, SaddleSetbackMM: 68, ReachMM: 375, StackMM: 580, CrankMM: 170, KneeAngleDeg: 30, Comfort: 8},
	}
}

// LeMondTarget is the classic saddle-height estimate: inseam * 0.883.
func LeMondTarget(inseamMM float64) float64 { return inseamMM * 0.883 }

func scoreOne(m Measurement) Report {
	target := LeMondTarget(m.InseamMM)
	delta := m.SaddleHeightMM - target
	score := 100.0
	score -= math.Min(30, math.Abs(delta)*0.6)
	if m.KneeAngleDeg < 25 {
		score -= math.Min(25, (25-m.KneeAngleDeg)*2.5)
	} else if m.KneeAngleDeg > 35 {
		score -= math.Min(25, (m.KneeAngleDeg-35)*2.5)
	}
	score -= (10 - m.Comfort) * 2.0
	if score < 0 {
		score = 0
	}
	recs := []string{}
	switch {
	case delta < -8:
		recs = append(recs, "raise_saddle")
	case delta > 8:
		recs = append(recs, "lower_saddle")
	}
	switch {
	case m.KneeAngleDeg > 35:
		recs = append(recs, "knee_too_bent")
	case m.KneeAngleDeg < 25:
		recs = append(recs, "knee_too_straight")
	default:
		recs = append(recs, "knee_ok")
	}
	if m.Comfort < 7 {
		recs = append(recs, "shorten_reach")
	}
	if len(recs) == 1 && recs[0] == "knee_ok" && m.Comfort >= 8 {
		recs = append(recs, "keep_setup")
	}
	recs = append(recs, "log_comfort")
	return Report{Name: m.Name, Score: math.Round(score*10) / 10, TargetSaddleMM: math.Round(target*10) / 10,
		SaddleDeltaMM: math.Round(delta*10) / 10, KneeAngleDeg: m.KneeAngleDeg, Comfort: m.Comfort,
		ReachMM: m.ReachMM, StackMM: m.StackMM, SaddleHeightMM: m.SaddleHeightMM,
		SaddleSetbackMM: m.SaddleSetbackMM, CrankMM: m.CrankMM, Recommendations: recs}
}

func Analyze(ms []Measurement) (Summary, error) {
	if len(ms) == 0 {
		return Summary{}, fmt.Errorf("no measurements")
	}
	reports := make([]Report, 0, len(ms))
	total := 0.0
	for _, m := range ms {
		if m.Name == "" || m.InseamMM < 500 || m.InseamMM > 1100 || m.SaddleHeightMM < 400 || m.SaddleHeightMM > 1100 ||
			m.KneeAngleDeg < 0 || m.KneeAngleDeg > 90 || m.Comfort < 1 || m.Comfort > 10 ||
			m.ReachMM < 250 || m.ReachMM > 550 || m.StackMM < 400 || m.StackMM > 750 {
			return Summary{}, fmt.Errorf("measurement %q out of range", m.Name)
		}
		r := scoreOne(m)
		reports = append(reports, r)
		total += r.Score
	}
	sort.SliceStable(reports, func(i, j int) bool { return reports[i].Score > reports[j].Score })
	return Summary{Count: len(reports), Best: reports[0].Name,
		MeanScore: math.Round(total/float64(len(reports))*10) / 10, Reports: reports}, nil
}

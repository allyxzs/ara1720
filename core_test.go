package main

import (
	"strings"
	"testing"
)

func TestDemoDrainedWithTrend(t *testing.T) {
	d := demoResult()
	if d.Agent != "ara1720" || len(d.Trend) != 7 {
		t.Fatalf("demo shape: %+v", d)
	}
	if d.Score < 35 || d.Score > 65 {
		t.Fatalf("demo score should be mid-low, got %d", d.Score)
	}
	if d.Trend[0] <= d.Trend[3] {
		t.Fatalf("trend should dip on day 4: %v", d.Trend)
	}
}

func TestPerfectMorningCharges100(t *testing.T) {
	r, err := scoreRecovery(ScoreInput{8, 10, 1, 1, 0, 0})
	if err != nil || r.Score != 100 || r.Band != "charged" {
		t.Fatalf("perfect: %+v %v", r, err)
	}
}

func TestRoughMorningIsLow(t *testing.T) {
	r, _ := scoreRecovery(ScoreInput{4.5, 3, 9, 9, 9, 10})
	if r.Band != "low" || r.Score >= 40 {
		t.Fatalf("rough: %+v", r)
	}
}

func TestComponentsSumToScore(t *testing.T) {
	r, _ := scoreRecovery(ScoreInput{7, 7, 4, 5, 2, 6})
	c := r.Components
	sum := c.SleepDuration + c.SleepQuality + c.Soreness + c.Stress + c.HeartRate + c.YesterdayLoad
	if diff := float64(r.Score) - sum; diff < -1 || diff > 1 {
		t.Fatalf("components %v vs score %d", c, r.Score)
	}
}

func TestHrDriftOnlyDeductsUpward(t *testing.T) {
	base, _ := scoreRecovery(ScoreInput{7.5, 7, 4, 5, 0, 5})
	low, _ := scoreRecovery(ScoreInput{7.5, 7, 4, 5, -4, 5})
	high, _ := scoreRecovery(ScoreInput{7.5, 7, 4, 5, 6, 5})
	if low.Score != base.Score || high.Score >= base.Score {
		t.Fatalf("hr drift: base %d low %d high %d", base.Score, low.Score, high.Score)
	}
}

func TestValidation(t *testing.T) {
	for _, in := range []ScoreInput{
		{20, 7, 4, 5, 0, 5}, {7, 0, 4, 5, 0, 5}, {7, 7, 11, 5, 0, 5},
		{7, 7, 4, 5, 99, 5}, {7, 7, 4, 5, 0, 11},
	} {
		if _, err := scoreRecovery(in); err == nil {
			t.Fatalf("expected error for %+v", in)
		}
	}
}

func TestGraficoDeterministic(t *testing.T) {
	if graficoSVG() != graficoSVG() || !strings.Contains(graficoSVG(), "#4ade80") {
		t.Fatal("grafico must be deterministic with palette")
	}
}

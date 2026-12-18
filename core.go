package main

import (
	"fmt"
	"math"
)

// Recovery score notebook: sleep, soreness, stress, HR drift, yesterday's load.

type ScoreInput struct {
	SleepHours     float64 `json:"sleepHours"`
	SleepQuality   float64 `json:"sleepQuality"`
	Soreness       float64 `json:"soreness"`
	Stress         float64 `json:"stress"`
	RestingHrDelta float64 `json:"restingHrDelta"`
	YesterdayLoad  float64 `json:"yesterdayLoad"`
}

type Components struct {
	SleepDuration float64 `json:"sleepDuration"`
	SleepQuality  float64 `json:"sleepQuality"`
	Soreness      float64 `json:"soreness"`
	Stress        float64 `json:"stress"`
	HeartRate     float64 `json:"heartRate"`
	YesterdayLoad float64 `json:"yesterdayLoad"`
}

type ScoreResult struct {
	Agent              string     `json:"agent"`
	Score              int        `json:"score"`
	Band               string     `json:"band"`
	Components         Components `json:"components"`
	SuggestedIntensity string     `json:"suggestedIntensity"`
	Note               string     `json:"note"`
	Trend              []int      `json:"trend,omitempty"`
}

func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }
func r1(v float64) float64            { return math.Round(v*10) / 10 }

func scoreRecovery(in ScoreInput) (ScoreResult, error) {
	if in.SleepHours < 0 || in.SleepHours > 14 {
		return ScoreResult{}, fmt.Errorf("sleepHours must be between 0 and 14")
	}
	for name, v := range map[string]float64{
		"sleepQuality": in.SleepQuality, "soreness": in.Soreness, "stress": in.Stress,
	} {
		if v < 1 || v > 10 {
			return ScoreResult{}, fmt.Errorf("%s must be between 1 and 10", name)
		}
	}
	if in.RestingHrDelta < -15 || in.RestingHrDelta > 30 {
		return ScoreResult{}, fmt.Errorf("restingHrDelta must be between -15 and 30")
	}
	if in.YesterdayLoad < 0 || in.YesterdayLoad > 10 {
		return ScoreResult{}, fmt.Errorf("yesterdayLoad must be between 0 and 10")
	}
	c := Components{
		SleepDuration: r1(clamp(in.SleepHours/8, 0, 1) * 30),
		SleepQuality:  r1(in.SleepQuality / 10 * 20),
		Soreness:      r1((1 - (in.Soreness-1)/9) * 20),
		Stress:        r1((1 - (in.Stress-1)/9) * 15),
		HeartRate:     r1(10 - clamp(in.RestingHrDelta, 0, 10)),
		YesterdayLoad: r1((1 - in.YesterdayLoad/10) * 5),
	}
	total := c.SleepDuration + c.SleepQuality + c.Soreness + c.Stress + c.HeartRate + c.YesterdayLoad
	score := int(math.Round(clamp(total, 0, 100)))
	band, intensity, note := "low", "rest or gentle movement",
		"Battery low. A walk, mobility and an early night will do more than a heroic session."
	switch {
	case score >= 80:
		band, intensity = "charged", "full session as planned"
		note = "Battery charged. Train as planned; keep the warm-up honest."
	case score >= 60:
		band, intensity = "steady", "moderate session"
		note = "Steady charge. Train, but trim the top end and finish feeling you had one gear left."
	case score >= 40:
		band, intensity = "drained", "easy session only"
		note = "Battery drained. Easy aerobic work or technique only; protect tomorrow."
	}
	return ScoreResult{
		Agent: "ara1720", Score: score, Band: band, Components: c,
		SuggestedIntensity: intensity, Note: note,
	}, nil
}

var demoWeek = []ScoreInput{
	{8, 8, 3, 4, 0, 5}, {7.5, 7, 4, 5, 1, 7}, {6.5, 6, 6, 6, 3, 8},
	{6, 5, 7, 7, 6, 8}, {7, 6, 5, 5, 3, 2}, {8, 8, 3, 3, 0, 4}, {7.5, 7, 4, 5, 2, 6},
}

func demoResult() ScoreResult {
	res, _ := scoreRecovery(demoWeek[3])
	for _, day := range demoWeek {
		d, _ := scoreRecovery(day)
		res.Trend = append(res.Trend, d.Score)
	}
	return res
}

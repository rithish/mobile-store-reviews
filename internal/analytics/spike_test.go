package analytics

import (
	"fmt"
	"testing"
)

func TestDetectSpikesRelativeRise(t *testing.T) {
	days := makeDays(40)
	totals := uniformTotals(days, 100)
	series := map[string]map[string]int{
		seriesKey(DimensionType, "bug"): {},
	}
	for _, d := range days {
		series[seriesKey(DimensionType, "bug")][d] = 5
	}
	// Recent window: spike bug share from 5% to 15%.
	for i, d := range days[len(days)-7:] {
		_ = i
		series[seriesKey(DimensionType, "bug")][d] = 15
	}

	findings := DetectSpikes(days, totals, series, SpikeConfig{
		RecentDays: 7, BaselineDays: 28, RelativeThresholdPct: 50, ZThreshold: 2, VolumeFloor: 5,
	})
	if len(findings) != 1 {
		t.Fatalf("findings = %d, want 1", len(findings))
	}
	if findings[0].Label != "bug" {
		t.Errorf("label = %q, want bug", findings[0].Label)
	}
	if findings[0].CurrentValue <= findings[0].BaselineValue {
		t.Errorf("expected current rate > baseline, got %v vs %v", findings[0].CurrentValue, findings[0].BaselineValue)
	}
}

func TestDetectSpikesSuppressesLowVolume(t *testing.T) {
	days := makeDays(40)
	totals := uniformTotals(days, 100)
	series := map[string]map[string]int{
		seriesKey(DimensionTheme, "payment"): {},
	}
	for _, d := range days {
		series[seriesKey(DimensionTheme, "payment")][d] = 1
	}

	findings := DetectSpikes(days, totals, series, SpikeConfig{
		RecentDays: 7, BaselineDays: 28, RelativeThresholdPct: 50, ZThreshold: 2, VolumeFloor: 10,
	})
	if len(findings) != 0 {
		t.Fatalf("low volume should not spike, got %+v", findings)
	}
}

func TestDetectSpikesStableSeriesNoFlag(t *testing.T) {
	days := makeDays(40)
	totals := uniformTotals(days, 50)
	series := map[string]map[string]int{
		seriesKey(DimensionType, "other"): {},
	}
	for _, d := range days {
		series[seriesKey(DimensionType, "other")][d] = 10
	}

	findings := DetectSpikes(days, totals, series, SpikeConfig{
		RecentDays: 7, BaselineDays: 28, RelativeThresholdPct: 50, ZThreshold: 2, VolumeFloor: 5,
	})
	if len(findings) != 0 {
		t.Fatalf("stable series should not spike, got %+v", findings)
	}
}

func TestRobustZSpikeWithBaselineVariation(t *testing.T) {
	baselineRates := []float64{0.01, 0.012, 0.011, 0.01, 0.013, 0.01, 0.011, 0.012}
	z := robustZ(baselineRates, 0.05)
	if z < 2 {
		t.Errorf("robustZ = %v, want >= 2 for outlier recent rate", z)
	}
}

func TestDetectSpikesSharpRelativeRise(t *testing.T) {
	days := makeDays(40)
	totals := uniformTotals(days, 200)
	series := map[string]map[string]int{
		seriesKey(DimensionTheme, "login_auth"): {},
	}
	for _, d := range days[:len(days)-7] {
		series[seriesKey(DimensionTheme, "login_auth")][d] = 2
	}
	for _, d := range days[len(days)-7:] {
		series[seriesKey(DimensionTheme, "login_auth")][d] = 40
	}

	findings := DetectSpikes(days, totals, series, SpikeConfig{
		RecentDays: 7, BaselineDays: 28, RelativeThresholdPct: 50, ZThreshold: 2, VolumeFloor: 5,
	})
	if len(findings) != 1 {
		t.Fatalf("expected spike on sharp rise, got %d findings", len(findings))
	}
	if findings[0].PctChange < 50 {
		t.Errorf("pct_change = %v, want large positive rise", findings[0].PctChange)
	}
}

func makeDays(n int) []string {
	days := make([]string, n)
	for i := 0; i < n; i++ {
		days[i] = fmt.Sprintf("day-%03d", i+1)
	}
	return days
}

func formatDay(offset int) string {
	return fmt.Sprintf("day-%03d", offset+1)
}

func uniformTotals(days []string, n int) map[string]int {
	m := make(map[string]int, len(days))
	for _, d := range days {
		m[d] = n
	}
	return m
}

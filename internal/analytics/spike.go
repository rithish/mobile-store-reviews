package analytics

import (
	"math"
	"sort"
)

// SpikeConfig tunes spike detection (defaults match the product spec).
type SpikeConfig struct {
	RecentDays           int
	BaselineDays         int
	RelativeThresholdPct float64
	ZThreshold           float64
	VolumeFloor          int
}

func (c SpikeConfig) withDefaults() SpikeConfig {
	out := c
	if out.RecentDays <= 0 {
		out.RecentDays = 7
	}
	if out.BaselineDays <= 0 {
		out.BaselineDays = 28
	}
	if out.RelativeThresholdPct <= 0 {
		out.RelativeThresholdPct = 50
	}
	if out.ZThreshold <= 0 {
		out.ZThreshold = 2
	}
	if out.VolumeFloor <= 0 {
		out.VolumeFloor = 5
	}
	return out
}

// DetectSpikes compares recent vs baseline **rates** (share of reviews) for each
// label series. A spike fires when volume floor is met and either relative rise
// or robust z-score thresholds are exceeded.
func DetectSpikes(
	days []string,
	totalsByDay map[string]int,
	countsBySeries map[string]map[string]int,
	cfg SpikeConfig,
) []TrendFinding {
	cfg = cfg.withDefaults()
	if len(days) == 0 {
		return nil
	}
	sorted := append([]string(nil), days...)
	sort.Strings(sorted)

	recentSet := daySet(sorted, len(sorted)-cfg.RecentDays, len(sorted))
	baselineSet := daySet(sorted, len(sorted)-cfg.RecentDays-cfg.BaselineDays, len(sorted)-cfg.RecentDays)

	var findings []TrendFinding
	for seriesKey, byDay := range countsBySeries {
		dim, label := splitSeriesKey(seriesKey)
		recentVol := sumDays(byDay, recentSet)
		if recentVol < cfg.VolumeFloor {
			continue
		}

		baselineRates := dailyRates(byDay, totalsByDay, baselineSet)
		recentRates := dailyRates(byDay, totalsByDay, recentSet)
		if len(recentRates) == 0 {
			continue
		}

		baselineValue := mean(baselineRates)
		currentValue := mean(recentRates)
		pctChange := pctChange(baselineValue, currentValue)
		z := robustZ(baselineRates, currentValue)

		relativeHit := baselineValue > 0 &&
			currentValue >= baselineValue*(1+cfg.RelativeThresholdPct/100)
		zHit := math.Abs(z) >= cfg.ZThreshold
		if !relativeHit && !zHit {
			continue
		}

		findings = append(findings, TrendFinding{
			Dimension:     dim,
			Label:         label,
			WindowDays:    cfg.RecentDays,
			BaselineDays:  cfg.BaselineDays,
			BaselineValue: baselineValue,
			CurrentValue:  currentValue,
			PctChange:     pctChange,
			ZScore:        z,
			Severity:      severity(relativeHit, zHit, pctChange, z, cfg),
			RecentVolume:  recentVol,
		})
	}
	return findings
}

func daySet(sorted []string, start, end int) map[string]bool {
	if start < 0 {
		start = 0
	}
	if end > len(sorted) {
		end = len(sorted)
	}
	out := make(map[string]bool, end-start)
	for _, d := range sorted[start:end] {
		out[d] = true
	}
	return out
}

func sumDays(byDay map[string]int, days map[string]bool) int {
	n := 0
	for d, c := range byDay {
		if days[d] {
			n += c
		}
	}
	return n
}

func dailyRates(series, totals map[string]int, days map[string]bool) []float64 {
	var rates []float64
	for d := range days {
		total := totals[d]
		if total <= 0 {
			continue
		}
		rates = append(rates, float64(series[d])/float64(total))
	}
	return rates
}

func mean(vals []float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range vals {
		sum += v
	}
	return sum / float64(len(vals))
}

func median(vals []float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	cp := append([]float64(nil), vals...)
	sort.Float64s(cp)
	mid := len(cp) / 2
	if len(cp)%2 == 1 {
		return cp[mid]
	}
	return (cp[mid-1] + cp[mid]) / 2
}

func mad(vals []float64, med float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	devs := make([]float64, len(vals))
	for i, v := range vals {
		devs[i] = math.Abs(v - med)
	}
	return median(devs)
}

func robustZ(baselineRates []float64, current float64) float64 {
	if len(baselineRates) == 0 {
		return 0
	}
	med := median(baselineRates)
	m := mad(baselineRates, med)
	if m == 0 {
		if math.Abs(current-med) < 1e-9 {
			return 0
		}
		// Baseline has no rate variation; z-score is not meaningful.
		return 0
	}
	return (current - med) / (1.4826 * m)
}

func pctChange(baseline, current float64) float64 {
	if baseline == 0 {
		if current == 0 {
			return 0
		}
		return 100
	}
	return (current - baseline) / baseline * 100
}

func severity(relativeHit, zHit bool, pctChange, z float64, cfg SpikeConfig) string {
	if relativeHit && zHit && (pctChange >= cfg.RelativeThresholdPct*2 || math.Abs(z) >= cfg.ZThreshold*1.5) {
		return SeverityHigh
	}
	if relativeHit && zHit {
		return SeverityMedium
	}
	if pctChange >= cfg.RelativeThresholdPct*1.5 || math.Abs(z) >= cfg.ZThreshold*1.25 {
		return SeverityMedium
	}
	return SeverityLow
}

func seriesKey(dimension, label string) string {
	return dimension + "\x00" + label
}

func splitSeriesKey(key string) (string, string) {
	for i := 0; i < len(key); i++ {
		if key[i] == 0 {
			return key[:i], key[i+1:]
		}
	}
	return key, ""
}

// BuildSpikeInputs groups metrics_daily rows into inputs for DetectSpikes.
func BuildSpikeInputs(metrics []DailyMetric) ([]string, map[string]int, map[string]map[string]int) {
	totalsByDay := map[string]int{}
	countsBySeries := map[string]map[string]int{}
	daySeen := map[string]bool{}

	for _, m := range metrics {
		daySeen[m.Day] = true
		if m.Dimension == DimensionTotal && m.Label == "" {
			totalsByDay[m.Day] = m.ReviewCount
		}
	}

	for _, dim := range SpikeDimensions {
		for _, m := range metrics {
			if m.Dimension != dim || m.Label == "" {
				continue
			}
			key := seriesKey(dim, m.Label)
			if countsBySeries[key] == nil {
				countsBySeries[key] = map[string]int{}
			}
			countsBySeries[key][m.Day] = m.ReviewCount
		}
	}

	days := make([]string, 0, len(daySeen))
	for d := range daySeen {
		days = append(days, d)
	}
	sort.Strings(days)
	return days, totalsByDay, countsBySeries
}

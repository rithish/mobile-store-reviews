package analytics

// Metric dimensions stored in metrics_daily.
const (
	DimensionTotal     = "total"
	DimensionType      = "type"
	DimensionTheme     = "theme"
	DimensionStore     = "store"
	DimensionRating    = "rating"
	DimensionAppVersion = "app_version"
	DimensionCountry   = "country"
)

// Spike dimensions evaluated for trend detection.
var SpikeDimensions = []string{DimensionType, DimensionTheme}

// Trend status values.
const (
	TrendActive   = "active"
	TrendResolved = "resolved"
)

// Trend severity values.
const (
	SeverityLow    = "low"
	SeverityMedium = "medium"
	SeverityHigh   = "high"
)

// DailyMetric is one aggregated bucket for a calendar day.
type DailyMetric struct {
	Day         string  `json:"day"`
	Dimension   string  `json:"dimension"`
	Label       string  `json:"label"`
	ReviewCount int     `json:"review_count"`
	AvgRating   float64 `json:"avg_rating"`
}

// TrendFinding is a detected spike before persistence.
type TrendFinding struct {
	Dimension      string
	Label          string
	WindowDays     int
	BaselineDays   int
	BaselineValue  float64
	CurrentValue   float64
	PctChange      float64
	ZScore         float64
	Severity       string
	RecentVolume   int
}

// Trend is a persisted spike record.
type Trend struct {
	ID              int64   `json:"id"`
	Dimension       string  `json:"dimension"`
	Label           string  `json:"label"`
	WindowDays      int     `json:"window_days"`
	BaselineDays    int     `json:"baseline_days"`
	BaselineValue   float64 `json:"baseline_value"`
	CurrentValue    float64 `json:"current_value"`
	PctChange       float64 `json:"pct_change"`
	ZScore          float64 `json:"z_score"`
	Severity        string  `json:"severity"`
	Status          string  `json:"status"`
	FirstDetectedAt string  `json:"first_detected_at"`
	LastSeenAt      string  `json:"last_seen_at"`
	ResolvedAt      string  `json:"resolved_at,omitempty"`
}

// TrendKey identifies a trend series for deduplication.
type TrendKey struct {
	Dimension    string
	Label        string
	WindowDays   int
	BaselineDays int
}

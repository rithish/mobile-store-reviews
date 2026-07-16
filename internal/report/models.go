package report

// Digest is the data assembled for a periodic report.
type Digest struct {
	PeriodStart   string
	PeriodEnd     string
	Title         string
	TotalReviews  int
	PeriodReviews int
	PriorReviews  int
	AvgRating     float64
	PriorAvgRating float64
	ActiveSpikes  int
	TopThemes     []ThemeStat
	Risers        []ThemeStat
	Fallers       []ThemeStat
	StoreSplit    []StoreStat
	ActiveTrends  []TrendSummary
	LowReviews    []ReviewLine
}

type ThemeStat struct {
	Label  string
	Count  int
	Prior  int
	Change float64 // percent change vs prior period
}

type StoreStat struct {
	Store     string
	Count     int
	AvgRating float64
}

type TrendSummary struct {
	Dimension string
	Label     string
	Severity  string
	PctChange float64
}

type ReviewLine struct {
	Store  string
	Rating int
	Text   string
	Date   string
}

// Report is a persisted digest.
type Report struct {
	ID          int64  `json:"id"`
	PeriodStart string `json:"period_start"`
	PeriodEnd   string `json:"period_end"`
	Title       string `json:"title"`
	HTMLBody    string `json:"html_body,omitempty"`
	CSVBody     string `json:"csv_body,omitempty"`
	CreatedAt   string `json:"created_at"`
}

// ReportSummary is a list row without heavy bodies.
type ReportSummary struct {
	ID          int64  `json:"id"`
	PeriodStart string `json:"period_start"`
	PeriodEnd   string `json:"period_end"`
	Title       string `json:"title"`
	CreatedAt   string `json:"created_at"`
}

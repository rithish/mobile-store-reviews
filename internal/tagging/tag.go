package tagging

// Dimension distinguishes the single-value type from multi-value themes.
type Dimension string

const (
	DimensionType  Dimension = "type"
	DimensionTheme Dimension = "theme"
)

// Source records how a tag was assigned (provenance).
type Source string

const (
	SourceRule  Source = "rule"
	SourceLLM   Source = "llm"
	SourceHuman Source = "human"
)

// Tag is a single (dimension, label) assignment for a review.
type Tag struct {
	ReviewID   int64
	Dimension  Dimension
	Label      string
	Source     Source
	Confidence float64
	Detail     string // rule name or model identifier
}

// Classification is the result of classifying one review: one type plus themes.
type Classification struct {
	Type       string
	Themes     []string
	Confidence float64
	// Resolved reports whether the stage confidently assigned a type.
	Resolved bool
}

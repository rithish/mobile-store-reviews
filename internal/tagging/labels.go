package tagging

// Type labels (single-value dimension).
const (
	TypeBug     = "bug"
	TypeFeature = "feature"
	TypeIssue   = "issue"
	TypeOther   = "other"
)

// DefaultType is assigned when nothing else matches (e.g. praise/neutral).
const DefaultType = TypeOther

var typeSet = map[string]bool{
	TypeBug: true, TypeFeature: true, TypeIssue: true, TypeOther: true,
}

// Theme labels (multi-value dimension).
const (
	ThemePayment       = "payment"
	ThemeLoginAuth     = "login_auth"
	ThemeSearch        = "search"
	ThemeBooking       = "booking_checkout"
	ThemeRefund        = "refund_cancellation"
	ThemePerformance   = "performance"
	ThemeUIUX          = "ui_ux"
	ThemeNotifications = "notifications"
)

var themeSet = map[string]bool{
	ThemePayment: true, ThemeLoginAuth: true, ThemeSearch: true,
	ThemeBooking: true, ThemeRefund: true, ThemePerformance: true,
	ThemeUIUX: true, ThemeNotifications: true,
}

func ValidType(label string) bool  { return typeSet[label] }
func ValidTheme(label string) bool { return themeSet[label] }

// AllTypes and AllThemes provide the constrained label sets for the LLM prompt.
func AllTypes() []string { return []string{TypeBug, TypeFeature, TypeIssue, TypeOther} }
func AllThemes() []string {
	return []string{
		ThemePayment, ThemeLoginAuth, ThemeSearch, ThemeBooking,
		ThemeRefund, ThemePerformance, ThemeUIUX, ThemeNotifications,
	}
}

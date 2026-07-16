package report

import (
	"bytes"
	"fmt"
	"html"
	"strings"
)

func renderHTML(d Digest) string {
	var b bytes.Buffer
	b.WriteString(`<!DOCTYPE html><html><head><meta charset="utf-8"><style>
body{font-family:system-ui,sans-serif;color:#1a1a1a;line-height:1.5;max-width:720px;margin:0 auto;padding:1.5rem}
h1{font-size:1.4rem;margin:0 0 0.25rem}h2{font-size:1rem;margin:1.5rem 0 0.5rem;color:#444}
.meta{color:#666;font-size:0.9rem;margin-bottom:1.5rem}
table{border-collapse:collapse;width:100%;font-size:0.9rem}
th,td{border:1px solid #ddd;padding:0.5rem 0.75rem;text-align:left}
th{background:#f5f5f5}
.up{color:#b45309}.down{color:#047857}
ul{padding-left:1.25rem}
</style></head><body>`)

	fmt.Fprintf(&b, "<h1>%s</h1>\n", html.EscapeString(d.Title))
	fmt.Fprintf(&b, `<p class="meta">Period: %s → %s · %d reviews in period (prior: %d) · Avg rating %.2f (prior %.2f) · %d active spikes</p>`,
		html.EscapeString(d.PeriodStart), html.EscapeString(d.PeriodEnd),
		d.PeriodReviews, d.PriorReviews, d.AvgRating, d.PriorAvgRating, d.ActiveSpikes)

	writeThemeTable(&b, "Top themes (volume)", d.TopThemes, false)
	writeThemeTable(&b, "Biggest risers", d.Risers, true)
	writeThemeTable(&b, "Biggest fallers", d.Fallers, true)

	b.WriteString("<h2>Store breakdown</h2><table><tr><th>Store</th><th>Reviews</th><th>Avg rating</th></tr>")
	for _, s := range d.StoreSplit {
		fmt.Fprintf(&b, "<tr><td>%s</td><td>%d</td><td>%.2f</td></tr>\n",
			html.EscapeString(s.Store), s.Count, s.AvgRating)
	}
	b.WriteString("</table>")

	if len(d.ActiveTrends) > 0 {
		b.WriteString("<h2>Active spikes</h2><table><tr><th>Theme/Type</th><th>Severity</th><th>Change</th></tr>")
		for _, t := range d.ActiveTrends {
			fmt.Fprintf(&b, "<tr><td>%s / %s</td><td>%s</td><td>%.0f%%</td></tr>\n",
				html.EscapeString(t.Dimension), html.EscapeString(t.Label),
				html.EscapeString(t.Severity), t.PctChange)
		}
		b.WriteString("</table>")
	}

	if len(d.LowReviews) > 0 {
		b.WriteString("<h2>Notable low ratings</h2><ul>")
		for _, r := range d.LowReviews {
			text := html.EscapeString(truncate(r.Text, 200))
			fmt.Fprintf(&b, "<li>%s · %d★ — %s <span class=\"meta\">(%s)</span></li>\n",
				html.EscapeString(r.Store), r.Rating, text, html.EscapeString(r.Date))
		}
		b.WriteString("</ul>")
	}

	b.WriteString("</body></html>")
	return b.String()
}

func writeThemeTable(b *bytes.Buffer, title string, rows []ThemeStat, showChange bool) {
	if len(rows) == 0 {
		return
	}
	fmt.Fprintf(b, "<h2>%s</h2><table><tr><th>Theme</th><th>Count</th>", html.EscapeString(title))
	if showChange {
		b.WriteString("<th>Change</th>")
	}
	b.WriteString("</tr>")
	for _, r := range rows {
		fmt.Fprintf(b, "<tr><td>%s</td><td>%d</td>", html.EscapeString(r.Label), r.Count)
		if showChange {
			cls := "up"
			if r.Change < 0 {
				cls = "down"
			}
			fmt.Fprintf(b, `<td class="%s">%.0f%%</td>`, cls, r.Change)
		}
		b.WriteString("</tr>\n")
	}
	b.WriteString("</table>")
}

func renderCSV(d Digest) string {
	var lines []string
	lines = append(lines, "section,key,value,prior,change_pct")
	for _, t := range d.TopThemes {
		lines = append(lines, fmt.Sprintf("top_theme,%s,%d,%d,%.1f", csvEsc(t.Label), t.Count, t.Prior, t.Change))
	}
	for _, s := range d.StoreSplit {
		lines = append(lines, fmt.Sprintf("store,%s,%d,%.2f,,", csvEsc(s.Store), s.Count, s.AvgRating))
	}
	return strings.Join(lines, "\n") + "\n"
}

func csvEsc(s string) string {
	if strings.ContainsAny(s, ",\"\n") {
		return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
	}
	return s
}

func truncate(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) <= n {
		return s
	}
	return s[:n-3] + "..."
}

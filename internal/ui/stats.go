package ui

import (
	"fmt"
	"strings"

	"mi-dia/internal/data"
)

func renderStats(m *Model, width, height int) string {
	heading := styleTitle.Render("Estadísticas — últimos 7 días")
	hint := styleMuted.Render("  :log clave valor  — registra un dato manual")

	keys := data.UniqueKeys(m.stats)
	if len(keys) == 0 {
		return strings.Join([]string{
			heading, "",
			styleMuted.Render("  Sin datos. Usa :log clave valor para registrar algo."),
			styleMuted.Render("  Ejemplo: :log estudio 2.5  o  :log pasos 8000"),
			"", hint,
		}, "\n")
	}

	maxKeyLen := 0
	for _, k := range keys {
		if len(k) > maxKeyLen {
			maxKeyLen = len(k)
		}
	}

	barWidth := 16

	var lines []string
	for i, key := range keys {
		entries := data.Last7Days(m.stats, key)
		avg, maxVal := avgMax(entries)
		bar := renderBar(avg, maxVal, barWidth)
		valStr := fmt.Sprintf("%.2f", avg)

		// Build line without fmt.Sprintf on the bar (ANSI codes corrupt padding)
		keyPadded := fmt.Sprintf("%-*s", maxKeyLen, key)
		if i == m.statsCursor {
			lines = append(lines,
				styleSelected.Render("  "+keyPadded)+"  "+bar+"  "+styleNormal.Render(valStr),
			)
		} else {
			lines = append(lines,
				"  "+styleMuted.Render(keyPadded)+"  "+bar+"  "+styleMuted.Render(valStr),
			)
		}

		// Sparkline for the selected key
		if i == m.statsCursor && len(entries) > 0 {
			pad := strings.Repeat(" ", maxKeyLen+4)
			spark, dates := sparklineAligned(entries)
			lines = append(lines,
				"  "+pad+styleAccent.Render(spark),
				"  "+pad+styleMuted.Render(dates),
				"",
			)
		}
	}

	available := height - 4
	if available < 1 {
		available = 1
	}
	if len(lines) > available {
		lines = lines[:available]
	}

	return strings.Join(append([]string{heading, ""}, append(lines, "", hint)...), "\n")
}

func avgMax(entries []data.StatEntry) (avg, maxVal float64) {
	if len(entries) == 0 {
		return 0, 0
	}
	var sum float64
	for _, e := range entries {
		sum += e.Value
		if e.Value > maxVal {
			maxVal = e.Value
		}
	}
	return sum / float64(len(entries)), maxVal
}

func renderBar(value, maxVal float64, width int) string {
	if maxVal == 0 {
		return styleMuted.Render(strings.Repeat("░", width))
	}
	filled := int(value / maxVal * float64(width))
	if filled > width {
		filled = width
	}
	return styleAccent.Render(strings.Repeat("█", filled)) +
		styleMuted.Render(strings.Repeat("░", width-filled))
}

// sparklineAligned returns two strings of equal visual width:
// one row of block chars and one row of MM-DD dates, one slot per entry.
func sparklineAligned(entries []data.StatEntry) (spark, dates string) {
	blocks := []rune("▁▂▃▄▅▆▇█")
	var maxVal float64
	for _, e := range entries {
		if e.Value > maxVal {
			maxVal = e.Value
		}
	}

	var sparkParts, dateParts []string
	for _, e := range entries {
		idx := 0
		if maxVal > 0 {
			idx = int(e.Value / maxVal * float64(len(blocks)-1))
		}
		if idx >= len(blocks) {
			idx = len(blocks) - 1
		}
		// Each slot is 5 chars wide to match MM-DD
		sparkParts = append(sparkParts, fmt.Sprintf("%-5s", string(blocks[idx])))
		if len(e.Date) >= 10 {
			dateParts = append(dateParts, e.Date[5:]) // MM-DD
		} else {
			dateParts = append(dateParts, "     ")
		}
	}

	return strings.Join(sparkParts, " "), strings.Join(dateParts, " ")
}

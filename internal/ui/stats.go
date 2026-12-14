package ui

import (
	"fmt"
	"strings"

	"mi-dia/internal/data"
)

func renderStats(m *Model, width, height int) string {
	heading := styleTitle.Render("Estadísticas — últimos 7 días")
	hint := styleMuted.Render("  :log clave valor — registra un dato      j/k: métrica")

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

	summaryBarW := 18

	var lines []string
	lines = append(lines, heading, "")

	for i, key := range keys {
		entries := data.Last7Days(m.stats, key)
		avg, maxVal, minVal, lastVal := statsCalc(entries)
		bar := renderBar(lastVal, maxVal, summaryBarW)

		keyPadded := fmt.Sprintf("%-*s", maxKeyLen, key)
		meta := styleMuted.Render(fmt.Sprintf("  avg %-7s max %s", fmtVal(avg), fmtVal(maxVal)))
		if minVal != maxVal {
			meta = styleMuted.Render(fmt.Sprintf("  avg %-7s min %-7s max %s",
				fmtVal(avg), fmtVal(minVal), fmtVal(maxVal)))
		}

		valStr := styleNormal.Render(fmt.Sprintf("%-8s", fmtVal(lastVal)))
		if i == m.statsCursor {
			lines = append(lines,
				styleSelected.Render("  "+keyPadded)+"  "+bar+"  "+valStr+meta,
			)
		} else {
			lines = append(lines,
				"  "+styleMuted.Render(keyPadded)+"  "+bar+"  "+valStr+meta,
			)
		}
	}

	// Detail block for selected key
	if m.statsCursor < len(keys) {
		key := keys[m.statsCursor]
		entries := data.Last7Days(m.stats, key)
		if len(entries) > 0 {
			lines = append(lines, "")
			lines = append(lines, "  "+styleAccent.Render(key)+"  "+styleMuted.Render("— últimos días"))

			_, maxVal, _, _ := statsCalc(entries)
			detailBarW := width - maxKeyLen - 20
			if detailBarW < 10 {
				detailBarW = 10
			}
			if detailBarW > 32 {
				detailBarW = 32
			}

			for _, e := range entries {
				date := e.Date
				if len(date) >= 10 {
					date = date[5:] // MM-DD
				}
				bar := renderBar(e.Value, maxVal, detailBarW)
				valStr := fmtVal(e.Value)
				lines = append(lines,
					fmt.Sprintf("  %s  %s  %s", styleMuted.Render(date), bar, styleNormal.Render(valStr)),
				)
			}
		}
	}

	lines = append(lines, "", hint)

	available := height - 2
	if available > 0 && len(lines) > available {
		lines = lines[:available]
	}

	return strings.Join(lines, "\n")
}

func statsCalc(entries []data.StatEntry) (avg, maxVal, minVal, lastVal float64) {
	if len(entries) == 0 {
		return 0, 0, 0, 0
	}
	minVal = entries[0].Value
	var sum float64
	for _, e := range entries {
		sum += e.Value
		if e.Value > maxVal {
			maxVal = e.Value
		}
		if e.Value < minVal {
			minVal = e.Value
		}
	}
	return sum / float64(len(entries)), maxVal, minVal, entries[len(entries)-1].Value
}

func fmtVal(v float64) string {
	if v == float64(int(v)) {
		return fmt.Sprintf("%.0f", v)
	}
	return fmt.Sprintf("%.2f", v)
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

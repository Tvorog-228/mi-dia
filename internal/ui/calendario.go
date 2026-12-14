package ui

import (
	"fmt"
	"strings"
	"time"

	"mi-dia/internal/data"
)

var monthNames = []string{
	"", "Enero", "Febrero", "Marzo", "Abril", "Mayo", "Junio",
	"Julio", "Agosto", "Septiembre", "Octubre", "Noviembre", "Diciembre",
}

var dayAbbr = []string{"lu", "ma", "mi", "ju", "vi", "sá", "do"}

// cellW is the display width of each day cell (space + 2-digit + space).
const cellW = 4

func calCell(d int, style func(string) string) string {
	return style(fmt.Sprintf(" %2d ", d))
}

func renderCalendario(m *Model, width, height int) string {
	if m.calView == "week" {
		return renderWeekView(m, width, height)
	}
	return renderMonthView(m, width, height)
}

// ── Month view ────────────────────────────────────────────────────────────────

func renderMonthView(m *Model, width, height int) string {
	heading := styleTitle.Render(fmt.Sprintf("Calendario — %s %d", monthNames[m.calMonth], m.calYear))
	hint := styleMuted.Render("  j/k: día  h/l: mes  v: semana  a: :evento FECHA [HH:MM] texto  n: nota  e: editor")

	grid := renderMonthGrid(m)
	eventsStr := renderDayEvents(m)
	weekNote := renderWeekNotePreview(m)

	parts := []string{heading, "", grid, "", eventsStr}
	if weekNote != "" {
		parts = append(parts, "", weekNote)
	}
	parts = append(parts, "", hint)
	return strings.Join(parts, "\n")
}

func renderMonthGrid(m *Model) string {
	firstDay := time.Date(m.calYear, m.calMonth, 1, 0, 0, 0, 0, time.Local)
	totalDays := daysIn(m.calYear, m.calMonth)
	today := time.Now()

	// Header: each slot is cellW chars
	var headerCells []string
	for _, a := range dayAbbr {
		headerCells = append(headerCells, styleMuted.Render(fmt.Sprintf(" %-2s ", a)))
	}
	header := " " + strings.Join(headerCells, "")

	// Starting weekday (Monday=0)
	startWd := int(firstDay.Weekday()) - 1
	if startWd < 0 {
		startWd = 6
	}

	var cells []string
	for i := 0; i < startWd; i++ {
		cells = append(cells, strings.Repeat(" ", cellW))
	}

	for d := 1; d <= totalDays; d++ {
		dateStr := fmt.Sprintf("%04d-%02d-%02d", m.calYear, int(m.calMonth), d)
		hasEvent := len(data.DayEvents(m.events, dateStr)) > 0
		isToday := today.Year() == m.calYear && today.Month() == m.calMonth && today.Day() == d
		isCursor := m.calCursor == d

		var cell string
		switch {
		case isCursor:
			cell = calCell(d, func(s string) string { return styleCalSel.Render(s) })
		case isToday:
			cell = calCell(d, func(s string) string { return styleCalToday.Render(s) })
		case hasEvent:
			cell = calCell(d, func(s string) string { return styleAccent.Render(s) })
		default:
			cell = calCell(d, func(s string) string { return styleNormal.Render(s) })
		}
		cells = append(cells, cell)
	}

	var rows []string
	rows = append(rows, header)
	for i := 0; i < len(cells); i += 7 {
		end := i + 7
		if end > len(cells) {
			end = len(cells)
		}
		rows = append(rows, " "+strings.Join(cells[i:end], ""))
	}
	return strings.Join(rows, "\n")
}

// ── Week view ─────────────────────────────────────────────────────────────────

func renderWeekView(m *Model, width, height int) string {
	sel := time.Date(m.calYear, m.calMonth, m.calCursor, 0, 0, 0, 0, time.Local)
	// Monday of selected week
	wd := int(sel.Weekday()) - 1
	if wd < 0 {
		wd = 6
	}
	monday := sel.AddDate(0, 0, -wd)

	_, isoWeek := sel.ISOWeek()
	heading := styleTitle.Render(fmt.Sprintf(
		"Calendario — Semana %d  (%s – %s)",
		isoWeek,
		monday.Format("2 Jan"),
		monday.AddDate(0, 0, 6).Format("2 Jan 2006"),
	))
	hint := styleMuted.Render("  j/k: día  h/l: semana  v: mes  a: :evento FECHA [HH:MM] texto  n: nota  e: editor")

	today := time.Now()

	// Day headers + cells
	var headerCells, dayCells []string
	for i := 0; i < 7; i++ {
		day := monday.AddDate(0, 0, i)
		abbr := dayAbbr[i]
		isToday := sameDay(day, today)
		isCursor := sameDay(day, sel)
		hasEvent := len(data.DayEvents(m.events, day.Format("2006-01-02"))) > 0

		headerCell := fmt.Sprintf(" %-2s ", abbr)
		dayLabel := fmt.Sprintf(" %2d ", day.Day())

		switch {
		case isCursor:
			headerCells = append(headerCells, styleCalSel.Render(headerCell))
			dayCells = append(dayCells, styleCalSel.Render(dayLabel))
		case isToday:
			headerCells = append(headerCells, styleCalToday.Render(headerCell))
			dayCells = append(dayCells, styleCalToday.Render(dayLabel))
		case hasEvent:
			headerCells = append(headerCells, styleAccent.Render(headerCell))
			dayCells = append(dayCells, styleAccent.Render(dayLabel))
		default:
			headerCells = append(headerCells, styleMuted.Render(headerCell))
			dayCells = append(dayCells, styleNormal.Render(dayLabel))
		}
	}

	grid := " " + strings.Join(headerCells, "") + "\n" +
		" " + strings.Join(dayCells, "")

	eventsStr := renderDayEvents(m)
	weekNote := renderWeekNotePreview(m)

	parts := []string{heading, "", grid, "", eventsStr}
	if weekNote != "" {
		parts = append(parts, "", weekNote)
	}
	parts = append(parts, "", hint)
	return strings.Join(parts, "\n")
}

// ── Shared helpers ────────────────────────────────────────────────────────────

func renderDayEvents(m *Model) string {
	dateStr := fmt.Sprintf("%04d-%02d-%02d", m.calYear, int(m.calMonth), m.calCursor)
	events := data.DayEvents(m.events, dateStr)

	heading := styleMuted.Render(fmt.Sprintf("  %02d de %s", m.calCursor, monthNames[m.calMonth]))
	if len(events) == 0 {
		return strings.Join([]string{heading, styleMuted.Render("    sin eventos")}, "\n")
	}

	var lines []string
	lines = append(lines, heading)
	for _, e := range events {
		if e.Time != "" {
			lines = append(lines, fmt.Sprintf("    %s  %s", styleAccent.Render(e.Time), e.Text))
		} else {
			lines = append(lines, "    "+e.Text)
		}
	}
	return strings.Join(lines, "\n")
}

func renderWeekNotePreview(m *Model) string {
	if m.weekNote == "" {
		return ""
	}
	lines := strings.Split(strings.TrimSpace(m.weekNote), "\n")
	preview := lines[0]
	if len(lines) > 1 {
		preview += styleMuted.Render(fmt.Sprintf("  (+%d líneas)", len(lines)-1))
	}
	return styleMuted.Render("  📝 Nota: ") + styleNormal.Render(preview)
}

func sameDay(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}

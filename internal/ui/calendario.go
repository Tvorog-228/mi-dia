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

func renderCalendario(m *Model, width, height int) string {
	heading := styleTitle.Render(fmt.Sprintf("Calendario — %s %d", monthNames[m.calMonth], m.calYear))
	hint := styleMuted.Render("  j/k: día  g/G: inicio/fin del mes  e: abrir calendario")

	calStr := renderMonthGrid(m)
	eventsStr := renderDayEvents(m)

	return strings.Join([]string{heading, "", calStr, "", eventsStr, "", hint}, "\n")
}

func renderMonthGrid(m *Model) string {
	firstDay := time.Date(m.calYear, m.calMonth, 1, 0, 0, 0, 0, time.Local)
	totalDays := daysIn(m.calYear, m.calMonth)
	today := time.Now()

	// Day headers
	header := styleMuted.Render("  lu  ma  mi  ju  vi  sá  do")

	// Starting weekday (Monday=0)
	startWd := int(firstDay.Weekday()) - 1
	if startWd < 0 {
		startWd = 6 // Sunday
	}

	var rows []string
	rows = append(rows, header)

	var cells []string
	for i := 0; i < startWd; i++ {
		cells = append(cells, "    ")
	}

	for d := 1; d <= totalDays; d++ {
		dateStr := fmt.Sprintf("%04d-%02d-%02d", m.calYear, m.calMonth, d)
		hasEvent := len(data.DayEvents(m.events, dateStr)) > 0

		cell := fmt.Sprintf("%3d", d)
		isToday := today.Year() == m.calYear && today.Month() == m.calMonth && today.Day() == d
		isCursor := m.calCursor == d

		switch {
		case isCursor:
			cell = styleSelected.Render(cell)
		case isToday:
			cell = styleToday.Render(cell)
		case hasEvent:
			cell = styleAccent.Render(cell)
		default:
			cell = styleNormal.Render(cell)
		}
		cells = append(cells, cell)
	}

	// Split into weeks
	for i := 0; i < len(cells); i += 7 {
		end := i + 7
		if end > len(cells) {
			end = len(cells)
		}
		week := cells[i:end]
		rows = append(rows, " "+strings.Join(week, " "))
	}

	return strings.Join(rows, "\n")
}

func renderDayEvents(m *Model) string {
	dateStr := fmt.Sprintf("%04d-%02d-%02d", m.calYear, m.calMonth, m.calCursor)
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

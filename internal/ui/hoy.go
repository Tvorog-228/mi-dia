package ui

import (
	"fmt"
	"strings"
	"time"

	"mi-dia/internal/data"
)

type hoyItem struct {
	text     string
	done     bool
	taskLine int // >0 means toggleable
	isHeader bool
}

func (m *Model) hoyItems() []hoyItem {
	var items []hoyItem

	rutinas := data.TodayRutinas(m.rutinas)
	if len(rutinas) > 0 {
		items = append(items, hoyItem{text: "RUTINAS", isHeader: true})
		for _, r := range rutinas {
			items = append(items, hoyItem{text: r.Text})
		}
	}

	tasks := data.TodayTasks(m.tasks)
	if len(tasks) > 0 {
		items = append(items, hoyItem{text: "TAREAS DE HOY", isHeader: true})
		for _, t := range tasks {
			items = append(items, hoyItem{text: t.Text, done: t.Done, taskLine: t.Line})
		}
	}

	events := data.TodayEvents(m.events)
	if len(events) > 0 {
		items = append(items, hoyItem{text: "EVENTOS", isHeader: true})
		for _, e := range events {
			text := e.Text
			if e.Time != "" {
				text = e.Time + "  " + text
			}
			items = append(items, hoyItem{text: text})
		}
	}

	return items
}

func renderHoy(m *Model, width, height int) string {
	now := time.Now()
	heading := styleTitle.Render(fmt.Sprintf("Hoy — %s", now.Format("Monday, 2 January 2006")))

	// Sync indicator
	syncLine := ""
	if m.lastSync != "" {
		syncLine = styleMuted.Render("  ↓ última sync: " + m.lastSync)
	}

	items := m.hoyItems()
	var lines []string

	for i, item := range items {
		if item.isHeader {
			lines = append(lines, "", styleHeader.Render(item.text))
			continue
		}
		var line string
		if item.taskLine > 0 {
			check := "[ ]"
			if item.done {
				check = "[x]"
			}
			text := fmt.Sprintf("  %s %s", check, item.text)
			if i == m.hoyCursor {
				line = styleSelected.Render(text)
			} else if item.done {
				line = styleDone.Render(text)
			} else {
				line = styleNormal.Render(text)
			}
		} else {
			text := "      " + item.text
			if i == m.hoyCursor {
				line = styleSelected.Render(text)
			} else {
				line = styleNormal.Render(text)
			}
		}
		lines = append(lines, line)
	}

	if len(items) == 0 {
		lines = append(lines, "", styleMuted.Render("  Nada programado para hoy."))
	}

	// Apply scroll
	available := height - 3
	if syncLine != "" {
		available--
	}
	if available < 1 {
		available = 1
	}
	start := m.hoyOffset
	end := start + available
	if end > len(lines) {
		end = len(lines)
	}
	if start > len(lines) {
		start = 0
	}
	visible := lines[start:end]

	header := []string{heading, ""}
	if syncLine != "" {
		header = append(header, syncLine, "")
	}
	return strings.Join(append(header, visible...), "\n")
}

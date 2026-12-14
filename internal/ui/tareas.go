package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"mi-dia/internal/data"
)


type hoyItem struct {
	isHeader   bool
	isRutina   bool
	isEvent    bool // read-only
	taskLine   int  // tasks: line in todo.md
	rutinaLine int  // rutinas: line in rutinas.md
	text       string
	freq       string // rutinas only
	done       bool   // tasks only
}

// hoyItems builds the unified list: today's events + all routines + all tasks.
func (m *Model) hoyItems() []hoyItem {
	var items []hoyItem

	if m.weekNote != "" {
		items = append(items, hoyItem{isHeader: true, text: "NOTA DE SEMANA"})
		for _, line := range strings.Split(strings.TrimSpace(m.weekNote), "\n") {
			if line == "" || strings.HasPrefix(line, "# ") {
				continue
			}
			items = append(items, hoyItem{isEvent: true, text: line})
		}
	}

	todayEvents := data.TodayEvents(m.events)
	if len(todayEvents) > 0 {
		items = append(items, hoyItem{isHeader: true, text: "EVENTOS DE HOY"})
		for _, e := range todayEvents {
			text := e.Text
			if e.Time != "" {
				text = e.Time + "  " + text
			}
			items = append(items, hoyItem{isEvent: true, text: text})
		}
	}

	if len(m.rutinas) > 0 {
		items = append(items, hoyItem{isHeader: true, text: "RUTINAS"})
		for _, r := range m.rutinas {
			items = append(items, hoyItem{
				isRutina:   true,
				rutinaLine: r.Line,
				text:       r.Text,
				freq:       r.Freq,
			})
		}
	}

	if len(m.tasks) > 0 {
		items = append(items, hoyItem{isHeader: true, text: "TAREAS"})
		for _, t := range m.tasks {
			items = append(items, hoyItem{
				taskLine: t.Line,
				text:     t.Text,
				done:     t.Done,
			})
		}
	}

	return items
}

func renderHoy(m *Model, width, height int) string {
	now := time.Now()
	pending := 0
	for _, t := range m.tasks {
		if !t.Done {
			pending++
		}
	}
	heading := styleTitle.Render(fmt.Sprintf(
		"Hoy — %s  ·  Rutinas (%d)  ·  Tareas (%d/%d pendientes)",
		now.Format("Mon 2 Jan"),
		len(m.rutinas), pending, len(m.tasks),
	))

	syncLine := ""
	if m.lastSync != "" {
		syncLine = styleMuted.Render("  ↓ última sync: " + m.lastSync)
	}

	hint := styleMuted.Render("  x: marcar  dd: borrar  e: editar  a: tarea  :rutina texto | freq")

	items := m.hoyItems()
	if len(items) == 0 {
		lines := []string{heading, ""}
		if syncLine != "" {
			lines = append(lines, syncLine, "")
		}
		lines = append(lines, styleMuted.Render("  Sin contenido. Usa :add texto o :rutina texto | diario"), "", hint)
		return strings.Join(lines, "\n")
	}

	freqColW := 16
	textColW := width - freqColW - 10
	if textColW < 20 {
		textColW = 20
	}

	var lines []string
	for i, item := range items {
		if item.isHeader {
			lines = append(lines, "", styleHeader.Render("  "+item.text))
			continue
		}

		selected := i == m.hoyCursor

		switch {
		case item.isEvent:
			text := "  ◆ " + item.text
			if selected {
				lines = append(lines, styleSelected.Render(text))
			} else {
				lines = append(lines, styleMuted.Render(text))
			}
		case item.isRutina:
			text := truncate(item.text, textColW)
			freq := styleMuted.Render(item.freq)
			pad := strings.Repeat(" ", max(1, textColW-lipgloss.Width(text)))
			if selected {
				lines = append(lines, styleSelected.Render("  "+truncate(item.text, textColW+freqColW)))
			} else {
				lines = append(lines, styleNormal.Render("  "+text)+pad+freq)
			}
		default:
			check := "[ ]"
			if item.done {
				check = "[x]"
			}
			text := fmt.Sprintf("  %s %s", check, item.text)
			if selected {
				lines = append(lines, styleSelected.Render(text))
			} else if item.done {
				lines = append(lines, styleDone.Render(text))
			} else {
				lines = append(lines, styleNormal.Render(text))
			}
		}
	}

	headerLines := []string{heading, ""}
	if syncLine != "" {
		headerLines = append(headerLines, syncLine, "")
	}
	extraLines := 3 + len(headerLines)
	available := height - extraLines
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

	return strings.Join(append(headerLines, append(lines[start:end], "", hint)...), "\n")
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-1] + "…"
}

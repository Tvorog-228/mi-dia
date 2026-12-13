package ui

import (
	"fmt"
	"strings"
)

func renderTareas(m *Model, width, height int) string {
	pending := 0
	for _, t := range m.tasks {
		if !t.Done {
			pending++
		}
	}

	heading := styleTitle.Render(
		fmt.Sprintf("Tareas  (%d total, %d pendientes)", len(m.tasks), pending),
	)
	hint := styleMuted.Render("  x: marcar  dd: borrar  e: editar en nvim  :add texto")

	if len(m.tasks) == 0 {
		return strings.Join([]string{
			heading, "",
			styleMuted.Render("  Sin tareas. Usa :add texto para añadir una."),
			"", hint,
		}, "\n")
	}

	var lines []string
	for i, t := range m.tasks {
		check := "[ ]"
		if t.Done {
			check = "[x]"
		}
		meta := ""
		if t.Date != "" {
			meta += "  " + styleMuted.Render("@"+t.Date)
		}
		if t.Project != "" {
			meta += "  " + styleAccent.Render("#"+t.Project)
		}
		text := fmt.Sprintf("  %s %s%s", check, t.Text, meta)
		if i == m.tareasCursor {
			lines = append(lines, styleSelected.Render(fmt.Sprintf("  %s %s", check, t.Text))+meta)
		} else if t.Done {
			lines = append(lines, styleDone.Render(text))
		} else {
			lines = append(lines, styleNormal.Render(text))
		}
	}

	// Apply scroll
	available := height - 4
	if available < 1 {
		available = 1
	}
	start := m.tareasOffset
	end := start + available
	if end > len(lines) {
		end = len(lines)
	}
	if start > len(lines) {
		start = 0
	}
	visible := lines[start:end]

	return strings.Join(append([]string{heading, ""}, append(visible, "", hint)...), "\n")
}

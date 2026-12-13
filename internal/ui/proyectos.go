package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func renderProyectos(m *Model, width, height int) string {
	heading := styleTitle.Render("Proyectos")
	hint := styleMuted.Render("  e: abrir README  :new proyecto nombre")

	if len(m.projects) == 0 {
		return strings.Join([]string{
			heading, "",
			styleMuted.Render("  Sin proyectos. Usa :new proyecto nombre para crear uno."),
			"", hint,
		}, "\n")
	}

	// Split: left panel (project list) + right panel (README preview)
	leftW := 24
	if width < 50 {
		leftW = width / 3
	}
	rightW := width - leftW - 3

	// Left: project list
	var leftLines []string
	for i, p := range m.projects {
		label := fmt.Sprintf("  %s", p)
		if len(label) > leftW-1 {
			label = label[:leftW-1]
		}
		if i == m.projCursor {
			leftLines = append(leftLines, styleSelected.Width(leftW).Render(label))
		} else {
			leftLines = append(leftLines, styleNormal.Render(label))
		}
	}

	// Right: README preview
	readmeLines := strings.Split(m.projReadme, "\n")
	var rightLines []string
	for _, l := range readmeLines {
		if len(l) > rightW {
			l = l[:rightW]
		}
		rightLines = append(rightLines, l)
	}

	contentH := height - 3
	if contentH < 1 {
		contentH = 1
	}

	// Pad both sides to contentH
	for len(leftLines) < contentH {
		leftLines = append(leftLines, strings.Repeat(" ", leftW))
	}
	for len(rightLines) < contentH {
		rightLines = append(rightLines, "")
	}
	leftLines = leftLines[:contentH]
	rightLines = rightLines[:contentH]

	sep := styleMuted.Render("│")
	var rows []string
	for i := 0; i < contentH; i++ {
		left := leftLines[i]
		// Pad left line to leftW
		padded := left + strings.Repeat(" ", max(0, leftW-lipgloss.Width(left)))
		rows = append(rows, padded+" "+sep+" "+rightLines[i])
	}

	return strings.Join(append([]string{heading, ""}, append(rows, "", hint)...), "\n")
}

package data

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func TodayDiarioPath(diarioDir string) string {
	now := time.Now()
	year := fmt.Sprintf("%d", now.Year())
	filename := now.Format("2006-01-02") + ".md"
	return filepath.Join(diarioDir, year, filename)
}

func EnsureTodayDiario(diarioDir string, rutinas []Rutina, tasks []Task, events []Event) (string, error) {
	path := TodayDiarioPath(diarioDir)
	if _, err := os.Stat(path); err == nil {
		return path, nil
	}

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return "", err
	}

	now := time.Now()
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# %s\n\n", now.Format("2 January 2006")))

	if len(rutinas) > 0 {
		sb.WriteString("## Rutinas\n\n")
		for _, r := range rutinas {
			sb.WriteString(fmt.Sprintf("- [ ] %s\n", r.Text))
		}
		sb.WriteString("\n")
	}

	if len(tasks) > 0 {
		sb.WriteString("## Tareas de hoy\n\n")
		for _, t := range tasks {
			check := " "
			if t.Done {
				check = "x"
			}
			sb.WriteString(fmt.Sprintf("- [%s] %s\n", check, t.Text))
		}
		sb.WriteString("\n")
	}

	if len(events) > 0 {
		sb.WriteString("## Eventos\n\n")
		for _, e := range events {
			if e.Time != "" {
				sb.WriteString(fmt.Sprintf("- %s %s\n", e.Time, e.Text))
			} else {
				sb.WriteString(fmt.Sprintf("- %s\n", e.Text))
			}
		}
		sb.WriteString("\n")
	}

	sb.WriteString("## Notas\n\n")

	return path, os.WriteFile(path, []byte(sb.String()), 0644)
}

package data

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// WeekNoteFile returns the path for the note of the ISO week containing t.
// Format: YYYY-WNN.md  (e.g. 2026-W51.md)
func WeekNoteFile(dir string, t time.Time) string {
	year, week := t.ISOWeek()
	return filepath.Join(dir, fmt.Sprintf("%04d-W%02d.md", year, week))
}

// LoadWeekNote reads the note file for the week containing t.
// Returns "" if the file doesn't exist.
func LoadWeekNote(dir string, t time.Time) string {
	b, err := os.ReadFile(WeekNoteFile(dir, t))
	if err != nil {
		return ""
	}
	return string(b)
}

package data

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Rutina struct {
	Line int
	Text string
	Freq string // "diario", "lun mie vie", "dia 1", etc.
}

func LoadRutinas(path string) ([]Rutina, error) {
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var rutinas []Rutina
	lineNum := 0
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "- ") {
			continue
		}
		line = line[2:]
		parts := strings.SplitN(line, " | ", 2)
		r := Rutina{Line: lineNum, Text: strings.TrimSpace(parts[0])}
		if len(parts) == 2 {
			r.Freq = strings.TrimSpace(parts[1])
		}
		rutinas = append(rutinas, r)
	}
	return rutinas, scanner.Err()
}

func TodayRutinas(rutinas []Rutina) []Rutina {
	now := time.Now()
	weekday := strings.ToLower(now.Weekday().String()[:3])
	esDay := map[string]string{
		"mon": "lun", "tue": "mar", "wed": "mie",
		"thu": "jue", "fri": "vie", "sat": "sab", "sun": "dom",
	}[weekday]

	var out []Rutina
	for _, r := range rutinas {
		if rutinaApplies(r.Freq, esDay, now.Day()) {
			out = append(out, r)
		}
	}
	return out
}

func rutinaApplies(freq, esDay string, dayOfMonth int) bool {
	freq = strings.ToLower(strings.TrimSpace(freq))
	switch freq {
	case "diario", "daily", "":
		return true
	}
	if strings.HasPrefix(freq, "dia ") {
		d, _ := strconv.Atoi(strings.TrimSpace(freq[4:]))
		return d == dayOfMonth
	}
	return strings.Contains(freq, esDay)
}

func AddRutina(path, text, freq string) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()
	if freq != "" {
		_, err = fmt.Fprintf(f, "- %s | %s\n", text, freq)
	} else {
		_, err = fmt.Fprintf(f, "- %s\n", text)
	}
	return err
}

func DeleteRutinaLine(path string, lineNum int) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	lines := strings.Split(string(b), "\n")
	if lineNum < 1 || lineNum > len(lines) {
		return fmt.Errorf("línea %d fuera de rango", lineNum)
	}
	lines = append(lines[:lineNum-1], lines[lineNum:]...)
	return os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0644)
}

package data

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"time"
)

type Rutina struct {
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
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "- ") {
			continue
		}
		line = line[2:]
		parts := strings.SplitN(line, " | ", 2)
		r := Rutina{Text: strings.TrimSpace(parts[0])}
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

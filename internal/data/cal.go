package data

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
)

type Event struct {
	Date string // YYYY-MM-DD
	Time string // HH:MM or ""
	Text string
}

func LoadCalendario(path string) ([]Event, error) {
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var events []Event
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) < 2 {
			continue
		}
		e := Event{Date: parts[0]}
		rest := parts[1:]
		if len(rest) > 0 && len(rest[0]) == 5 && rest[0][2] == ':' {
			e.Time = rest[0]
			rest = rest[1:]
		}
		e.Text = strings.Join(rest, " ")
		events = append(events, e)
	}
	return events, scanner.Err()
}

func TodayEvents(events []Event) []Event {
	today := time.Now().Format("2006-01-02")
	var out []Event
	for _, e := range events {
		if e.Date == today {
			out = append(out, e)
		}
	}
	return out
}

func MonthEvents(events []Event, year int, month time.Month) []Event {
	prefix := fmt.Sprintf("%04d-%02d-", year, month)
	var out []Event
	for _, e := range events {
		if strings.HasPrefix(e.Date, prefix) {
			out = append(out, e)
		}
	}
	return out
}

// AddEvent appends an event to the calendar file.
// timeStr may be "HH:MM" or "" for no time.
func AddEvent(path, date, timeStr, text string) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()
	if timeStr != "" {
		_, err = fmt.Fprintf(f, "%s %s %s\n", date, timeStr, text)
	} else {
		_, err = fmt.Fprintf(f, "%s %s\n", date, text)
	}
	return err
}

func DayEvents(events []Event, date string) []Event {
	var out []Event
	for _, e := range events {
		if e.Date == date {
			out = append(out, e)
		}
	}
	return out
}

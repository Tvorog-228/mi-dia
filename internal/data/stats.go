package data

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

type StatEntry struct {
	Date  string
	Key   string
	Value float64
}

func LoadStats(statsDir string) ([]StatEntry, error) {
	files, err := filepath.Glob(filepath.Join(statsDir, "*.csv"))
	if err != nil {
		return nil, err
	}
	var all []StatEntry
	for _, f := range files {
		entries, err := loadCSV(f)
		if err != nil {
			continue
		}
		all = append(all, entries...)
	}
	return all, nil
}

func loadCSV(path string) ([]StatEntry, error) {
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.TrimLeadingSpace = true
	var entries []StatEntry
	first := true
	for {
		record, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			continue
		}
		if first {
			first = false
			if len(record) > 0 && strings.ToLower(record[0]) == "fecha" {
				continue
			}
		}
		if len(record) < 3 {
			continue
		}
		val, err := strconv.ParseFloat(strings.TrimSpace(record[2]), 64)
		if err != nil {
			continue
		}
		entries = append(entries, StatEntry{
			Date:  strings.TrimSpace(record[0]),
			Key:   strings.TrimSpace(record[1]),
			Value: val,
		})
	}
	return entries, nil
}

func LogStat(statsDir, key string, value float64) error {
	path := filepath.Join(statsDir, "manual.csv")
	needsHeader := false
	if _, err := os.Stat(path); os.IsNotExist(err) {
		needsHeader = true
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()
	if needsHeader {
		fmt.Fprintln(f, "fecha,clave,valor")
	}
	today := time.Now().Format("2006-01-02")
	fmt.Fprintf(f, "%s,%s,%.2f\n", today, key, value)
	return nil
}

func Last7Days(entries []StatEntry, key string) []StatEntry {
	now := time.Now()
	var out []StatEntry
	for _, e := range entries {
		if e.Key != key {
			continue
		}
		d, err := time.Parse("2006-01-02", e.Date)
		if err != nil {
			continue
		}
		if now.Sub(d) <= 7*24*time.Hour {
			out = append(out, e)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Date < out[j].Date })
	return out
}

func UniqueKeys(entries []StatEntry) []string {
	seen := map[string]bool{}
	var keys []string
	for _, e := range entries {
		if !seen[e.Key] {
			seen[e.Key] = true
			keys = append(keys, e.Key)
		}
	}
	sort.Strings(keys)
	return keys
}

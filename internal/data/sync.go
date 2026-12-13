package data

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// SyncResult summarises what ProcessSyncDir did.
type SyncResult struct {
	Processed int
	Skipped   int
	Errors    []string
}

// ProcessSyncDir reads every .json and .csv in inputDir, appends the data to
// statsDir/salud.csv, moves processed files to processedDir, and writes a
// timestamp to lastSyncFile so the UI can show "última sincronización: …".
func ProcessSyncDir(inputDir, processedDir, statsDir, lastSyncFile string) (SyncResult, error) {
	files, err := os.ReadDir(inputDir)
	if os.IsNotExist(err) {
		return SyncResult{}, nil
	}
	if err != nil {
		return SyncResult{}, err
	}

	if err := os.MkdirAll(processedDir, 0755); err != nil {
		return SyncResult{}, err
	}

	var result SyncResult
	for _, f := range files {
		if f.IsDir() {
			continue
		}
		name := f.Name()
		path := filepath.Join(inputDir, name)

		var entries []StatEntry
		var parseErr error
		switch strings.ToLower(filepath.Ext(name)) {
		case ".json":
			entries, parseErr = parseSyncJSON(path)
		case ".csv":
			entries, parseErr = loadCSV(path)
		default:
			continue
		}

		if parseErr != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("%s: %v", name, parseErr))
			result.Skipped++
			continue
		}

		if err := appendToCSV(filepath.Join(statsDir, "salud.csv"), entries); err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("%s: %v", name, err))
			result.Skipped++
			continue
		}

		// Move to processed/
		dst := filepath.Join(processedDir, name)
		if err := os.Rename(path, dst); err != nil {
			// Rename fails across filesystems (e.g. Dropbox on a separate mount);
			// fall back to copy + delete.
			if copyErr := copyFile(path, dst); copyErr == nil {
				os.Remove(path)
			}
		}
		result.Processed++
	}

	if result.Processed > 0 {
		ts := time.Now().Format("2006-01-02 15:04")
		os.WriteFile(lastSyncFile, []byte(ts), 0644)
	}

	return result, nil
}

// LastSyncTime returns the timestamp written by ProcessSyncDir, or "".
func LastSyncTime(lastSyncFile string) string {
	b, err := os.ReadFile(lastSyncFile)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// parseSyncJSON accepts the flat JSON the iOS Shortcut produces:
//
//	{ "fecha": "2026-12-13", "pasos": 8421, "sueno_h": 7.2, ... }
//
// Every numeric key except "fecha" becomes a StatEntry.
func parseSyncJSON(path string) ([]StatEntry, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var raw map[string]any
	if err := json.Unmarshal(b, &raw); err != nil {
		return nil, err
	}

	fecha, _ := raw["fecha"].(string)
	if fecha == "" {
		fecha = time.Now().Format("2006-01-02")
	}

	var entries []StatEntry
	for k, v := range raw {
		if k == "fecha" {
			continue
		}
		var val float64
		switch n := v.(type) {
		case float64:
			val = n
		case int:
			val = float64(n)
		default:
			continue
		}
		entries = append(entries, StatEntry{Date: fecha, Key: k, Value: val})
	}
	return entries, nil
}

func appendToCSV(path string, entries []StatEntry) error {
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
	for _, e := range entries {
		fmt.Fprintf(f, "%s,%s,%.2f\n", e.Date, e.Key, e.Value)
	}
	return nil
}

func copyFile(src, dst string) error {
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, b, 0644)
}

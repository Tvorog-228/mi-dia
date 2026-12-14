package config

import (
	"os"
	"path/filepath"
)

type Config struct {
	MainDir     string
	TodoFile    string
	RutinasFile string
	CalFile     string
	DiarioDir   string
	ProjectsDir string
	StatsDir    string
	SemanasDir  string // ~/main/semanas — notas semanales
	// Dropbox sync: el Shortcut de iOS deposita JSONs aquí, dia los importa
	SyncInDir    string // ~/Dropbox/Apps/mi-dia/entrada  (o $DIA_SYNC_DIR)
	SyncDoneDir  string // ~/Dropbox/Apps/mi-dia/procesado
	LastSyncFile string // ~/main/sync/.last_sync
}

func New() *Config {
	home, _ := os.UserHomeDir()
	main := filepath.Join(home, "main")

	syncIn := os.Getenv("DIA_SYNC_DIR")
	if syncIn == "" {
		syncIn = filepath.Join(home, "Dropbox", "Apps", "mi-dia", "entrada")
	}
	syncDone := filepath.Join(filepath.Dir(syncIn), "procesado")

	return &Config{
		MainDir:      main,
		TodoFile:     filepath.Join(main, "todo.md"),
		RutinasFile:  filepath.Join(main, "rutinas.md"),
		CalFile:      filepath.Join(main, "calendario.md"),
		DiarioDir:    filepath.Join(main, "diario"),
		ProjectsDir:  filepath.Join(main, "projects"),
		StatsDir:     filepath.Join(main, "stats"),
		SemanasDir:   filepath.Join(main, "semanas"),
		SyncInDir:    syncIn,
		SyncDoneDir:  syncDone,
		LastSyncFile: filepath.Join(main, "sync", ".last_sync"),
	}
}

func (c *Config) EnsureDirs() error {
	for _, d := range []string{
		c.MainDir, c.DiarioDir, c.ProjectsDir, c.StatsDir, c.SemanasDir,
		filepath.Join(c.MainDir, "sync"),
	} {
		if err := os.MkdirAll(d, 0755); err != nil {
			return err
		}
	}
	return nil
}

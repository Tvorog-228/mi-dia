package ui

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"mi-dia/internal/config"
	"mi-dia/internal/data"
)

type Tab int

const (
	TabHoy Tab = iota
	TabTareas
	TabProyectos
	TabCalendario
	TabStats
)

var tabNames = []string{"Hoy", "Tareas", "Proyectos", "Calendario", "Stats"}

type editorFinishedMsg struct{ err error }

type Model struct {
	cfg    *config.Config
	tab    Tab
	width  int
	height int

	tasks   []data.Task
	rutinas []data.Rutina
	events  []data.Event
	stats   []data.StatEntry

	projects   []string
	projReadme string

	hoyCursor    int
	hoyOffset    int
	tareasCursor int
	tareasOffset int
	projCursor   int
	calCursor    int // 1-based day in selected month
	statsCursor  int

	calYear  int
	calMonth time.Month

	cmdMode  bool
	cmdInput textinput.Model

	lastKey  string
	status   string
	errMsg   string
	lastSync string // timestamp of last Dropbox import
}

func New(cfg *config.Config) Model {
	ti := textinput.New()
	ti.Prompt = ":"
	ti.CharLimit = 200

	now := time.Now()
	m := Model{
		cfg:       cfg,
		cmdInput:  ti,
		calYear:   now.Year(),
		calMonth:  now.Month(),
		calCursor: now.Day(),
	}
	// Auto-import any pending Dropbox files before loading data
	m.runSync()
	m.loadAll()
	return m
}

func (m *Model) runSync() {
	result, err := data.ProcessSyncDir(
		m.cfg.SyncInDir,
		m.cfg.SyncDoneDir,
		m.cfg.StatsDir,
		m.cfg.LastSyncFile,
	)
	if err != nil {
		m.errMsg = "sync: " + err.Error()
		return
	}
	if result.Processed > 0 {
		m.status = fmt.Sprintf("sync: %d archivo(s) importados", result.Processed)
	}
	m.lastSync = data.LastSyncTime(m.cfg.LastSyncFile)
}

func (m *Model) loadAll() {
	tasks, err := data.LoadTasks(m.cfg.TodoFile)
	if err != nil {
		m.errMsg = err.Error()
	} else {
		m.tasks = tasks
	}

	rutinas, err := data.LoadRutinas(m.cfg.RutinasFile)
	if err != nil {
		m.errMsg = err.Error()
	} else {
		m.rutinas = rutinas
	}

	events, err := data.LoadCalendario(m.cfg.CalFile)
	if err != nil {
		m.errMsg = err.Error()
	} else {
		m.events = events
	}

	stats, err := data.LoadStats(m.cfg.StatsDir)
	if err != nil {
		m.errMsg = err.Error()
	} else {
		m.stats = stats
	}

	m.loadProjects()
	m.lastSync = data.LastSyncTime(m.cfg.LastSyncFile)

	todayRutinas := data.TodayRutinas(m.rutinas)
	todayTasks := data.TodayTasks(m.tasks)
	todayEvents := data.TodayEvents(m.events)
	if _, err := data.EnsureTodayDiario(m.cfg.DiarioDir, todayRutinas, todayTasks, todayEvents); err != nil {
		m.errMsg = err.Error()
	}
}

func (m *Model) loadProjects() {
	entries, err := os.ReadDir(m.cfg.ProjectsDir)
	if err != nil {
		return
	}
	m.projects = nil
	for _, e := range entries {
		if e.IsDir() {
			m.projects = append(m.projects, e.Name())
		}
	}
	m.loadProjectReadme()
}

func (m *Model) loadProjectReadme() {
	if len(m.projects) == 0 || m.projCursor >= len(m.projects) {
		m.projReadme = ""
		return
	}
	name := m.projects[m.projCursor]
	b, err := os.ReadFile(filepath.Join(m.cfg.ProjectsDir, name, "README.md"))
	if err != nil {
		m.projReadme = styleMuted.Render("(sin README)")
		return
	}
	m.projReadme = string(b)
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case editorFinishedMsg:
		m.loadAll()
		m.status = "recargado"
		return m, nil

	case tea.KeyMsg:
		if m.cmdMode {
			return m.updateCmd(msg)
		}
		return m.updateKey(msg)
	}
	return m, nil
}

func (m Model) updateKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	m.errMsg = ""
	m.status = ""

	if key == "d" && m.lastKey == "d" {
		m.lastKey = ""
		return m.deleteSelected()
	}
	m.lastKey = key

	switch key {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "1":
		m.tab = TabHoy
	case "2":
		m.tab = TabTareas
	case "3":
		m.tab = TabProyectos
	case "4":
		m.tab = TabCalendario
	case "5":
		m.tab = TabStats
	case ":":
		m.cmdMode = true
		m.cmdInput.Reset()
		m.cmdInput.Focus()
		return m, textinput.Blink
	case "r":
		m.loadAll()
		m.status = "datos recargados"
	case "j", "down":
		m.moveCursor(1)
	case "k", "up":
		m.moveCursor(-1)
	case "g":
		m.setCursorEdge(false)
	case "G":
		m.setCursorEdge(true)
	case "x", " ":
		return m.toggleSelected()
	case "e":
		return m.openInEditor()
	}
	return m, nil
}

func (m Model) updateCmd(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.cmdMode = false
		return m, nil
	case "enter":
		cmd := strings.TrimSpace(m.cmdInput.Value())
		m.cmdMode = false
		return m.execCmd(cmd)
	}
	var cmd tea.Cmd
	m.cmdInput, cmd = m.cmdInput.Update(msg)
	return m, cmd
}

func (m Model) execCmd(input string) (tea.Model, tea.Cmd) {
	parts := strings.Fields(input)
	if len(parts) == 0 {
		return m, nil
	}
	switch parts[0] {
	case "sync":
		m.runSync()
		if m.errMsg == "" && m.status == "" {
			m.status = "sin archivos nuevos en Dropbox"
		}
		m.loadAll()

	case "log":
		if len(parts) < 3 {
			m.errMsg = "uso: :log clave valor"
			return m, nil
		}
		val, err := strconv.ParseFloat(parts[2], 64)
		if err != nil {
			m.errMsg = "valor inválido: " + parts[2]
			return m, nil
		}
		if err := data.LogStat(m.cfg.StatsDir, parts[1], val); err != nil {
			m.errMsg = err.Error()
		} else {
			m.status = fmt.Sprintf("registrado: %s = %.2f", parts[1], val)
			m.loadAll()
		}

	case "new":
		if len(parts) < 3 || parts[1] != "proyecto" {
			m.errMsg = "uso: :new proyecto nombre"
			return m, nil
		}
		name := strings.Join(parts[2:], "-")
		path := filepath.Join(m.cfg.ProjectsDir, name, "README.md")
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			m.errMsg = err.Error()
			return m, nil
		}
		content := fmt.Sprintf("# %s\n\n## Estado\n\nEn progreso\n\n## Próximos pasos\n\n- \n", name)
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			m.errMsg = err.Error()
		} else {
			m.status = "proyecto creado: " + name
			m.loadProjects()
			m.tab = TabProyectos
		}

	case "add":
		text := strings.Join(parts[1:], " ")
		if text == "" {
			m.errMsg = "uso: :add texto de la tarea"
			return m, nil
		}
		if err := data.AddTask(m.cfg.TodoFile, text); err != nil {
			m.errMsg = err.Error()
		} else {
			m.status = "tarea añadida"
			m.loadAll()
			m.tareasCursor = len(m.tasks) - 1
		}

	case "q", "quit":
		return m, tea.Quit

	default:
		m.errMsg = "comando desconocido: " + parts[0]
	}
	return m, nil
}

func (m *Model) moveCursor(delta int) {
	pageSize := max(1, m.height-6)
	switch m.tab {
	case TabHoy:
		items := m.hoyItems()
		m.hoyCursor = clamp(m.hoyCursor+delta, 0, len(items)-1)
		m.hoyOffset = adjustScroll(m.hoyCursor, m.hoyOffset, pageSize)
	case TabTareas:
		m.tareasCursor = clamp(m.tareasCursor+delta, 0, len(m.tasks)-1)
		m.tareasOffset = adjustScroll(m.tareasCursor, m.tareasOffset, pageSize)
	case TabProyectos:
		old := m.projCursor
		m.projCursor = clamp(m.projCursor+delta, 0, len(m.projects)-1)
		if m.projCursor != old {
			m.loadProjectReadme()
		}
	case TabCalendario:
		daysInMonth := daysIn(m.calYear, m.calMonth)
		m.calCursor = clamp(m.calCursor+delta, 1, daysInMonth)
	case TabStats:
		keys := data.UniqueKeys(m.stats)
		m.statsCursor = clamp(m.statsCursor+delta, 0, len(keys)-1)
	}
}

func (m *Model) setCursorEdge(last bool) {
	switch m.tab {
	case TabHoy:
		if last {
			m.hoyCursor = max(0, len(m.hoyItems())-1)
		} else {
			m.hoyCursor = 0
			m.hoyOffset = 0
		}
	case TabTareas:
		if last {
			m.tareasCursor = max(0, len(m.tasks)-1)
		} else {
			m.tareasCursor = 0
			m.tareasOffset = 0
		}
	case TabProyectos:
		if last {
			m.projCursor = max(0, len(m.projects)-1)
		} else {
			m.projCursor = 0
		}
		m.loadProjectReadme()
	case TabStats:
		keys := data.UniqueKeys(m.stats)
		if last {
			m.statsCursor = max(0, len(keys)-1)
		} else {
			m.statsCursor = 0
		}
	}
}

func (m Model) toggleSelected() (tea.Model, tea.Cmd) {
	switch m.tab {
	case TabTareas:
		if len(m.tasks) == 0 {
			return m, nil
		}
		t := m.tasks[m.tareasCursor]
		if err := data.ToggleTask(m.cfg.TodoFile, t.Line); err != nil {
			m.errMsg = err.Error()
		} else {
			m.loadAll()
		}
	case TabHoy:
		items := m.hoyItems()
		if m.hoyCursor >= len(items) {
			return m, nil
		}
		item := items[m.hoyCursor]
		if item.taskLine > 0 {
			if err := data.ToggleTask(m.cfg.TodoFile, item.taskLine); err != nil {
				m.errMsg = err.Error()
			} else {
				m.loadAll()
			}
		}
	}
	return m, nil
}

func (m Model) deleteSelected() (tea.Model, tea.Cmd) {
	if m.tab != TabTareas || len(m.tasks) == 0 {
		return m, nil
	}
	t := m.tasks[m.tareasCursor]
	if err := data.DeleteTaskLine(m.cfg.TodoFile, t.Line); err != nil {
		m.errMsg = err.Error()
	} else {
		m.loadAll()
		m.tareasCursor = clamp(m.tareasCursor, 0, max(0, len(m.tasks)-1))
		m.status = "tarea eliminada"
	}
	return m, nil
}

func (m Model) openInEditor() (tea.Model, tea.Cmd) {
	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = "nvim"
	}
	var path string
	switch m.tab {
	case TabHoy:
		path = data.TodayDiarioPath(m.cfg.DiarioDir)
	case TabProyectos:
		if len(m.projects) == 0 {
			return m, nil
		}
		path = filepath.Join(m.cfg.ProjectsDir, m.projects[m.projCursor], "README.md")
	case TabTareas:
		path = m.cfg.TodoFile
	default:
		return m, nil
	}
	c := exec.Command(editor, path)
	return m, tea.ExecProcess(c, func(err error) tea.Msg {
		return editorFinishedMsg{err}
	})
}

func (m Model) View() string {
	if m.width == 0 {
		return ""
	}

	tabs := m.renderTabs()
	status := m.renderStatus()
	tabH := lipgloss.Height(tabs)
	statusH := lipgloss.Height(status)
	contentH := m.height - tabH - statusH
	if contentH < 1 {
		contentH = 1
	}

	var content string
	switch m.tab {
	case TabHoy:
		content = renderHoy(&m, m.width, contentH)
	case TabTareas:
		content = renderTareas(&m, m.width, contentH)
	case TabProyectos:
		content = renderProyectos(&m, m.width, contentH)
	case TabCalendario:
		content = renderCalendario(&m, m.width, contentH)
	case TabStats:
		content = renderStats(&m, m.width, contentH)
	}

	bot := status
	if m.cmdMode {
		bot = styleCmdBar.Render(":" + m.cmdInput.View())
	}

	return tabs + "\n" + content + "\n" + bot
}

func (m Model) renderTabs() string {
	var parts []string
	for i, name := range tabNames {
		label := fmt.Sprintf("%d:%s", i+1, name)
		if Tab(i) == m.tab {
			parts = append(parts, styleActiveTab.Render(label))
		} else {
			parts = append(parts, styleInactiveTab.Render(label))
		}
	}
	return styleTabBar.Width(m.width).Render(strings.Join(parts, " "))
}

func (m Model) renderStatus() string {
	now := styleMuted.Render(time.Now().Format("Mon 02 Jan 15:04"))
	var msg string
	if m.errMsg != "" {
		msg = styleError.Render("✗ " + m.errMsg)
	} else if m.status != "" {
		msg = styleAccent.Render("✓ " + m.status)
	}
	gap := m.width - lipgloss.Width(msg) - lipgloss.Width(now) - 2
	if gap < 1 {
		gap = 1
	}
	return styleStatusBar.Render(msg + strings.Repeat(" ", gap) + now)
}

func clamp(val, lo, hi int) int {
	if hi < lo {
		return lo
	}
	if val < lo {
		return lo
	}
	if val > hi {
		return hi
	}
	return val
}

func adjustScroll(cursor, offset, pageSize int) int {
	if cursor < offset {
		return cursor
	}
	if cursor >= offset+pageSize {
		return cursor - pageSize + 1
	}
	return offset
}

func daysIn(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.Local).Day()
}

package data

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
)

type Task struct {
	Line    int
	Text    string
	Done    bool
	Date    string // YYYY-MM-DD from @date
	Project string // from #project
}

func LoadTasks(path string) ([]Task, error) {
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var tasks []Task
	lineNum := 0
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		lineNum++
		raw := scanner.Text()
		s := strings.TrimSpace(raw)
		var done bool
		var rest string
		switch {
		case strings.HasPrefix(s, "- [ ] "):
			rest = s[6:]
		case strings.HasPrefix(s, "- [x] "), strings.HasPrefix(s, "- [X] "):
			done = true
			rest = s[6:]
		default:
			continue
		}
		t := Task{Line: lineNum, Done: done}
		var words []string
		for _, w := range strings.Fields(rest) {
			switch {
			case strings.HasPrefix(w, "@"):
				t.Date = w[1:]
			case strings.HasPrefix(w, "#"):
				t.Project = w[1:]
			default:
				words = append(words, w)
			}
		}
		t.Text = strings.Join(words, " ")
		tasks = append(tasks, t)
	}
	return tasks, scanner.Err()
}

func TodayTasks(tasks []Task) []Task {
	today := time.Now().Format("2006-01-02")
	var out []Task
	for _, t := range tasks {
		if t.Date == today {
			out = append(out, t)
		}
	}
	return out
}

func ToggleTask(path string, lineNum int) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	lines := strings.Split(string(b), "\n")
	if lineNum < 1 || lineNum > len(lines) {
		return fmt.Errorf("línea %d fuera de rango", lineNum)
	}
	l := lines[lineNum-1]
	r := strings.NewReplacer("- [ ] ", "- [x] ", "- [x] ", "- [ ] ", "- [X] ", "- [ ] ")
	lines[lineNum-1] = r.Replace(l)
	return os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0644)
}

func AddTask(path, text string) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = fmt.Fprintf(f, "- [ ] %s\n", text)
	return err
}

func DeleteTaskLine(path string, lineNum int) error {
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

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Priority: 0 yok, 1 düşük, 2 orta, 3 yüksek
var Priorities = []string{"", "↓", "*", "!"}
var PriorityNames = []string{"yok", "düşük", "orta", "yüksek"}

type Task struct {
	Text     string `json:"text"`
	Done     bool   `json:"done"`
	Priority int    `json:"priority"`
	Created  string `json:"created"`
}

func nowStr() string { return time.Now().Format("2006-01-02T15:04:05") }

func SeedTasks() []Task {
	now := nowStr()
	return []Task{
		{Text: "Neovim kısayollarını dene: j / k / gg / G", Priority: 2, Created: now},
		{Text: "Space ile görevi tamamla", Priority: 1, Created: now},
		{Text: "`?` tuşuyla tüm kısayolları gör", Created: now},
		{Text: "dd ile sil, u ile geri al", Done: true, Created: now},
	}
}

func DefaultDataPath() string {
	if v := os.Getenv("TODO_FILE"); v != "" {
		return expandHome(v)
	}
	base := os.Getenv("XDG_DATA_HOME")
	if base == "" {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(base, "todo-terminal", "todos.json")
}

func expandHome(p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") {
		home, _ := os.UserHomeDir()
		if len(p) == 1 {
			return home
		}
		return filepath.Join(home, p[2:])
	}
	return p
}

type Store struct {
	Path  string
	Tasks []Task
}

func NewStore(path string) *Store {
	if path == "" {
		path = DefaultDataPath()
	}
	s := &Store{Path: path}
	s.Load()
	return s
}

func (s *Store) Load() {
	data, err := os.ReadFile(s.Path)
	if err != nil {
		s.Tasks = SeedTasks()
		s.Save()
		return
	}
	var raw []Task
	if err := json.Unmarshal(data, &raw); err != nil {
		s.Tasks = nil
		return
	}
	s.Tasks = nil
	for _, t := range raw {
		if strings.TrimSpace(t.Text) != "" {
			s.Tasks = append(s.Tasks, t)
		}
	}
}

func (s *Store) Save() {
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o755); err != nil {
		return
	}
	data, err := json.MarshalIndent(s.Tasks, "", "  ")
	if err != nil {
		return
	}
	tmp := s.Path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o644); err != nil {
		return
	}
	_ = os.Rename(tmp, s.Path)
}

// visOf: mode 0=tümü, 1=aktif, 2=bitti → görünen görevler (gerçek indexleriyle)
type visItem struct {
	Index int
	Task  *Task
}

func visOf(tasks []Task, mode int, query string) []visItem {
	q := strings.ToLower(query)
	var out []visItem
	for i := range tasks {
		t := &tasks[i]
		if mode == 1 && t.Done {
			continue
		}
		if mode == 2 && !t.Done {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(t.Text), q) {
			continue
		}
		out = append(out, visItem{Index: i, Task: t})
	}
	return out
}

package store

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/akamusti/todo/internal/i18n"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// Priority: 0 yok, 1 düşük, 2 orta, 3 yüksek
var Priorities = []string{"", "↓", "*", "!"}

type Task struct {
	Text     string `json:"text"`
	Done     bool   `json:"done"`
	Priority int    `json:"priority"`
	Created  string `json:"created"`
	Due      string `json:"due,omitempty"` // YYYY-MM-DD veya boş (tarihsiz)
}

// SanitizeText kontrol karakterlerini (ESC, newline, tab...) boşlukla değiştirir.
// Görev metni terminale ham basıldığı için bunlar arayüzü bozabilir/ele geçirebilir.
func SanitizeText(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			b.WriteRune(' ')
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func NowStr() string { return time.Now().Format("2006-01-02T15:04:05") }

func SeedTasks() []Task {
	now := NowStr()
	nowT := time.Now()
	today := nowT.Format("2006-01-02")
	tomorrow := nowT.AddDate(0, 0, 1).Format("2006-01-02")
	if i18n.LangCode() == "en" {
		return []Task{
			{Text: "Try the Neovim shortcuts: j / k / gg / G", Priority: 2, Created: now, Due: today},
			{Text: "Press `?` to see all shortcuts", Created: now},
			{Text: "dd to delete, u to undo", Done: true, Created: now},
		}
	}
	return []Task{
		{Text: "Neovim kısayollarını dene: j / k / gg / G", Priority: 2, Created: now, Due: today},
		{Text: "Space ile görevi tamamla", Priority: 1, Created: now, Due: tomorrow},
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
	Path       string
	Tasks      []Task
	lockFile   *os.File
	loadedHash []byte // son yüklediğimiz/kaydettiğimiz içeriğin hash'i (dış değişiklik algısı)
}

// Lock veri dosyası için özel (exclusive) kilit alır. Aynı anda ikinci
// bir örnek açılırsa görevler birbirinin üstüne yazamaz.
func (s *Store) Lock() error {
	if s.lockFile != nil {
		return nil
	}
	f, err := os.OpenFile(s.Path+".lock", os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = f.Close()
		return err
	}
	s.lockFile = f
	return nil
}

func (s *Store) Unlock() {
	if s.lockFile != nil {
		_ = syscall.Flock(int(s.lockFile.Fd()), syscall.LOCK_UN)
		_ = s.lockFile.Close()
		s.lockFile = nil
	}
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
		s.Tasks = []Task{}
		if os.IsNotExist(err) {
			// Dosya gerçekten yoksa örnek görevlerle başlat.
			// Diğer okuma hatalarında dosyaya DOKUNMA (veri kaybı olurdu).
			s.Tasks = SeedTasks()
			_ = s.Save()
		}
		return
	}
	s.loadBytes(data)
}

// loadBytes ham JSON'u görevlere çevirir ve hash'i günceller.
func (s *Store) loadBytes(data []byte) {
	h := sha256.Sum256(data)
	s.loadedHash = h[:]
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF}) // UTF-8 BOM (Windows editörleri)
	var raw []Task
	if err := json.Unmarshal(data, &raw); err != nil {
		s.Tasks = []Task{}
		// Bozuk dosyayı ilk kayıtta ezmeden önce .bak olarak yedekle (varsa ezme).
		bak := s.Path + ".bak"
		if _, statErr := os.Stat(bak); os.IsNotExist(statErr) {
			_ = os.WriteFile(bak, data, 0o644)
		}
		return
	}
	s.Tasks = []Task{}
	for _, t := range raw {
		t.Text = SanitizeText(t.Text)
		if strings.TrimSpace(t.Text) != "" {
			// Bozuk/elle yazılmış dosyalarda önceliği aralığa çek
			// (aralık dışı değer Priorities[] erişiminde panic yapardı).
			if t.Priority < 0 {
				t.Priority = 0
			}
			if t.Priority > 3 {
				t.Priority = 3
			}
			if strings.TrimSpace(t.Due) != "" {
				if parsed, err := parseDateLenient(t.Due); err == nil {
					t.Due = parsed.Format("2006-01-02")
				} else {
					t.Due = ""
				}
			}
			s.Tasks = append(s.Tasks, t)
		}
	}
}

func (s *Store) Save() error {
	// Dış değişiklik kontrolü: dosya son yüklediğimizden beri değiştiyse
	// üzerine yazma; disktekini yükleyip çakışmayı bildir.
	if cur, err := os.ReadFile(s.Path); err == nil {
		if s.loadedHash != nil {
			h := sha256.Sum256(cur)
			if !bytes.Equal(h[:], s.loadedHash) {
				s.loadBytes(cur)
				return fmt.Errorf("%s", i18n.S.ErrExternalChange)
			}
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o755); err != nil {
		return err
	}
	tasks := s.Tasks
	if tasks == nil {
		tasks = []Task{} // boş liste "[]" yazılsın, "null" değil
	}
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}
	// Symlink verilmişse linkin kendisini değil hedefi değiştir
	// (dotfiles düzeni bozulmasın).
	target := resolveSaveTarget(s.Path)
	tmp := target + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, target); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	h := sha256.Sum256(append(data, '\n'))
	s.loadedHash = h[:]
	return nil
}

// visOf: mode 0=tümü, 1=aktif, 2=bitti → görünen görevler (gerçek indexleriyle)
type VisibleItem struct {
	Index int
	Task  *Task
}

// parseDateLenient: YYYY-MM-DD ve tek haneli varyantları (2026-2-7) kabul eder.
func parseDateLenient(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if t, err := time.Parse("2006-01-02", s); err == nil {
		return t, nil
	}
	return time.Parse("2006-1-2", s)
}

// ParseDue: "today|bugün|tomorrow|yarın|YYYY-MM-DD" -> YYYY-MM-DD
func ParseDue(s string, today time.Time) (string, bool) {
	v := strings.ToLower(strings.TrimSpace(s))
	v = strings.TrimPrefix(v, "@")
	switch v {
	case "today", "bugün", "bugun":
		return today.Format("2006-01-02"), true
	case "tomorrow", "yarın", "yarin":
		return today.AddDate(0, 0, 1).Format("2006-01-02"), true
	}
	if parsed, err := parseDateLenient(v); err == nil {
		return parsed.Format("2006-01-02"), true
	}
	return "", false
}

// DueSuffix: liste görünümünde tarih etiketi (" · bugün", " · yarın", " · !20.12" gecikmiş).
func DueSuffix(due string, done bool, today time.Time) string {
	if due == "" {
		return ""
	}
	t, err := parseDateLenient(due)
	if err != nil {
		return ""
	}
	due = t.Format("2006-01-02")
	label := t.Format("02.01")
	if t.Year() != today.Year() {
		label = t.Format("02.01.2006")
	}
	todayStr := today.Format("2006-01-02")
	switch {
	case due == todayStr:
		return " · " + i18n.S.DueToday
	case due == today.AddDate(0, 0, 1).Format("2006-01-02"):
		return " · " + i18n.S.DueTomorrow
	case due < todayStr && !done:
		return " · !" + label
	default:
		return " · " + label
	}
}

func VisibleTasks(tasks []Task, mode int, query string) []VisibleItem {
	q := i18n.Fold(query)
	nowT := time.Now()
	todayStr := nowT.Format("2006-01-02")
	tomorrowStr := nowT.AddDate(0, 0, 1).Format("2006-01-02")
	var out []VisibleItem
	for i := range tasks {
		t := &tasks[i]
		if mode == 1 && t.Done {
			continue
		}
		if mode == 2 && !t.Done {
			continue
		}
		// Tarih görünümleri (3=Bugün/Adı geçen gün dahil gecikenler, 4=Yarın, 5=Gecikmiş): yalnızca bitmemişler
		if mode == 3 && (t.Done || t.Due == "" || t.Due > todayStr) {
			continue
		}
		if mode == 4 && (t.Done || t.Due != tomorrowStr) {
			continue
		}
		if mode == 5 && (t.Done || t.Due == "" || t.Due >= todayStr) {
			continue
		}
		if q != "" && !strings.Contains(i18n.Fold(t.Text), q) {
			continue
		}
		out = append(out, VisibleItem{Index: i, Task: t})
	}
	return out
}

// resolveSaveTarget kayıt hedefini çözer: symlink varsa hedefini (dangling olsa bile).
func resolveSaveTarget(path string) string {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return resolved
	}
	if target, err := os.Readlink(path); err == nil {
		if filepath.IsAbs(target) {
			return target
		}
		return filepath.Join(filepath.Dir(path), target)
	}
	return path
}

package main

import (
	"strconv"
	"strings"
)

// Tuş olayları (terminal katmanı byte'ları bunlara çevirir)
type KeyType int

const (
	KeyRune KeyType = iota
	KeyUp
	KeyDown
	KeyLeft
	KeyRight
	KeyEnter
	KeyEsc
	KeyTab
	KeyBacktab
	KeyBackspace
	KeyDelete
	KeyHome
	KeyEnd
	KeyPgUp
	KeyPgDn
	KeyCtrlC
	KeyCtrlD
	KeyCtrlU
	KeyCtrlW
	KeyCtrlA
	KeyCtrlE
	KeyCtrlK
)

type Key struct {
	Type KeyType
	Rune rune
}

var ModeNames = []string{"Tümü", "Aktif", "Bitti"}

type App struct {
	Store       *Store
	Cursor      int // görünen listedeki index
	Offset      int
	FilterMode  int
	Query       string
	Count       string // vim sayı öneki, örn "12j"
	Pending     string // bekleyen tuş: "g" veya "d"
	InputMode   string // "", "add", "edit", "search"
	InputText   []rune
	InputPos    int
	AddBelowIdx int  // add modunda gerçek index (altına eklenecek görev); -1 = sona
	AddAbove    bool // true ise AddBelowIdx'in ÜSTÜNE ekle
	Message     string
	ShowHelp    bool
	UndoStack   [][]Task
	Quit        bool
	TermHeight  int // sayfa hesabı için (0 ise 24 sayılır)
}

func NewApp(s *Store) *App {
	return &App{Store: s, AddBelowIdx: -1, TermHeight: 24}
}

func (a *App) Visible() []visItem { return visOf(a.Store.Tasks, a.FilterMode, a.Query) }

func (a *App) ClampCursor() {
	n := len(a.Visible())
	if n == 0 {
		a.Cursor = 0
	} else if a.Cursor < 0 {
		a.Cursor = 0
	} else if a.Cursor > n-1 {
		a.Cursor = n - 1
	}
}

func (a *App) Current() (visItem, bool) {
	vis := a.Visible()
	a.ClampCursor()
	if len(vis) == 0 {
		return visItem{}, false
	}
	return vis[a.Cursor], true
}

func (a *App) Snapshot() {
	cp := make([]Task, len(a.Store.Tasks))
	copy(cp, a.Store.Tasks)
	a.UndoStack = append(a.UndoStack, cp)
	if len(a.UndoStack) > 50 {
		a.UndoStack = a.UndoStack[1:]
	}
}

func (a *App) Say(msg string) { a.Message = msg }

func (a *App) TakeCount() int {
	n := 1
	if a.Count != "" {
		if v, err := strconv.Atoi(a.Count); err == nil {
			n = v
		}
	}
	a.Count = ""
	return n
}

func (a *App) MoveCursor(delta int) {
	a.ClampCursor()
	a.Cursor += delta
	a.ClampCursor()
}

func (a *App) ToggleCurrent() {
	cur, ok := a.Current()
	if !ok {
		return
	}
	a.Snapshot()
	cur.Task.Done = !cur.Task.Done
	a.Store.Save()
	if cur.Task.Done {
		a.Say("Tamamlandı ✓")
	} else {
		a.Say("Geri alındı")
	}
}

func (a *App) DeleteCurrent() {
	vis := a.Visible()
	if len(vis) == 0 {
		return
	}
	a.Snapshot()
	idx := vis[a.Cursor].Index
	text := vis[a.Cursor].Task.Text
	a.Store.Tasks = append(a.Store.Tasks[:idx], a.Store.Tasks[idx+1:]...)
	a.Store.Save()
	a.ClampCursor()
	a.Say("Silindi: " + text + "  (u = geri al)")
}

func (a *App) MoveTask(delta int) {
	cur, ok := a.Current()
	if !ok {
		return
	}
	target := cur.Index + delta
	if target < 0 || target >= len(a.Store.Tasks) {
		return
	}
	a.Snapshot()
	t := a.Store.Tasks[cur.Index]
	a.Store.Tasks = append(a.Store.Tasks[:cur.Index], a.Store.Tasks[cur.Index+1:]...)
	a.Store.Tasks = append(a.Store.Tasks, Task{})
	copy(a.Store.Tasks[target+1:], a.Store.Tasks[target:])
	a.Store.Tasks[target] = t
	a.Store.Save()
	for pos, it := range a.Visible() {
		if it.Index == target {
			a.Cursor = pos
			break
		}
	}
}

func (a *App) CyclePriority() {
	cur, ok := a.Current()
	if !ok {
		return
	}
	a.Snapshot()
	cur.Task.Priority = (cur.Task.Priority + 1) % 4
	a.Store.Save()
	a.Say("Öncelik: " + PriorityNames[cur.Task.Priority])
}

func (a *App) Undo() {
	if len(a.UndoStack) == 0 {
		a.Say("Geri alınacak işlem yok")
		return
	}
	a.Store.Tasks = a.UndoStack[len(a.UndoStack)-1]
	a.UndoStack = a.UndoStack[:len(a.UndoStack)-1]
	a.Store.Save()
	a.ClampCursor()
	a.Say("Geri alındı (u)")
}

func (a *App) CycleFilter() {
	a.FilterMode = (a.FilterMode + 1) % 3
	a.Cursor, a.Offset = 0, 0
	a.Say([]string{"Tüm görevler", "Sadece aktif", "Sadece bitenler"}[a.FilterMode])
}

func (a *App) StartInput(mode, initial string) {
	a.InputMode = mode
	a.InputText = []rune(initial)
	a.InputPos = len(a.InputText)
	a.AddBelowIdx, a.AddAbove = -1, false
	if mode == "add" {
		if cur, ok := a.Current(); ok {
			a.AddBelowIdx = cur.Index
		}
	}
	a.Say("")
}

func (a *App) SubmitInput() {
	text := strings.TrimSpace(string(a.InputText))
	mode := a.InputMode
	a.InputMode = ""
	if mode == "search" {
		if text != "" {
			a.Query = text
			a.Cursor = 0
			a.Say("Arama: /" + text + "  (Esc ile temizle)")
		}
		return
	}
	if text == "" {
		a.Say("Boş görev eklenmedi")
		return
	}
	if mode == "add" {
		a.Snapshot()
		idx := len(a.Store.Tasks)
		if a.AddBelowIdx >= 0 {
			if a.AddAbove {
				idx = a.AddBelowIdx
			} else {
				idx = a.AddBelowIdx + 1
			}
		}
		if idx < 0 {
			idx = 0
		}
		if idx > len(a.Store.Tasks) {
			idx = len(a.Store.Tasks)
		}
		a.Store.Tasks = append(a.Store.Tasks, Task{})
		copy(a.Store.Tasks[idx+1:], a.Store.Tasks[idx:])
		a.Store.Tasks[idx] = Task{Text: text, Created: nowStr()}
		a.Store.Save()
		if a.FilterMode == 2 {
			a.FilterMode = 0
		}
		for pos, it := range a.Visible() {
			if it.Index == idx {
				a.Cursor = pos
			}
		}
		a.Say("Eklendi")
	} else if mode == "edit" {
		if cur, ok := a.Current(); ok {
			a.Snapshot()
			cur.Task.Text = text
			a.Store.Save()
			a.Say("Güncellendi")
		}
	}
}

func (a *App) HandleInputKey(k Key) {
	switch k.Type {
	case KeyEnter:
		a.SubmitInput()
		return
	case KeyEsc:
		if a.InputMode == "search" {
			a.Query = ""
			a.Cursor = 0
		}
		a.InputMode = ""
		a.Say("")
		return
	case KeyCtrlU:
		a.InputText, a.InputPos = nil, 0
	case KeyCtrlW:
		// önceki kelimeyi sil
		end := a.InputPos
		for end > 0 && a.InputText[end-1] == ' ' {
			end--
		}
		for end > 0 && a.InputText[end-1] != ' ' {
			end--
		}
		a.InputText = append(a.InputText[:end:end], a.InputText[a.InputPos:]...)
		a.InputPos = end
	case KeyCtrlA, KeyHome:
		a.InputPos = 0
	case KeyCtrlE, KeyEnd:
		a.InputPos = len(a.InputText)
	case KeyCtrlK:
		a.InputText = a.InputText[:a.InputPos]
	case KeyBackspace:
		if a.InputPos > 0 {
			a.InputText = append(a.InputText[:a.InputPos-1], a.InputText[a.InputPos:]...)
			a.InputPos--
		}
	case KeyDelete:
		if a.InputPos < len(a.InputText) {
			a.InputText = append(a.InputText[:a.InputPos], a.InputText[a.InputPos+1:]...)
		}
	case KeyLeft:
		if a.InputPos > 0 {
			a.InputPos--
		}
	case KeyRight:
		if a.InputPos < len(a.InputText) {
			a.InputPos++
		}
	case KeyRune:
		if k.Rune == '\r' || k.Rune == '\n' {
			a.SubmitInput()
			return
		}
		if k.Rune >= ' ' {
			a.InputText = append(a.InputText, 0)
			copy(a.InputText[a.InputPos+1:], a.InputText[a.InputPos:])
			a.InputText[a.InputPos] = k.Rune
			a.InputPos++
		}
	}
	if a.InputMode == "search" {
		a.Query = string(a.InputText)
		a.Cursor = 0
	}
}

func (a *App) HandleKey(k Key) {
	if a.ShowHelp {
		a.ShowHelp = false
		return
	}
	if a.InputMode != "" {
		a.HandleInputKey(k)
		return
	}
	if k.Type == KeyCtrlC {
		a.Quit = true
		return
	}

	// Bekleyen tuşlar: gg / dd
	if a.Pending != "" {
		p := a.Pending
		a.Pending = ""
		if p == "g" && k.Type == KeyRune && k.Rune == 'g' {
			a.Cursor = 0
			a.Count = ""
			return
		}
		if p == "d" && k.Type == KeyRune && k.Rune == 'd' {
			for i := 0; i < a.TakeCount(); i++ {
				a.DeleteCurrent()
			}
			return
		}
	}

	// Sayı öneki (3j, 12k ...)
	if k.Type == KeyRune && k.Rune >= '0' && k.Rune <= '9' && (k.Rune != '0' || a.Count != "") {
		a.Count += string(k.Rune)
		return
	}

	visLen := len(a.Visible())
	page := a.TermHeight - 8
	if page < 1 {
		page = 1
	}
	r := k.Rune

	switch {
	case (k.Type == KeyRune && r == 'j') || k.Type == KeyDown:
		a.MoveCursor(a.TakeCount())
	case (k.Type == KeyRune && r == 'k') || k.Type == KeyUp:
		a.MoveCursor(-a.TakeCount())
	case k.Type == KeyRune && r == 'g':
		a.Pending = "g"
	case k.Type == KeyRune && (r == 'G' || r == '$'):
		n := 0
		if a.Count != "" {
			n, _ = strconv.Atoi(a.Count)
		}
		a.Count = ""
		if n > 0 {
			a.Cursor = n - 1
		} else {
			a.Cursor = visLen - 1
		}
		a.ClampCursor()
	case k.Type == KeyRune && r == '0':
		a.Count = ""
		a.Cursor = 0
	case k.Type == KeyRune && r == 'H':
		a.Cursor = 0
		a.TakeCount()
	case k.Type == KeyRune && r == 'M':
		a.Cursor = visLen / 2
		a.ClampCursor()
		a.TakeCount()
	case k.Type == KeyRune && r == 'L':
		a.Cursor = visLen - 1
		a.ClampCursor()
		a.TakeCount()
	case k.Type == KeyCtrlD:
		a.MoveCursor(page / 2)
		a.TakeCount()
	case k.Type == KeyCtrlU:
		a.MoveCursor(-(page / 2))
		a.TakeCount()
	case k.Type == KeyPgDn:
		a.MoveCursor(page)
		a.Count = ""
	case k.Type == KeyPgUp:
		a.MoveCursor(-page)
		a.Count = ""
	case k.Type == KeyRune && (r == ' ' || r == 'x' || r == 'l'):
		a.TakeCount()
		a.ToggleCurrent()
	case k.Type == KeyRight:
		a.TakeCount()
		a.ToggleCurrent()
	case (k.Type == KeyRune && r == 'h') || k.Type == KeyLeft || k.Type == KeyTab || k.Type == KeyBacktab:
		a.TakeCount()
		a.CycleFilter()
	case k.Type == KeyRune && r == 'J':
		a.MoveTask(a.TakeCount())
	case k.Type == KeyRune && r == 'K':
		a.MoveTask(-a.TakeCount())
	case k.Type == KeyRune && r == 'd':
		a.Pending = "d"
	case k.Type == KeyEnter || (k.Type == KeyRune && r == 'e'):
		a.TakeCount()
		if cur, ok := a.Current(); ok && (k.Type == KeyEnter || r == 'e') {
			a.StartInput("edit", cur.Task.Text)
		} else {
			a.StartInput("add", "")
		}
	case k.Type == KeyRune && r == 'O':
		a.TakeCount()
		cur, ok := a.Current()
		a.StartInput("add", "")
		a.AddAbove = true
		if ok {
			a.AddBelowIdx = cur.Index
		}
	case k.Type == KeyRune && (r == 'i' || r == 'a' || r == 'o'):
		a.TakeCount()
		a.StartInput("add", "")
	case k.Type == KeyRune && r == 'p':
		a.TakeCount()
		a.CyclePriority()
	case k.Type == KeyRune && r == 'u':
		a.TakeCount()
		a.Undo()
	case k.Type == KeyRune && r == '/':
		a.TakeCount()
		a.StartInput("search", a.Query)
	case k.Type == KeyRune && r == 'n':
		a.TakeCount()
		a.MoveCursor(1)
	case k.Type == KeyRune && r == 'N':
		a.TakeCount()
		a.MoveCursor(-1)
	case k.Type == KeyRune && r == '?':
		a.ShowHelp = true
		a.TakeCount()
	case k.Type == KeyEsc:
		a.Query = ""
		a.Count = ""
		a.Cursor = 0
		a.Say("")
	case k.Type == KeyRune && r == 'q':
		a.Quit = true
	default:
		a.Count = ""
	}
}

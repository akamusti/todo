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
	KeyCtrlP
	KeyCtrlN
)

type Key struct {
	Type KeyType
	Rune rune
}

var ModeNames = []string{"Tümü", "Aktif", "Bitti"}

type App struct {
	Store              *Store
	Cursor             int // görünen listedeki index
	Offset             int
	FilterMode         int
	Query              string
	PrevQuery          string // arama iptalinde geri yüklenecek sorgu
	Count              string // vim sayı öneki, örn "12j"
	Pending            string // bekleyen tuş: "g" veya "d"
	InputMode          string // "", "add", "edit", "search"
	InputText          []rune
	InputPos           int
	AddBelowIdx        int  // add modunda gerçek index (altına eklenecek görev); -1 = sona
	AddAbove           bool // true ise AddBelowIdx'in ÜSTÜNE ekle
	Message            string
	ShowHelp           bool
	ShowWhichKey       bool
	ConfirmDelete      bool
	PendingDeleteCount int
	PaletteOpen        bool
	PaletteQuery       []rune
	PaletteIndex       int
	UndoStack          [][]Task
	Quit               bool
	TermHeight         int  // sayfa hesabı için (0 ise 24 sayılır)
	Dashboard          bool // LazyVim açılış ekranı (start screen)
	DashIndex          int
}

func NewApp(s *Store) *App {
	return &App{Store: s, AddBelowIdx: -1, TermHeight: 24, Dashboard: true}
}

// Dashboard menüsü (LazyVim/snacks dashboard tarzı)
type DashItem struct {
	Label string
	Hint  string
	ID    string
}

func DashboardItems() []DashItem {
	return []DashItem{
		{"Görevleri aç", "Enter", "open"},
		{"Yeni görev ekle", "i", "add"},
		{"Komut paleti", ":", "palette"},
		{"Ara", "/", "search"},
		{"Which-key kısayolları", "w", "whichkey"},
		{"Yardım", "?", "help"},
		{"Çıkış", "q", "quit"},
	}
}

func (a *App) ExecuteDashboard(id string) {
	switch id {
	case "open":
		a.Dashboard = false
	case "add":
		a.Dashboard = false
		a.StartInput("add", "")
	case "palette":
		a.OpenPalette()
	case "search":
		a.Dashboard = false
		a.StartInput("search", a.Query)
	case "whichkey":
		a.ShowWhichKey = true
	case "help":
		a.ShowHelp = true
	case "quit":
		a.Quit = true
	}
}

func (a *App) HandleDashboardKey(k Key) {
	items := DashboardItems()
	switch {
	case k.Type == KeyDown || (k.Type == KeyRune && k.Rune == 'j'):
		a.DashIndex++
		if a.DashIndex >= len(items) {
			a.DashIndex = 0
		}
	case k.Type == KeyUp || (k.Type == KeyRune && k.Rune == 'k'):
		a.DashIndex--
		if a.DashIndex < 0 {
			a.DashIndex = len(items) - 1
		}
	case k.Type == KeyEnter:
		a.ExecuteDashboard(items[a.DashIndex].ID)
	case k.Type == KeyRune && k.Rune == 'e':
		a.ExecuteDashboard("open")
	case k.Type == KeyRune && k.Rune == 'i':
		a.ExecuteDashboard("add")
	case k.Type == KeyRune && k.Rune == 'q':
		a.Quit = true
	case k.Type == KeyCtrlC:
		a.Quit = true
	case k.Type == KeyRune && k.Rune == '?':
		a.ShowHelp = true
	case k.Type == KeyRune && k.Rune == 'w':
		a.ShowWhichKey = true
	case k.Type == KeyCtrlP || (k.Type == KeyRune && k.Rune == ':'):
		a.OpenPalette()
	case k.Type == KeyRune && k.Rune == '/':
		a.ExecuteDashboard("search")
	case k.Type == KeyRune && k.Rune == 'g':
		a.DashIndex = 0
	case k.Type == KeyRune && k.Rune == 'G':
		a.DashIndex = len(items) - 1
	}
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

// saveOK kaydeder; hata olursa kullanıcıya mesaj basar ve false döner.
func (a *App) saveOK() bool {
	if err := a.Store.Save(); err != nil {
		a.Say("Kaydedilemedi: " + err.Error())
		return false
	}
	return true
}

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
	if !a.saveOK() {
		return
	}
	if cur.Task.Done {
		a.Say("Tamamlandı ✓")
	} else {
		a.Say("Geri alındı")
	}
}

func (a *App) DeleteCurrent() {
	a.Snapshot()
	a.deleteCurrentLocked()
}

// deleteCurrentLocked: snapshot almadan siler (çoklu silmede tek undo için).
func (a *App) deleteCurrentLocked() {
	vis := a.Visible()
	if len(vis) == 0 {
		return
	}
	idx := vis[a.Cursor].Index
	text := vis[a.Cursor].Task.Text
	a.Store.Tasks = append(a.Store.Tasks[:idx], a.Store.Tasks[idx+1:]...)
	if !a.saveOK() {
		return
	}
	a.ClampCursor()
	a.Say("Silindi: " + text + "  (u = geri al)")
}

func (a *App) MoveTask(delta int) {
	cur, ok := a.Current()
	if !ok {
		return
	}
	target := cur.Index + delta
	if target < 0 {
		target = 0
	}
	if target > len(a.Store.Tasks)-1 {
		target = len(a.Store.Tasks) - 1
	}
	if target == cur.Index {
		return
	}
	a.Snapshot()
	t := a.Store.Tasks[cur.Index]
	a.Store.Tasks = append(a.Store.Tasks[:cur.Index], a.Store.Tasks[cur.Index+1:]...)
	a.Store.Tasks = append(a.Store.Tasks, Task{})
	copy(a.Store.Tasks[target+1:], a.Store.Tasks[target:])
	a.Store.Tasks[target] = t
	if !a.saveOK() {
		return
	}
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
	if !a.saveOK() {
		return
	}
	a.Say("Öncelik: " + PriorityNames[cur.Task.Priority])
}

func (a *App) Undo() {
	if len(a.UndoStack) == 0 {
		a.Say("Geri alınacak işlem yok")
		return
	}
	a.Store.Tasks = a.UndoStack[len(a.UndoStack)-1]
	a.UndoStack = a.UndoStack[:len(a.UndoStack)-1]
	if !a.saveOK() {
		return
	}
	a.ClampCursor()
	a.Say("Geri alındı (u)")
}

func (a *App) CycleFilter() {
	a.FilterMode = (a.FilterMode + 1) % 3
	a.Cursor, a.Offset = 0, 0
	a.Say([]string{"Tüm görevler", "Sadece aktif", "Sadece bitenler"}[a.FilterMode])
}

func (a *App) StartInput(mode, initial string) {
	if mode == "search" {
		a.PrevQuery = a.Query
	}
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
		if !a.saveOK() {
			return
		}
		if a.FilterMode == 2 {
			a.FilterMode = 0
		}
		if a.Query != "" && !strings.Contains(strings.ToLower(text), strings.ToLower(a.Query)) {
			a.Query = "" // yeni görev aramayla eşleşmiyor; görünür kalsın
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
			if !a.saveOK() {
				return
			}
			a.Say("Güncellendi")
		}
	}
}

func (a *App) HandleInputKey(k Key) {
	switch k.Type {
	case KeyEnter:
		a.SubmitInput()
		return
	case KeyEsc, KeyCtrlC:
		if a.InputMode == "search" {
			a.Query = a.PrevQuery
			a.ClampCursor()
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

// --- Komut paleti (Telescope tarzı) ---
type PaletteAction struct {
	Title string
	Hint  string
	ID    string
}

func allPaletteActions() []PaletteAction {
	return []PaletteAction{
		{"Yeni görev ekle", "i", "add"},
		{"Görevi düzenle", "e", "edit"},
		{"Tamamla / geri al", "Space", "toggle"},
		{"Görevi sil…", "dd", "delete"},
		{"Önceliği değiştir", "p", "priority"},
		{"Filtre: Tümü", "Tab", "filter0"},
		{"Filtre: Aktif", "Tab", "filter1"},
		{"Filtre: Bitti", "Tab", "filter2"},
		{"En üste git", "gg", "top"},
		{"En alta git", "G", "bottom"},
		{"Ara", "/", "search"},
		{"Yardım", "?", "help"},
		{"Which-key kısayolları", "w", "whichkey"},
		{"Bitmişleri temizle", "", "clear"},
		{"Başlangıç ekranı (dashboard)", "", "dashboard"},
		{"Çıkış", "q", "quit"},
	}
}

func (a *App) PaletteActions() []PaletteAction {
	q := strings.ToLower(string(a.PaletteQuery))
	var out []PaletteAction
	for _, act := range allPaletteActions() {
		if q == "" || fuzzyMatch(q, strings.ToLower(act.Title)) {
			out = append(out, act)
		}
	}
	return out
}

func fuzzyMatch(query, text string) bool {
	qi := 0
	for _, r := range text {
		if qi < len([]rune(query)) && r == []rune(query)[qi] {
			qi++
		}
	}
	return qi >= len([]rune(query))
}

func (a *App) OpenPalette() {
	a.PaletteOpen = true
	a.PaletteQuery = nil
	a.PaletteIndex = 0
}

func (a *App) HandlePaletteKey(k Key) {
	switch k.Type {
	case KeyEsc, KeyCtrlC:
		a.PaletteOpen = false
	case KeyEnter:
		acts := a.PaletteActions()
		a.PaletteOpen = false
		if a.PaletteIndex < 0 || a.PaletteIndex >= len(acts) {
			return
		}
		a.ExecutePalette(acts[a.PaletteIndex].ID)
	case KeyUp:
		if a.PaletteIndex > 0 {
			a.PaletteIndex--
		}
	case KeyDown, KeyCtrlN:
		if a.PaletteIndex < len(a.PaletteActions())-1 {
			a.PaletteIndex++
		}
	case KeyCtrlP:
		if a.PaletteIndex > 0 {
			a.PaletteIndex--
		}
	case KeyCtrlU:
		a.PaletteQuery = nil
		a.PaletteIndex = 0
	case KeyBackspace:
		if len(a.PaletteQuery) > 0 {
			a.PaletteQuery = a.PaletteQuery[:len(a.PaletteQuery)-1]
			a.PaletteIndex = 0
		}
	case KeyRune:
		if k.Rune == '\r' || k.Rune == '\n' {
			a.HandlePaletteKey(Key{Type: KeyEnter})
			return
		}
		if k.Rune >= ' ' {
			a.PaletteQuery = append(a.PaletteQuery, k.Rune)
			a.PaletteIndex = 0
		}
	}
}

func (a *App) ExecutePalette(id string) {
	if id != "help" && id != "whichkey" {
		a.Dashboard = id == "dashboard"
	}
	switch id {
	case "add":
		a.StartInput("add", "")
	case "edit":
		if cur, ok := a.Current(); ok {
			a.StartInput("edit", cur.Task.Text)
		} else {
			a.StartInput("add", "")
		}
	case "toggle":
		a.ToggleCurrent()
	case "delete":
		if _, ok := a.Current(); ok {
			a.PendingDeleteCount = 1
			a.ConfirmDelete = true
		}
	case "priority":
		a.CyclePriority()
	case "filter0", "filter1", "filter2":
		a.FilterMode = int(id[len(id)-1] - '0')
		a.Cursor, a.Offset = 0, 0
		a.Say([]string{"Tüm görevler", "Sadece aktif", "Sadece bitenler"}[a.FilterMode])
	case "top":
		a.Cursor = 0
	case "bottom":
		a.Cursor = len(a.Visible()) - 1
		a.ClampCursor()
	case "search":
		a.StartInput("search", a.Query)
	case "help":
		a.ShowHelp = true
	case "whichkey":
		a.ShowWhichKey = true
	case "clear":
		a.Snapshot()
		n := 0
		var keep []Task
		for _, t := range a.Store.Tasks {
			if t.Done {
				n++
			} else {
				keep = append(keep, t)
			}
		}
		a.Store.Tasks = keep
		if !a.saveOK() {
			return
		}
		a.ClampCursor()
		a.Say(strconv.Itoa(n) + " bitmiş görev temizlendi")
	case "quit":
		a.Quit = true
	}
}

func (a *App) HandleKey(k Key) {
	if a.ShowHelp {
		a.ShowHelp = false
		return
	}
	if a.PaletteOpen {
		a.HandlePaletteKey(k)
		return
	}
	if a.ConfirmDelete {
		switch {
		case k.Type == KeyEnter || (k.Type == KeyRune && (k.Rune == 'y' || k.Rune == 'Y')):
			a.ConfirmDelete = false
			n := a.PendingDeleteCount
			if n < 1 {
				n = 1
			}
			a.Snapshot()
			for i := 0; i < n; i++ {
				a.deleteCurrentLocked()
			}
		case k.Type == KeyEsc || k.Type == KeyCtrlC || (k.Type == KeyRune && (k.Rune == 'n' || k.Rune == 'N')):
			a.ConfirmDelete = false
			a.PendingDeleteCount = 0
			a.Say("Silme iptal edildi")
		}
		return
	}
	if a.ShowWhichKey {
		a.ShowWhichKey = false
		return
	}
	if a.InputMode != "" {
		a.HandleInputKey(k)
		return
	}
	if a.Dashboard {
		a.HandleDashboardKey(k)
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
		if k.Type == KeyEsc {
			return // Esc yalnızca bekleyen tuşu iptal eder
		}
		if p == "g" && k.Type == KeyRune && k.Rune == 'g' {
			if a.Count != "" {
				n, _ := strconv.Atoi(a.Count)
				a.Cursor = n - 1
			} else {
				a.Cursor = 0
			}
			a.Count = ""
			a.ClampCursor()
			return
		}
		if p == "d" && k.Type == KeyRune && k.Rune == 'd' {
			n := a.TakeCount()
			if _, ok := a.Current(); ok {
				a.PendingDeleteCount = n
				a.ConfirmDelete = true // snacks confirm tarzı popup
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
		if visLen > 0 {
			a.Cursor = (a.Cursor + 1) % visLen
		}
	case k.Type == KeyRune && r == 'N':
		a.TakeCount()
		if visLen > 0 {
			a.Cursor = (a.Cursor - 1 + visLen) % visLen
		}
	case k.Type == KeyRune && r == '?':
		a.ShowHelp = true
		a.TakeCount()
	case k.Type == KeyCtrlP || (k.Type == KeyRune && r == ':'):
		a.TakeCount()
		a.OpenPalette()
	case k.Type == KeyRune && r == 'w':
		a.TakeCount()
		a.ShowWhichKey = true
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

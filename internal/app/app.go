package app

import (
	"fmt"
	"github.com/akamusti/todo/internal/i18n"
	"github.com/akamusti/todo/internal/store"
	"strconv"
	"strings"
	"time"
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
	KeyMousePress
	KeyWheelUp
	KeyWheelDown
	KeyPaste
)

type Key struct {
	Type   KeyType
	Rune   rune
	X      int    // mouse: 1-tabanlı sütun
	Y      int    // mouse: 1-tabanlı satır
	Button int    // mouse: 0 sol, 1 orta, 2 sağ
	Text   string // KeyPaste: yapıştırılan metin
}

// DueCustomValue: seçicide "Tarih yaz…" öğesinin işaret değeri (gerçek tarih değil).
const DueCustomValue = "\x00custom"

// DueOption: ekleme/düzenleme popup'ındaki tarih seçeneği.
type DueOption struct {
	Label string
	Value string // YYYY-MM-DD veya "" (yok)
}

type App struct {
	Store                *store.Store
	Cursor               int // görünen listedeki index
	Offset               int
	FilterMode           int
	Query                string
	PrevQuery            string // arama iptalinde geri yüklenecek sorgu
	Count                string // vim sayı öneki, örn "12j"
	Pending              string // bekleyen tuş: "g" veya "d"
	InputMode            string // "", "add", "edit", "search"
	InputText            []rune
	InputPos             int
	AddBelowIdx          int  // add modunda gerçek index (altına eklenecek görev); -1 = sona
	AddAbove             bool // true ise AddBelowIdx'in ÜSTÜNE ekle
	Message              string
	MessageUntil         time.Time
	ShowHelp             bool
	ShowWhichKey         bool
	ShowSettings         bool
	ShowTrouble          bool
	Visual               bool
	VisualAnchor         int
	TroubleIndex         int
	ShowSidebar          bool
	SettingsIndex        int
	ConfirmDelete        bool
	PendingDeleteCount   int
	PendingDeleteIndices []int // görsel aralık silmede gerçek indeksler
	PaletteOpen          bool
	PaletteQuery         []rune
	PaletteIndex         int
	UndoStack            [][]store.Task
	Quit                 bool
	TermHeight           int // sayfa hesabı için (0 ise 24 sayılır)
	InputDueIdx          int
	InputDueTouched      bool
	InputDueOptions      []DueOption
	InputDueCustom       bool
	InputDueValue        string
	InputDueError        string
	savedDueText         []rune
	savedDueIdx          int
	savedDueTouched      bool
	savedDuePos          int
	Dashboard            bool // LazyVim açılış ekranı (start screen)
	DashIndex            int
	CalDate              time.Time
	FilterDate           string
}

func NewApp(s *store.Store) *App {
	return &App{Store: s, AddBelowIdx: -1, TermHeight: 24, Dashboard: true, ShowSidebar: true}
}

func (a *App) Visible() []store.VisibleItem {
	if a.FilterMode == 6 {
		if a.FilterDate == "" {
			return nil
		}
		// Seçili gün görünümü: FilterDate'e due olanlar (bitmişler dahil).
		q := i18n.Fold(a.Query)
		var out []store.VisibleItem
		for i := range a.Store.Tasks {
			t := &a.Store.Tasks[i]
			if t.Due != a.FilterDate {
				continue
			}
			if q != "" && !strings.Contains(i18n.Fold(t.Text), q) {
				continue
			}
			out = append(out, store.VisibleItem{Index: i, Task: t})
		}
		return out
	}
	return store.VisibleTasks(a.Store.Tasks, a.FilterMode, a.Query)
}

func (a *App) ClampCursor() {
	if a.Offset < 0 {
		a.Offset = 0
	}
	n := len(a.Visible())
	if n == 0 {
		a.Cursor = 0
	} else if a.Cursor < 0 {
		a.Cursor = 0
	} else if a.Cursor > n-1 {
		a.Cursor = n - 1
	}
}

func (a *App) Current() (store.VisibleItem, bool) {
	vis := a.Visible()
	a.ClampCursor()
	if len(vis) == 0 {
		return store.VisibleItem{}, false
	}
	return vis[a.Cursor], true
}

func (a *App) Snapshot() {
	cp := make([]store.Task, len(a.Store.Tasks))
	copy(cp, a.Store.Tasks)
	a.UndoStack = append(a.UndoStack, cp)
	if len(a.UndoStack) > 50 {
		a.UndoStack = a.UndoStack[1:]
	}
}

// MessageTTL: bildirim/toast mesajının ekranda kalma süresi.
const MessageTTL = 3 * time.Second

func (a *App) Say(msg string) {
	a.Message = msg
	if msg == "" {
		a.MessageUntil = time.Time{}
	} else {
		a.MessageUntil = time.Now().Add(MessageTTL)
	}
}

// MessageActive: mesaj hâlâ gösterilmeli mi? (süresi dolan toast kendi kendine gider)
func (a *App) MessageActive() bool { return a.MessageActiveAt(time.Now()) }

func (a *App) MessageActiveAt(t time.Time) bool {
	if a.Message == "" {
		return false
	}
	return a.MessageUntil.IsZero() || t.Before(a.MessageUntil)
}

// saveOK kaydeder; hata olursa kullanıcıya mesaj basar ve false döner.
func (a *App) saveOK() bool {
	if err := a.Store.Save(); err != nil {
		a.Say(fmt.Sprintf(i18n.S.SaveFailedFmt, err))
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

// VisualRangeLen: görsel seçim aralığındaki görev sayısı.
func (a *App) VisualRangeLen() int {
	vis := a.Visible()
	if len(vis) == 0 {
		return 0
	}
	lo, hi := a.visualRange()
	return hi - lo + 1
}

func (a *App) visualRange() (int, int) {
	n := len(a.Visible())
	if n == 0 {
		return 0, -1
	}
	a.ClampCursor()
	lo, hi := a.VisualAnchor, a.Cursor
	if lo > hi {
		lo, hi = hi, lo
	}
	if lo < 0 {
		lo = 0
	}
	if hi > n-1 {
		hi = n - 1
	}
	if lo > n-1 {
		lo = n - 1
	}
	return lo, hi
}

func (a *App) toggleRange() {
	vis := a.Visible()
	if len(vis) == 0 {
		return
	}
	lo, hi := a.visualRange()
	a.Snapshot()
	for pos := lo; pos <= hi; pos++ {
		t := vis[pos].Task
		t.Done = !t.Done
	}
	if !a.saveOK() {
		return
	}
	if vis[lo].Task.Done {
		a.Say(i18n.S.MsgDone)
	} else {
		a.Say(i18n.S.MsgReopened)
	}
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
		a.Say(i18n.S.MsgDone)
	} else {
		a.Say(i18n.S.MsgReopened)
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
	a.ClampCursor() // bayat imleç panic yapmasın
	idx := vis[a.Cursor].Index
	text := vis[a.Cursor].Task.Text
	a.Store.Tasks = append(a.Store.Tasks[:idx], a.Store.Tasks[idx+1:]...)
	if !a.saveOK() {
		return
	}
	a.ClampCursor()
	a.Say(fmt.Sprintf(i18n.S.MsgDeletedFmt, text))
}

func (a *App) MoveTask(delta int) {
	// Filtreli görünümde komşu GÖRÜNÜR göreve göre taşı:
	// gizli görevlerin üstüne atlamak görünürde hiçbir şey yapmıyor gibi görünürdü.
	vis := a.Visible()
	if len(vis) == 0 {
		return
	}
	a.ClampCursor()
	targetPos := a.Cursor + delta
	if targetPos < 0 {
		targetPos = 0
	}
	if targetPos > len(vis)-1 {
		targetPos = len(vis) - 1
	}
	if targetPos == a.Cursor {
		return
	}
	src := vis[a.Cursor].Index
	dst := vis[targetPos].Index
	a.Snapshot()
	a.Store.Tasks[src], a.Store.Tasks[dst] = a.Store.Tasks[dst], a.Store.Tasks[src]
	if !a.saveOK() {
		return
	}
	a.Cursor = targetPos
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
	a.Say(fmt.Sprintf(i18n.S.MsgPriorityFmt, i18n.S.PriorityNames[cur.Task.Priority]))
}

func (a *App) Undo() {
	if len(a.UndoStack) == 0 {
		a.Say(i18n.S.MsgNoUndo)
		return
	}
	a.Store.Tasks = a.UndoStack[len(a.UndoStack)-1]
	a.UndoStack = a.UndoStack[:len(a.UndoStack)-1]
	if !a.saveOK() {
		return
	}
	a.ClampCursor()
	a.Say(i18n.S.MsgUndo)
}

func (a *App) CycleFilter() {
	a.Visual = false // seçim bağlamı değişti
	a.FilterMode = (a.FilterMode + 1) % len(i18n.S.Modes)
	if a.FilterMode == 6 && a.FilterDate == "" {
		a.FilterDate = time.Now().Format("2006-01-02")
	}
	if a.FilterMode == 7 && a.CalDate.IsZero() {
		a.CalDate = todayMidnight()
	}
	a.Cursor, a.Offset = 0, 0
	a.Say(i18n.S.FilterMsgs[a.FilterMode])
}

func (a *App) StartInput(mode, initial string) {
	a.Visual = false // metin girişi görsel seçimi geçersiz kılar
	if mode == "search" {
		a.PrevQuery = a.Query
	}
	a.InputMode = mode
	a.InputText = []rune(initial)
	a.InputPos = len(a.InputText)
	a.AddBelowIdx, a.AddAbove = -1, false
	// Tarih seçici seçenekleri: Yok / Bugün / Yarın / Haftaya (+ düzenlemede mevcut özel tarih)
	nowT := time.Now()
	todayStr := nowT.Format("2006-01-02")
	opts := []DueOption{
		{i18n.S.DueNone, ""},
		{i18n.S.DueToday, todayStr},
		{i18n.S.DueTomorrow, nowT.AddDate(0, 0, 1).Format("2006-01-02")},
		{i18n.S.DueWeek, nowT.AddDate(0, 0, 7).Format("2006-01-02")},
		{i18n.S.DueCustom, DueCustomValue},
	}
	a.InputDueIdx, a.InputDueTouched = 0, false
	a.InputDueCustom, a.InputDueValue, a.InputDueError = false, "", ""
	a.savedDueText, a.savedDuePos = nil, 0
	if mode == "edit" {
		if cur, ok := a.Current(); ok && cur.Task.Due != "" {
			matched := false
			for i, o := range opts {
				if o.Value == cur.Task.Due {
					a.InputDueIdx = i
					matched = true
				}
			}
			if !matched {
				opts = append([]DueOption{{Label: cur.Task.Due, Value: cur.Task.Due}}, opts...)
			}
		}
	}
	a.InputDueOptions = opts
	if mode == "add" {
		if cur, ok := a.Current(); ok {
			a.AddBelowIdx = cur.Index
		}
	}
	a.Say("")
}

// pickerDue: geçerli seçimin tarih değerini döndürür.
// Özel tarih seçiliyse girilen değeri, başka hazır seçim varsa onu kullanır.
func (a *App) pickerDue() (string, bool) {
	if a.InputDueIdx < 0 || a.InputDueIdx >= len(a.InputDueOptions) {
		return "", false
	}
	v := a.InputDueOptions[a.InputDueIdx].Value
	if v == DueCustomValue {
		return a.InputDueValue, a.InputDueValue != ""
	}
	return v, true
}

func (a *App) pickerIsCustom() bool {
	return len(a.InputDueOptions) > 0 && a.InputDueIdx >= 0 && a.InputDueIdx < len(a.InputDueOptions) &&
		a.InputDueOptions[a.InputDueIdx].Value == DueCustomValue
}

func (a *App) submitCustomDate() {
	v, ok := store.ParseDue(string(a.InputText), time.Now())
	if !ok {
		a.InputDueError = fmt.Sprintf(i18n.S.InvalidDueFmt, strings.TrimSpace(string(a.InputText)))
		return
	}
	a.InputDueValue = v
	a.InputDueCustom = false
	a.InputDueError = ""
	a.InputText, a.InputPos = a.savedDueText, a.savedDuePos
}

func (a *App) cancelCustomDate() {
	a.InputDueCustom = false
	a.InputDueError = ""
	a.InputText, a.InputPos = a.savedDueText, a.savedDuePos
	// Seçici, özel tarihe girmeden önceki hâline döner (iptal = vazgeç).
	a.InputDueIdx = a.savedDueIdx
	a.InputDueTouched = a.savedDueTouched
}

// parseDueTag: metnin sonundaki @bugün/@yarın/@YYYY-MM-DD etiketini ayırır.
func parseDueTag(text string) (string, string, bool) {
	fields := strings.Fields(text)
	if len(fields) == 0 {
		return text, "", false
	}
	last := fields[len(fields)-1]
	if !strings.HasPrefix(last, "@") {
		return text, "", false
	}
	if v := strings.ToLower(last); v == "@yok" || v == "@none" {
		return strings.Join(fields[:len(fields)-1], " "), "", true
	}
	if due, ok := store.ParseDue(last[1:], time.Now()); ok {
		return strings.Join(fields[:len(fields)-1], " "), due, true
	}
	return text, "", false
}

func (a *App) SubmitInput() {
	rawText := strings.TrimSpace(string(a.InputText))
	mode := a.InputMode
	if mode == "search" {
		a.InputMode = ""
		if rawText != "" {
			a.Query = rawText
			a.Cursor = 0
			a.Say(fmt.Sprintf(i18n.S.MsgSearchFmt, rawText))
		}
		return
	}
	text, tagDue, hasTag := parseDueTag(rawText)
	// Tarih yaz… seçili ve tarih girilmediyse önce tarih girişine geç.
	if !hasTag && a.InputDueValue == "" && a.pickerIsCustom() {
		a.savedDueText = append([]rune(nil), a.InputText...)
		a.savedDuePos = a.InputPos
		a.InputText, a.InputPos = nil, 0
		a.InputDueCustom = true
		a.InputDueError = ""
		return
	}
	a.InputMode = ""
	if strings.TrimSpace(text) == "" {
		a.Say(i18n.S.MsgEmptyTask)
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
		a.Store.Tasks = append(a.Store.Tasks, store.Task{})
		copy(a.Store.Tasks[idx+1:], a.Store.Tasks[idx:])
		dueVal := tagDue
		if !hasTag {
			if v, ok := a.pickerDue(); ok {
				dueVal = v
			}
		}
		a.Store.Tasks[idx] = store.Task{Text: text, Created: store.NowStr(), Due: dueVal}
		if !a.saveOK() {
			return
		}
		if a.FilterMode == 2 {
			a.FilterMode = 0
		}
		if a.Query != "" && !strings.Contains(i18n.Fold(text), i18n.Fold(a.Query)) {
			a.Query = "" // yeni görev aramayla eşleşmiyor; görünür kalsın
		}
		for pos, it := range a.Visible() {
			if it.Index == idx {
				a.Cursor = pos
			}
		}
		a.Say(i18n.S.MsgAdded)
	} else if mode == "edit" {
		if cur, ok := a.Current(); ok {
			a.Snapshot()
			cur.Task.Text = text
			if hasTag {
				cur.Task.Due = tagDue
			} else if a.InputDueTouched {
				if v, ok := a.pickerDue(); ok {
					cur.Task.Due = v
				}
			}
			if !a.saveOK() {
				return
			}
			a.Say(i18n.S.MsgUpdated)
		}
	}
}

func (a *App) HandleInputKey(k Key) {
	switch k.Type {
	case KeyEnter:
		if a.InputDueCustom {
			a.submitCustomDate()
			return
		}
		a.SubmitInput()
		return
	case KeyEsc, KeyCtrlC:
		if a.InputDueCustom {
			a.cancelCustomDate()
			return
		}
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
	case KeyPgUp:
		if a.InputMode == "search" {
			page := a.TermHeight - 8
			if page < 1 {
				page = 1
			}
			a.MoveCursor(-page)
			return
		}
	case KeyPgDn:
		if a.InputMode == "search" {
			page := a.TermHeight - 8
			if page < 1 {
				page = 1
			}
			a.MoveCursor(page)
			return
		}
	case KeyUp:
		if a.InputMode == "search" {
			a.MoveCursor(-1)
			return
		}
	case KeyDown:
		if a.InputMode == "search" {
			a.MoveCursor(1)
			return
		}
	case KeyTab:
		if a.InputDueCustom {
			return
		}
		if (a.InputMode == "add" || a.InputMode == "edit") && len(a.InputDueOptions) > 0 {
			next := (a.InputDueIdx + 1) % len(a.InputDueOptions)
			if a.InputDueOptions[next].Value == DueCustomValue {
				a.savedDueIdx, a.savedDueTouched = a.InputDueIdx, a.InputDueTouched
			}
			a.InputDueIdx = next
			a.InputDueTouched = true
			return
		}
	case KeyBacktab:
		if a.InputDueCustom {
			return
		}
		if (a.InputMode == "add" || a.InputMode == "edit") && len(a.InputDueOptions) > 0 {
			next := (a.InputDueIdx - 1 + len(a.InputDueOptions)) % len(a.InputDueOptions)
			if a.InputDueOptions[next].Value == DueCustomValue {
				a.savedDueIdx, a.savedDueTouched = a.InputDueIdx, a.InputDueTouched
			}
			a.InputDueIdx = next
			a.InputDueTouched = true
			return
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
			if a.InputDueCustom {
				a.submitCustomDate()
				return
			}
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

// cleanPaste: yapıştırma metnini tek satırlık güvenli metne çevirir.
func cleanPaste(text string) []rune {
	var out []rune
	for _, r := range text {
		switch {
		case r == '\n' || r == '\r' || r == '\t':
			out = append(out, ' ')
		case r >= ' ' && r != 0x7f:
			out = append(out, r)
		}
	}
	return out
}

// handlePaste: yapıştırmayı yalnızca metin girişi varken imleç konumuna ekler;
// normal modda içerik tuş olarak İŞLENMEZ (örn. yapıştırılan 'q' kapatmaz).
func (a *App) handlePaste(text string) {
	if a.InputMode == "" {
		return
	}
	clean := cleanPaste(text)
	if len(clean) == 0 {
		return
	}
	a.InputText = append(a.InputText, make([]rune, len(clean))...)
	copy(a.InputText[a.InputPos+len(clean):], a.InputText[a.InputPos:])
	copy(a.InputText[a.InputPos:], clean)
	a.InputPos += len(clean)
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
	if a.ShowSettings {
		a.HandleSettingsKey(k)
		return
	}
	if a.ShowTrouble {
		a.HandleTroubleKey(k)
		return
	}
	if a.FilterMode == 7 {
		a.HandleCalendarTabKey(k)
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
			if len(a.PendingDeleteIndices) > 0 {
				// Görsel aralık: gerçek indeksleri sondan başa sil (kayma olmasın).
				idxs := a.PendingDeleteIndices
				a.PendingDeleteIndices = nil
				a.Snapshot()
				for i := len(idxs) - 1; i >= 0; i-- {
					idx := idxs[i]
					a.Store.Tasks = append(a.Store.Tasks[:idx], a.Store.Tasks[idx+1:]...)
				}
				a.Visual = false
				if !a.saveOK() {
					return
				}
				a.ClampCursor()
				a.Say(fmt.Sprintf(i18n.S.MsgDeletedRangeFmt, len(idxs)))
				break
			}
			n := a.PendingDeleteCount
			if n < 1 {
				n = 1
			}
			a.Snapshot()
			for i := 0; i < n; i++ {
				a.deleteCurrentLocked()
			}
			a.Visual = false
		case k.Type == KeyEsc || k.Type == KeyCtrlC || (k.Type == KeyRune && (k.Rune == 'n' || k.Rune == 'N')):
			a.ConfirmDelete = false
			a.PendingDeleteCount = 0
			a.PendingDeleteIndices = nil
			a.Say(i18n.S.MsgDeleteCancel)
		}
		return
	}
	if a.ShowWhichKey {
		a.ShowWhichKey = false
		return
	}
	if k.Type == KeyPaste {
		a.handlePaste(k.Text)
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
	case a.Visual && k.Type == KeyRune && (r == ' ' || r == 'x' || r == 'l'):
		a.TakeCount()
		a.toggleRange()
	case a.Visual && k.Type == KeyRune && r == 'd':
		a.TakeCount()
		if _, ok := a.Current(); ok {
			vis := a.Visible()
			lo, hi := a.visualRange()
			a.PendingDeleteIndices = nil
			for pos := lo; pos <= hi; pos++ {
				a.PendingDeleteIndices = append(a.PendingDeleteIndices, vis[pos].Index)
			}
			a.PendingDeleteCount = len(a.PendingDeleteIndices)
			a.ConfirmDelete = true
		}
	case k.Type == KeyRune && r == 'V':
		a.TakeCount()
		a.ClampCursor()
		if a.Visual {
			a.Visual = false
		} else {
			a.Visual = true
			a.VisualAnchor = a.Cursor
		}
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
	case k.Type == KeyRune && r == 'c':
		a.TakeCount()
		a.OpenCalendar()
	case k.Type == KeyRune && r == ',':
		a.TakeCount()
		a.OpenSettings()
	case k.Type == KeyRune && r == 'X':
		a.TakeCount()
		a.OpenTrouble()
	case k.Type == KeyRune && r == '\\':
		a.TakeCount()
		a.toggleSidebar()
	case a.Visual && k.Type == KeyEsc:
		a.Visual = false
	case a.Visual && k.Type == KeyRune && r == 'q':
		a.Visual = false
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

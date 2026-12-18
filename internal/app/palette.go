package app

import (
	"fmt"
	"github.com/akamusti/todo/internal/i18n"
	"github.com/akamusti/todo/internal/store"
	"strings"
	"time"
)

// --- Komut paleti (Telescope tarzı) ---
type PaletteAction struct {
	Title string
	Hint  string
	ID    string
}

func allPaletteActions() []PaletteAction {
	return []PaletteAction{
		{i18n.S.PALAdd, "i", "add"},
		{i18n.S.PALEdit, "e", "edit"},
		{i18n.S.PALToggle, "Space", "toggle"},
		{i18n.S.PALDelete, "dd", "delete"},
		{i18n.S.PALPriority, "p", "priority"},
		{i18n.S.PALSetDue, "e", "setdue"},
		{i18n.S.PALFilterPre + i18n.S.Modes[0], "Tab", "filter0"},
		{i18n.S.PALFilterPre + i18n.S.Modes[1], "Tab", "filter1"},
		{i18n.S.PALFilterPre + i18n.S.Modes[2], "Tab", "filter2"},
		{i18n.S.PALFilterPre + i18n.S.Modes[3], "Tab", "filter3"},
		{i18n.S.PALFilterPre + i18n.S.Modes[4], "Tab", "filter4"},
		{i18n.S.PALFilterPre + i18n.S.Modes[5], "Tab", "filter5"},
		{i18n.S.PALFilterPre + i18n.S.Modes[6], "Tab", "filter6"},
		{i18n.S.PALFilterPre + i18n.S.Modes[7], "Tab", "filter7"},
		{i18n.S.PALTop, "gg", "top"},
		{i18n.S.PALBottom, "G", "bottom"},
		{i18n.S.PALSearch, "/", "search"},
		{i18n.S.PALHelp, "?", "help"},
		{i18n.S.PALWhichKey, "w", "whichkey"},
		{i18n.S.PALTrouble, "X", "trouble"},
		{i18n.S.PALClear, "", "clear"},
		{i18n.S.PALCalendar, "c", "calendar"},
		{i18n.S.PALDashboard, "", "dashboard"},
		{i18n.S.PALSettings, ",", "settings"},
		{i18n.S.PALSidebar, "\\", "sidebar"},
		{i18n.S.PALQuit, "q", "quit"},
	}
}

// PaletteItem: palet öğesi (aksiyon veya görev).
type PaletteItem struct {
	Kind    string // "action" | "task"
	Title   string
	Hint    string
	ID      string // action ID (kind=action)
	TaskIdx int    // gerçek görev indeksi (kind=task)
}

// PaletteItems: sorgu boşsa yalnızca aksiyonlar; yazılıysa görevler de aranır.
// Sıralama: substring aksiyonlar > substring görevler > fuzzy aksiyonlar > fuzzy görevler.
func (a *App) PaletteItems() []PaletteItem {
	q := i18n.Fold(string(a.PaletteQuery))
	var subA, subT, fuzzyA, fuzzyT []PaletteItem
	for _, act := range allPaletteActions() {
		it := PaletteItem{Kind: "action", Title: act.Title, Hint: act.Hint, ID: act.ID}
		title := i18n.Fold(act.Title)
		switch {
		case q == "" || strings.Contains(title, q):
			subA = append(subA, it)
		case fuzzyMatch(q, title):
			fuzzyA = append(fuzzyA, it)
		}
	}
	if q != "" {
		for i := range a.Store.Tasks {
			t := &a.Store.Tasks[i]
			title := i18n.Fold(t.Text)
			var hintParts []string
			if t.Priority > 0 && t.Priority < 4 {
				hintParts = append(hintParts, store.Priorities[t.Priority])
			}
			if suf := strings.TrimSpace(store.DueSuffix(t.Due, t.Done, time.Now())); suf != "" {
				hintParts = append(hintParts, suf)
			}
			it := PaletteItem{Kind: "task", Title: t.Text, Hint: strings.Join(hintParts, " "), TaskIdx: i}
			switch {
			case strings.Contains(title, q):
				subT = append(subT, it)
			case fuzzyMatch(q, title):
				fuzzyT = append(fuzzyT, it)
			}
		}
	}
	out := append(subA, subT...)
	return append(out, append(fuzzyA, fuzzyT...)...)
}

// PaletteActions: yalnızca aksiyon öğeleri (geriye dönük uyumluluk/testler için).
func (a *App) PaletteActions() []PaletteAction {
	var out []PaletteAction
	for _, it := range a.PaletteItems() {
		if it.Kind == "action" {
			out = append(out, PaletteAction{Title: it.Title, Hint: it.Hint, ID: it.ID})
		}
	}
	return out
}

func fuzzyMatch(query, text string) bool {
	q := []rune(query)
	qi := 0
	for _, r := range text {
		if qi < len(q) && r == q[qi] {
			qi++
		}
	}
	return qi >= len(q)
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
		items := a.PaletteItems()
		a.PaletteOpen = false
		if a.PaletteIndex < 0 || a.PaletteIndex >= len(items) {
			return
		}
		it := items[a.PaletteIndex]
		if it.Kind == "task" {
			a.Dashboard = false
			a.FilterMode = 0
			a.Query = ""
			a.Cursor = it.TaskIdx
			a.Offset = 0
			a.Say("")
			return
		}
		a.ExecutePalette(it.ID)
	case KeyUp, KeyCtrlP:
		if n := len(a.PaletteItems()); n > 0 {
			a.PaletteIndex = (a.PaletteIndex - 1 + n) % n
		}
	case KeyDown, KeyCtrlN:
		if n := len(a.PaletteItems()); n > 0 {
			a.PaletteIndex = (a.PaletteIndex + 1) % n
		}
	case KeyCtrlU:
		a.PaletteQuery = nil
		a.PaletteIndex = 0
	case KeyBackspace:
		if len(a.PaletteQuery) > 0 {
			a.PaletteQuery = a.PaletteQuery[:len(a.PaletteQuery)-1]
			a.PaletteIndex = 0
		}
	case KeyPaste:
		a.PaletteQuery = append(a.PaletteQuery, cleanPaste(k.Text)...)
		a.PaletteIndex = 0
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
	if id != "help" && id != "whichkey" && id != "settings" && id != "trouble" && id != "calendar" {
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
	case "setdue":
		// Düzenleme popup'ını açar; tarih Tab ile seçilir (mevcut tarih önceden seçili).
		if cur, ok := a.Current(); ok {
			a.StartInput("edit", cur.Task.Text)
		} else {
			a.StartInput("add", "")
		}
	case "filter0", "filter1", "filter2", "filter3", "filter4", "filter5", "filter6", "filter7":
		a.Visual = false
		a.FilterMode = int(id[len(id)-1] - '0')
		if a.FilterMode == 6 && a.FilterDate == "" {
			a.FilterDate = time.Now().Format("2006-01-02")
		}
		if a.FilterMode == 7 && a.CalDate.IsZero() {
			a.CalDate = todayMidnight()
		}
		a.Cursor, a.Offset = 0, 0
		a.Say(i18n.S.FilterMsgs[a.FilterMode])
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
		var keep []store.Task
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
		a.Say(fmt.Sprintf(i18n.S.ClearedFmt, n))
	case "sidebar":
		a.toggleSidebar()
	case "trouble":
		a.OpenTrouble()
	case "calendar":
		a.OpenCalendar()
	case "settings":
		a.OpenSettings()
	case "quit":
		a.Quit = true
	}
}

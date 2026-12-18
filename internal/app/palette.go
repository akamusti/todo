package app

import (
	"fmt"
	"github.com/akamusti/todo/internal/i18n"
	"github.com/akamusti/todo/internal/store"
	"strings"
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
		{i18n.S.PALTop, "gg", "top"},
		{i18n.S.PALBottom, "G", "bottom"},
		{i18n.S.PALSearch, "/", "search"},
		{i18n.S.PALHelp, "?", "help"},
		{i18n.S.PALWhichKey, "w", "whichkey"},
		{i18n.S.PALTrouble, "X", "trouble"},
		{i18n.S.PALClear, "", "clear"},
		{i18n.S.PALDashboard, "", "dashboard"},
		{i18n.S.PALSettings, ",", "settings"},
		{i18n.S.PALSidebar, "\\", "sidebar"},
		{i18n.S.PALQuit, "q", "quit"},
	}
}

func (a *App) PaletteActions() []PaletteAction {
	q := i18n.Fold(string(a.PaletteQuery))
	// Tam eşleşenler (substring) önce, yalnızca fuzzy eşleşenler sonra sıralanır.
	var sub, fuzzy []PaletteAction
	for _, act := range allPaletteActions() {
		title := i18n.Fold(act.Title)
		switch {
		case q == "" || strings.Contains(title, q):
			sub = append(sub, act)
		case fuzzyMatch(q, title):
			fuzzy = append(fuzzy, act)
		}
	}
	return append(sub, fuzzy...)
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
		acts := a.PaletteActions()
		a.PaletteOpen = false
		if a.PaletteIndex < 0 || a.PaletteIndex >= len(acts) {
			return
		}
		a.ExecutePalette(acts[a.PaletteIndex].ID)
	case KeyUp, KeyCtrlP:
		if n := len(a.PaletteActions()); n > 0 {
			a.PaletteIndex = (a.PaletteIndex - 1 + n) % n
		}
	case KeyDown, KeyCtrlN:
		if n := len(a.PaletteActions()); n > 0 {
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
	if id != "help" && id != "whichkey" && id != "settings" && id != "trouble" {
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
	case "filter0", "filter1", "filter2", "filter3", "filter4", "filter5":
		a.FilterMode = int(id[len(id)-1] - '0')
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
	case "settings":
		a.OpenSettings()
	case "quit":
		a.Quit = true
	}
}

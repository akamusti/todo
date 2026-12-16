package main

import (
	"strconv"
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

package app

import (
	"github.com/akamusti/todo/internal/i18n"
	"github.com/akamusti/todo/internal/store"
	"time"
)

// Trouble: gecikmiş, yüksek öncelikli ve tarihsiz görevlerin gruplu sorun listesi.
type TroubleGroup struct {
	Label string
	Items []store.VisibleItem
}

func (a *App) TroubleGroups() []TroubleGroup {
	todayStr := time.Now().Format("2006-01-02")
	var overdue, high, undated []store.VisibleItem
	for i := range a.Store.Tasks {
		t := &a.Store.Tasks[i]
		if t.Done {
			continue
		}
		item := store.VisibleItem{Index: i, Task: t}
		switch {
		case t.Due != "" && t.Due < todayStr:
			overdue = append(overdue, item)
		case t.Priority == 3:
			high = append(high, item)
		case t.Due == "":
			undated = append(undated, item)
		}
	}
	return []TroubleGroup{
		{Label: i18n.S.TroubleOverdue, Items: overdue},
		{Label: i18n.S.TroubleHigh, Items: high},
		{Label: i18n.S.TroubleUndated, Items: undated},
	}
}

func (a *App) troubleEntries() []int {
	var out []int
	for _, g := range a.TroubleGroups() {
		for _, it := range g.Items {
			out = append(out, it.Index)
		}
	}
	return out
}

func (a *App) OpenTrouble() {
	a.ShowTrouble = true
	a.TroubleIndex = 0
}

func (a *App) HandleTroubleKey(k Key) {
	entries := a.troubleEntries()
	if a.TroubleIndex >= len(entries) {
		a.TroubleIndex = len(entries) - 1
	}
	if a.TroubleIndex < 0 {
		a.TroubleIndex = 0
	}
	switch {
	case k.Type == KeyEsc || k.Type == KeyCtrlC || (k.Type == KeyRune && k.Rune == 'q'):
		a.ShowTrouble = false
	case k.Type == KeyDown || (k.Type == KeyRune && k.Rune == 'j'):
		if len(entries) > 0 {
			a.TroubleIndex = (a.TroubleIndex + 1) % len(entries)
		}
	case k.Type == KeyUp || (k.Type == KeyRune && k.Rune == 'k'):
		if len(entries) > 0 {
			a.TroubleIndex = (a.TroubleIndex - 1 + len(entries)) % len(entries)
		}
	case k.Type == KeyRune && k.Rune == 'g':
		a.TroubleIndex = 0
	case k.Type == KeyRune && k.Rune == 'G':
		if len(entries) > 0 {
			a.TroubleIndex = len(entries) - 1
		}
	case k.Type == KeyEnter:
		a.ShowTrouble = false
		if len(entries) == 0 {
			return
		}
		realIdx := entries[a.TroubleIndex]
		a.Dashboard = false
		a.FilterMode = 0
		a.Query = ""
		a.Cursor = realIdx
		a.Offset = 0
		a.Say("")
	}
}

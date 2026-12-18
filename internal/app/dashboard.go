package app

import (
	"github.com/akamusti/todo/internal/i18n"
)

// Dashboard menüsü (LazyVim/snacks dashboard tarzı)
type DashItem struct {
	Label string
	Hint  string
	ID    string
}

func DashboardItems() []DashItem {
	return []DashItem{
		{i18n.S.DashOpen, "Enter", "open"},
		{i18n.S.DashAdd, "i", "add"},
		{i18n.S.DashPalette, ":", "palette"},
		{i18n.S.DashSearch, "/", "search"},
		{i18n.S.DashWhichKey, "w", "whichkey"},
		{i18n.S.DashHelp, "?", "help"},
		{i18n.S.DashSettings, ",", "settings"},
		{i18n.S.DashQuit, "q", "quit"},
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
	case "settings":
		a.OpenSettings()
	case "help":
		a.ShowHelp = true
	case "quit":
		a.Quit = true
	}
}

func (a *App) HandleDashboardKey(k Key) {
	items := DashboardItems()
	if a.DashIndex < 0 || a.DashIndex >= len(items) {
		a.DashIndex = 0 // bayat indeks panic yapmasın
	}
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
	case k.Type == KeyRune && k.Rune == ',':
		a.OpenSettings()
	case k.Type == KeyRune && k.Rune == 'X':
		a.OpenTrouble()
	case k.Type == KeyRight || (k.Type == KeyRune && k.Rune == 'l'):
		a.DashCalOffset++
	case k.Type == KeyLeft || (k.Type == KeyRune && k.Rune == 'h'):
		a.DashCalOffset--
	case k.Type == KeyRune && k.Rune == 'c':
		a.OpenCalendar()
	case k.Type == KeyRune && k.Rune == 'g':
		a.DashIndex = 0
	case k.Type == KeyRune && k.Rune == 'G':
		a.DashIndex = len(items) - 1
	}
}

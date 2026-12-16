package main

// Dashboard menüsü (LazyVim/snacks dashboard tarzı)
type DashItem struct {
	Label string
	Hint  string
	ID    string
}

func DashboardItems() []DashItem {
	return []DashItem{
		{S.DashOpen, "Enter", "open"},
		{S.DashAdd, "i", "add"},
		{S.DashPalette, ":", "palette"},
		{S.DashSearch, "/", "search"},
		{S.DashWhichKey, "w", "whichkey"},
		{S.DashHelp, "?", "help"},
		{S.DashSettings, ",", "settings"},
		{S.DashQuit, "q", "quit"},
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
		a.ShowSettings = true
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
	case k.Type == KeyRune && k.Rune == ',':
		a.ShowSettings = true
	case k.Type == KeyRune && k.Rune == 'g':
		a.DashIndex = 0
	case k.Type == KeyRune && k.Rune == 'G':
		a.DashIndex = len(items) - 1
	}
}

package app

import (
	"github.com/akamusti/todo/internal/i18n"
	"time"
)

// OpenCalendar: tam ekran takvim görünümünü bugünün tarihiyle açar.
func (a *App) OpenCalendar() {
	a.ShowCalendar = true
	n := time.Now()
	a.CalDate = time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, n.Location())
}

func (a *App) HandleCalendarKey(k Key) {
	switch {
	case k.Type == KeyEsc || k.Type == KeyCtrlC || (k.Type == KeyRune && k.Rune == 'q'):
		a.ShowCalendar = false
	case k.Type == KeyRight:
		a.CalDate = a.CalDate.AddDate(0, 0, 1)
	case k.Type == KeyLeft:
		a.CalDate = a.CalDate.AddDate(0, 0, -1)
	case k.Type == KeyDown || (k.Type == KeyRune && k.Rune == 'j'):
		a.CalDate = a.CalDate.AddDate(0, 0, 7)
	case k.Type == KeyUp || (k.Type == KeyRune && k.Rune == 'k'):
		a.CalDate = a.CalDate.AddDate(0, 0, -7)
	case k.Type == KeyRune && k.Rune == 'l':
		a.CalDate = a.CalDate.AddDate(0, 1, 0)
	case k.Type == KeyRune && k.Rune == 'h':
		a.CalDate = a.CalDate.AddDate(0, -1, 0)
	case k.Type == KeyRune && k.Rune == 'g':
		a.CalDate = time.Date(a.CalDate.Year(), a.CalDate.Month(), 1, 0, 0, 0, 0, a.CalDate.Location())
	case k.Type == KeyRune && k.Rune == 'G':
		first := time.Date(a.CalDate.Year(), a.CalDate.Month(), 1, 0, 0, 0, 0, a.CalDate.Location())
		a.CalDate = first.AddDate(0, 1, -1)
	case k.Type == KeyEnter:
		a.ShowCalendar = false
		a.Dashboard = false
		a.FilterMode = 6
		a.FilterDate = a.CalDate.Format("2006-01-02")
		a.Query = ""
		a.Cursor = 0
		a.Offset = 0
		a.Say(i18n.S.FilterMsgs[6])
	}
}

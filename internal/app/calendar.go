package app

import (
	"github.com/akamusti/todo/internal/i18n"
	"time"
)

func todayMidnight() time.Time {
	n := time.Now()
	return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, n.Location())
}

// EffectiveCalDate: CalDate hiç başlatılmadıysa (sıfır değer) bugünü döndürür.
func (a *App) EffectiveCalDate() time.Time {
	if a.CalDate.IsZero() {
		return todayMidnight()
	}
	return a.CalDate
}

// OpenCalendar: Takvim sekmesini açar (filtre modu 7). Dashboard'dan da açılabilir.
func (a *App) OpenCalendar() {
	a.Dashboard = false
	a.FilterMode = 7
	a.Visual = false
	if a.CalDate.IsZero() {
		a.CalDate = todayMidnight()
	}
}

// HandleCalendarTabKey: Takvim sekmesindeyken tuşlar.
// ←/→ gün, j/k hafta, h/l ay, Enter o günün filtre görünümü, Tab sıradaki sekmeye döner.
func (a *App) HandleCalendarTabKey(k Key) {
	if a.CalDate.IsZero() {
		a.CalDate = todayMidnight()
	}
	switch {
	case k.Type == KeyTab || k.Type == KeyBacktab:
		a.CycleFilter()
	case k.Type == KeyEsc || k.Type == KeyCtrlC:
		a.FilterMode = 0
	case k.Type == KeyRune && k.Rune == 'q':
		a.Quit = true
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
		a.FilterMode = 6
		a.FilterDate = a.CalDate.Format("2006-01-02")
		a.Query = ""
		a.Cursor = 0
		a.Offset = 0
		a.Say(i18n.S.FilterMsgs[6])
	}
}

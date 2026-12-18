package app

import (
	"fmt"
	"github.com/akamusti/todo/internal/config"
	"github.com/akamusti/todo/internal/i18n"
	"github.com/akamusti/todo/internal/theme"
)

// Ayarlar menüsü: dil (TR/EN) + tema (Night/Day), seçimler config dosyasına kaydedilir.

func (a *App) OpenSettings() {
	a.ShowSettings = true
	a.SettingsIndex = 0
}

func (a *App) HandleSettingsKey(k Key) {
	n := 3 // Dil, Tema, Kapat
	switch {
	case k.Type == KeyEsc || k.Type == KeyCtrlC || (k.Type == KeyRune && k.Rune == 'q'):
		a.ShowSettings = false
	case k.Type == KeyDown || (k.Type == KeyRune && k.Rune == 'j'):
		a.SettingsIndex = (a.SettingsIndex + 1) % n
	case k.Type == KeyUp || (k.Type == KeyRune && k.Rune == 'k'):
		a.SettingsIndex = (a.SettingsIndex - 1 + n) % n
	case k.Type == KeyEnter || k.Type == KeyRight || k.Type == KeyLeft ||
		(k.Type == KeyRune && (k.Rune == 'h' || k.Rune == 'l')):
		switch a.SettingsIndex {
		case 0: // dil değiştir
			if i18n.LangCode() == "tr" {
				i18n.SetLang("en")
			} else {
				i18n.SetLang("tr")
			}
			config.Current.Lang = i18n.LangCode()
			if err := config.Save(); err != nil {
				a.Say(fmt.Sprintf(i18n.S.SaveFailedFmt, err))
			} else {
				a.Say(i18n.S.SavedMsg)
			}
		case 1: // tema değiştir
			if config.Current.Theme == "day" {
				config.Current.Theme = "night"
			} else {
				config.Current.Theme = "day"
			}
			theme.SetTheme(config.Current.Theme)
			if err := config.Save(); err != nil {
				a.Say(fmt.Sprintf(i18n.S.SaveFailedFmt, err))
			} else {
				a.Say(i18n.S.SavedMsg)
			}
		case 2:
			a.ShowSettings = false
		}
	}
}

// toggleSidebar paneli açıp kapatır ve tercihi config'e kalıcı yazar.
func (a *App) toggleSidebar() {
	a.ShowSidebar = !a.ShowSidebar
	v := a.ShowSidebar
	config.Current.Sidebar = &v
	if err := config.Save(); err != nil {
		a.Say(fmt.Sprintf(i18n.S.SaveFailedFmt, err))
		return
	}
	if a.ShowSidebar {
		a.Say(i18n.S.SidebarShown)
	} else {
		a.Say(i18n.S.SidebarHidden)
	}
}

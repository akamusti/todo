package app

import (
	"fmt"
	"github.com/akamusti/todo/internal/config"
	"github.com/akamusti/todo/internal/i18n"
	"github.com/akamusti/todo/internal/theme"
	"os/exec"
)

// Ayarlar menüsü: dil (TR/EN) + tema (Night/Day), seçimler config dosyasına kaydedilir.

func (a *App) OpenSettings() {
	a.ShowSettings = true
	a.SettingsIndex = 0
}

func (a *App) HandleSettingsKey(k Key) {
	n := 4 // Dil, Tema, Terminal, Kapat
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
		case 2: // terminal değiştir (Otomatik -> kurulu terminaller döngüsü)
			opts := terminalOptions()
			cur := -1
			for i, o := range opts {
				if o == config.Current.Terminal {
					cur = i
					break
				}
			}
			config.Current.Terminal = opts[(cur+1)%len(opts)]
			if err := config.Save(); err != nil {
				a.Say(fmt.Sprintf(i18n.S.SaveFailedFmt, err))
			} else {
				a.Say(i18n.S.SavedMsg)
			}
		case 3:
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

var terminalCandidates = []string{
	"kitty", "alacritty", "wezterm", "gnome-terminal", "kgx", "konsole",
	"xfce4-terminal", "mate-terminal", "foot", "st", "xterm", "x-terminal-emulator",
}

// terminalOptions: "" (Otomatik) + PATH'te bulunan terminaller.
func terminalOptions() []string {
	opts := []string{""}
	for _, name := range terminalCandidates {
		if _, err := exec.LookPath(name); err == nil {
			opts = append(opts, name)
		}
	}
	return opts
}

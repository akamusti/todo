package main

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
			if curLang == "tr" {
				SetLang("en")
			} else {
				SetLang("tr")
			}
			cfg.Lang = curLang
			_ = SaveConfig()
			a.Say(S.SavedMsg)
		case 1: // tema değiştir
			if cfg.Theme == "day" {
				cfg.Theme = "night"
			} else {
				cfg.Theme = "day"
			}
			SetTheme(cfg.Theme)
			_ = SaveConfig()
			a.Say(S.SavedMsg)
		case 2:
			a.ShowSettings = false
		}
	}
}

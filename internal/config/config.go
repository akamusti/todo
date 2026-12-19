package config

import (
	"bytes"
	"encoding/json"
	"github.com/akamusti/todo/internal/i18n"
	"os"
	"path/filepath"
	"strings"
)

// Kullanıcı ayarları: dil + tema. Dosya: ~/.config/todo-terminal/config.json
// TODO_CONFIG_FILE ile yolu, TODO_LANG ile dili geçici olarak değiştirebilirsin.

type Config struct {
	Lang     string `json:"lang"`
	Theme    string `json:"theme"` // "night" | "day"
	Terminal string `json:"terminal,omitempty"`
	Sidebar  *bool  `json:"sidebar,omitempty"` // nil = açık (varsayılan)
}

var Current Config

func ConfigPath() string {
	if v := os.Getenv("TODO_CONFIG_FILE"); v != "" {
		return expandHome(v)
	}
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, "todo-terminal", "config.json")
}

func Load() Config {
	c := Config{Lang: "tr", Theme: "night"}
	path := ConfigPath()
	if data, err := os.ReadFile(path); err == nil {
		var raw Config
		data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
		if json.Unmarshal(data, &raw) != nil {
			// Bozuk config'i ilk kayıtta ezmeden önce yedekle (varsa ezme).
			bak := path + ".bak"
			if _, statErr := os.Stat(bak); os.IsNotExist(statErr) {
				_ = os.WriteFile(bak, data, 0o644)
			}
		} else {
			if v := strings.ToLower(raw.Lang); v == "en" || v == "tr" {
				c.Lang = v
			}
			if v := strings.ToLower(raw.Theme); v == "day" || v == "night" {
				c.Theme = v
			}
			if raw.Sidebar != nil {
				c.Sidebar = raw.Sidebar
			}
			if v := strings.TrimSpace(raw.Terminal); v != "" {
				c.Terminal = v
			}
		}
	}
	// Not: TODO_LANG buraya bilerek uygulanmıyor; kayıtlı tercih korunur.
	// Env önceliği yalnızca görüntülemede (internal/cli) uygulanır.
	return c
}

func Save() error {
	c := Config{Lang: Current.Lang, Theme: Current.Theme, Terminal: Current.Terminal, Sidebar: Current.Sidebar}
	if c.Lang != "en" && c.Lang != "tr" {
		c.Lang = i18n.LangCode() // henüz tercih yoksa görünen dili yaz
	}
	if c.Theme != "day" && c.Theme != "night" {
		c.Theme = "night"
	}
	path := ConfigPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	target := resolveSaveTarget(path)
	tmp := target + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, target); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	Current = c
	return nil
}

func expandHome(p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") {
		home, _ := os.UserHomeDir()
		if len(p) == 1 {
			return home
		}
		return filepath.Join(home, p[2:])
	}
	return p
}

// resolveSaveTarget kayıt hedefini çözer: symlink varsa hedefini (dangling olsa bile).
func resolveSaveTarget(path string) string {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return resolved
	}
	if target, err := os.Readlink(path); err == nil {
		if filepath.IsAbs(target) {
			return target
		}
		return filepath.Join(filepath.Dir(path), target)
	}
	return path
}

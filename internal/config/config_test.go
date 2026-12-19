package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadNormalizesCase(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(p, []byte(`{"lang":"EN","theme":"DAY"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TODO_CONFIG_FILE", p)
	c := Load()
	if c.Lang != "en" || c.Theme != "day" {
		t.Fatalf("büyük harf normalize edilmeliydi: %+v", c)
	}
	// TODO_LANG, Load() sonucunu DEĞİŞTİRMEMELİ: kayıtlı tercih dosyada kalır,
	// env yalnızca cli.Run'da görüntüleme dilini geçici ezer. Aksi hâlde tema
	// değiştirmek bile env dilini config'e kalıcı yazardı.
	t.Setenv("TODO_LANG", "tr")
	if c := Load(); c.Lang != "en" {
		t.Fatalf("Load kayıtlı tercihi (en) dönmeliydi, env ile ezilmemeli: %+v", c)
	}
}

func TestCorruptConfigBackedUp(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(p, []byte("{bozuk"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TODO_CONFIG_FILE", p)
	c := Load()
	if c.Lang != "tr" || c.Theme != "night" {
		t.Fatalf("bozuk config varsayılanlara düşmeliydi: %+v", c)
	}
	bak, err := os.ReadFile(p + ".bak")
	if err != nil || string(bak) != "{bozuk" {
		t.Fatalf(".bak yedeği olmalıydı: %q err=%v", bak, err)
	}
	if err := os.WriteFile(p+".bak", []byte("isaret"), 0o644); err != nil {
		t.Fatal(err)
	}
	_ = Load()
	bak, _ = os.ReadFile(p + ".bak")
	if string(bak) != "isaret" {
		t.Fatalf("var olan .bak ezilmemeliydi: %q", bak)
	}
}

func TestLoadToleratesBOM(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.json")
	data := append([]byte{0xEF, 0xBB, 0xBF}, []byte(`{"lang":"en","theme":"day"}`)...)
	if err := os.WriteFile(p, data, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TODO_CONFIG_FILE", p)
	c := Load()
	if c.Lang != "en" || c.Theme != "day" {
		t.Fatalf("BOM'lu config okunmalıydı: %+v", c)
	}
}

func TestLoadSidebarPreference(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(p, []byte(`{"lang":"tr","theme":"night","sidebar":false}`), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TODO_CONFIG_FILE", p)
	c := Load()
	if c.Sidebar == nil || *c.Sidebar {
		t.Fatalf("sidebar=false okunmalıydı: %+v", c.Sidebar)
	}
	// Alan yoksa nil kalır (varsayılan: açık)
	p2 := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(p2, []byte(`{"lang":"en","theme":"day"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TODO_CONFIG_FILE", p2)
	if c := Load(); c.Sidebar != nil {
		t.Fatalf("alan yokken nil olmalıydı: %+v", c.Sidebar)
	}
}

func TestLoadSaveTerminal(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(p, []byte(`{"lang":"tr","theme":"night","terminal":"kitty"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TODO_CONFIG_FILE", p)
	if c := Load(); c.Terminal != "kitty" {
		t.Fatalf("terminal tercihi okunmalıydı: %+v", c)
	}
	Current.Terminal = "alacritty"
	if err := Save(); err != nil {
		t.Fatal(err)
	}
	if c := Load(); c.Terminal != "alacritty" {
		t.Fatalf("terminal tercihi kaydedilmeliydi: %+v", c)
	}
}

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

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
	t.Setenv("TODO_LANG", "Tr")
	if c := Load(); c.Lang != "tr" {
		t.Fatalf("TODO_LANG=Tr -> tr olmalıydı: %+v", c)
	}
}

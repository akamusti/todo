package main

import (
	"strings"
	"testing"
)

// Her boyutta (Ctrl++ ile küçülen pencere dahil) panic olmamalı,
// küçük boyutta dashboard menüsü ve popup'lar yine görünmeli.
func TestRenderSizes(t *testing.T) {
	sizes := [][2]int{{110, 28}, {72, 18}, {71, 17}, {60, 16}, {50, 14}, {30, 10}, {24, 8}, {200, 50}}
	mkApp := func(dash bool) *App {
		s := tempStore(t)
		a := NewApp(s)
		a.Dashboard = dash
		return a
	}
	for _, sz := range sizes {
		w, h := sz[0], sz[1]
		for _, dash := range []bool{true, false} {
			a := mkApp(dash)
			if out := render(a, w, h); len(out) == 0 {
				t.Fatalf("%dx%d dash=%v boş çıktı", w, h, dash)
			}
			// Popup'lı hâller
			a.PaletteOpen = true
			render(a, w, h)
			a.PaletteOpen = false
			a.ShowWhichKey = true
			render(a, w, h)
			a.ShowWhichKey = false
			a.ShowHelp = true
			render(a, w, h)
			a.ShowHelp = false
			a.ConfirmDelete = true
			render(a, w, h)
			a.ConfirmDelete = false
			a.StartInput("add", "deneme")
			render(a, w, h)
		}
	}
	// Küçük boyutta dashboard menüsü görünür olmalı
	a := mkApp(true)
	out := render(a, 50, 14)
	if !strings.Contains(out, "Görevleri aç") {
		t.Fatal("küçük terminalde dashboard menüsü çizilmeli")
	}
	// Küçük boyutta palet popup'ı görünür olmalı
	a.Dashboard = false
	a.OpenPalette()
	out = render(a, 50, 14)
	if !strings.Contains(out, "Komutlar") {
		t.Fatal("küçük terminalde komut paleti çizilmeli")
	}
	// Büyük boyutta editör sidebar'ı
	a2 := mkApp(false)
	out = render(a2, 110, 28)
	if !strings.Contains(out, "FİLTRE") || !strings.Contains(out, "NORMAL") {
		t.Fatal("büyük boyutta editör düzeni bozuldu")
	}
}

package main

import (
	"fmt"
	"strings"
)

// --- Popup'lar (snacks tarzı yüzen pencereler) ---

func floatBox(c *canvas, w, h, fw, fh int, borderColor, title string) (ix, iy, iw, ih int) {
	if fw > w {
		fw = w
	}
	if fw < 4 {
		fw = 4
	}
	if fh > h {
		fh = h
	}
	if fh < 3 {
		fh = 3
	}
	x := (w - fw) / 2
	y := (h - fh) / 2
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	// Gölge (sağ-alt tarafa koyu blok)
	for yy := y; yy < y+fh && yy < h; yy++ {
		c.put(yy, x+1, th.BgDarkBg+repeat(" ", fw)+stReset)
	}
	// Zemin
	for yy := y; yy < y+fh && yy < h; yy++ {
		c.put(yy, x, th.FloatBg+repeat(" ", fw)+stReset)
	}
	bc := borderColor
	c.put(y, x, bc+"╭"+repeat("─", fw-2)+"╮"+stReset)
	for yy := y + 1; yy < y+fh-1; yy++ {
		c.put(yy, x, bc+"│"+stReset)
		c.put(yy, x+fw-1, bc+"│"+stReset)
	}
	c.put(y+fh-1, x, bc+"╰"+repeat("─", fw-2)+"╯"+stReset)
	if title != "" {
		c.put(y, x+2, bc+stBold+" "+title+" "+stReset)
	}
	return x + 1, y + 1, fw - 2, fh - 2
}

func drawInputFloat(c *canvas, app *App, w, h int) {
	title := "✎ Görevi düzenle"
	if app.InputMode == "add" {
		title = "+ Yeni görev"
	}
	fw := 62
	if w-8 < fw {
		fw = w - 8
	}
	ix, iy, _, _ := floatBox(c, w, h, fw, 7, th.Blue, title)
	c.put(iy+1, ix+1, th.Blue+stBold+"› "+stReset)
	c.put(iy+1, ix+3, th.Fg+string(app.InputText)+stReset)
	c.put(iy+3, ix+1, th.Muted+"Enter kaydet · Esc iptal · Ctrl-U satırı sil"+stReset)
	c.b.WriteString(fmt.Sprintf("\033[%d;%dH", iy+2, ix+4+app.InputPos))
	c.b.WriteString("\033[?25h")
}

func drawSearchFloat(c *canvas, app *App, w, h int) {
	fw := 54
	if w-8 < fw {
		fw = w - 8
	}
	ix, iy, _, _ := floatBox(c, w, h, fw, 5, th.Magenta, "/ Ara")
	c.put(iy+1, ix+1, th.Magenta+stBold+"/ "+stReset)
	c.put(iy+1, ix+3, th.Fg+string(app.InputText)+stReset)
	c.b.WriteString(fmt.Sprintf("\033[%d;%dH", iy+2, ix+4+app.InputPos))
	c.b.WriteString("\033[?25h")
}

func drawConfirmFloat(c *canvas, app *App, w, h int) {
	fw := 46
	if w-8 < fw {
		fw = w - 8
	}
	ix, iy, iw, _ := floatBox(c, w, h, fw, 7, th.Red, "⚠ Sil?")
	text := "Bu görev silinsin mi?"
	if cur, ok := app.Current(); ok {
		text = disp(cur.Task.Text, iw-4)
	}
	c.put(iy+1, ix+1, th.Fg+text+stReset)
	c.put(iy+3, ix+1, th.Green+stBold+"[y] Evet"+stReset+"   "+th.Muted+"[n] Hayır (Esc)"+stReset)
}

func drawWhichKey(c *canvas, w, h int) {
	fw := 68
	if w-8 < fw {
		fw = w - 8
	}
	ix, iy, iw, _ := floatBox(c, w, h, fw, 11, th.Magenta, "which-key")
	cols := [][2]string{
		{"Hareket", "j/k       aşağı/yukarı\ngg / G    baş/son\nH M L     üst/orta/alt\n5j , 12k  sayı ile"},
		{"Görev", "Space     tamamla\ni / o     ekle\ne         düzenle\ndd        sil…"},
		{"Genel", ":         palet\nw         bu ekran\n?         yardım\nq         çıkış"},
	}
	colW := iw / 3
	for ci, col := range cols {
		x := ix + ci*colW + 1
		c.put(iy, x, th.Blue+stBold+col[0]+stReset)
		for li, line := range strings.Split(col[1], "\n") {
			c.put(iy+1+li, x, th.Fg+disp(line, colW-1)+stReset)
		}
	}
	c.put(iy+6, ix+1, th.Muted+"Kapatmak için herhangi bir tuş"+stReset)
}

func drawPalette(c *canvas, app *App, w, h int) {
	fw := 58
	if w-8 < fw {
		fw = w - 8
	}
	acts := app.PaletteActions()
	maxShow := 9
	if h < 17 {
		maxShow = h - 6
		if maxShow < 3 {
			maxShow = 3
		}
	}
	fh := 4 + maxShow + 1
	ix, iy, iw, _ := floatBox(c, w, h, fw, fh, th.Yellow, ": Komutlar")
	c.put(iy, ix+1, th.Yellow+stBold+"> "+stReset)
	c.put(iy, ix+3, th.Fg+string(app.PaletteQuery)+stReset)
	c.put(iy+1, ix+1, th.Border+repeat("─", iw-2)+stReset)
	start := 0
	if app.PaletteIndex >= maxShow {
		start = app.PaletteIndex - maxShow + 1
	}
	for i := 0; i < maxShow; i++ {
		idx := start + i
		if idx >= len(acts) {
			break
		}
		act := acts[idx]
		yy := iy + 2 + i
		if idx == app.PaletteIndex {
			c.put(yy, ix+1, th.TabBg+th.Fg+stBold+padRight("› "+act.Title, iw-9)+stReset)
			c.put(yy, ix+iw-8, th.Cyan+act.Hint+stReset)
		} else {
			c.put(yy, ix+1, th.Fg+"  "+act.Title+stReset)
			c.put(yy, ix+iw-8, th.Muted+act.Hint+stReset)
		}
	}
	if len(acts) == 0 {
		c.put(iy+2, ix+1, th.Muted+"Sonuç yok"+stReset)
	}
	c.put(iy+2+maxShow, ix+1, th.Muted+"↑/↓ veya Ctrl-N/P · Enter çalıştır · Esc kapat"+stReset)
	c.b.WriteString(fmt.Sprintf("\033[%d;%dH", iy+1, ix+4+len(app.PaletteQuery)))
	c.b.WriteString("\033[?25h")
}

func drawHelpFloat(c *canvas, w, h int) {
	fw := 62
	if w-8 < fw {
		fw = w - 8
	}
	fh := len(helpLines) + 5
	if fh > h-2 {
		fh = h - 2
	}
	ix, iy, _, _ := floatBox(c, w, h, fw, fh, th.Blue, "? Kısayollar")
	y := iy
	for _, line := range helpLines {
		if y >= iy+fh-3 {
			break
		}
		c.put(y, ix+2, th.Fg+disp(line, fw-6)+stReset)
		y++
	}
	c.put(iy+fh-3, ix+2, th.Muted+"Kapatmak için herhangi bir tuş"+stReset)
}

func drawToast(c *canvas, app *App, w, h int) {
	msg := disp(app.Message, w-10)
	tw := dispLen(msg) + 6
	if tw < 14 {
		tw = 14
	}
	if tw > w-4 {
		tw = w - 4
	}
	x := w - tw - 1
	y := h - 6
	if y < 0 {
		y = 0
	}
	bc := th.Green
	c.put(y, x, bc+"╭"+repeat("─", tw-2)+"╮"+stReset)
	c.put(y+1, x, bc+"│"+stReset)
	c.put(y+1, x+1, th.Green+"✓ "+msg+stReset)
	c.put(y+1, x+tw-1, bc+"│"+stReset)
	c.put(y+2, x, bc+"╰"+repeat("─", tw-2)+"╯"+stReset)
}

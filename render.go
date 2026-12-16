package main

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

// --- Çizim yardımcıları ---

func repeat(s string, n int) string {
	if n <= 0 {
		return ""
	}
	return strings.Repeat(s, n)
}
func dispLen(s string) int { return utf8.RuneCountInString(s) }
func disp(s string, maxLen int) string {
	if maxLen <= 0 {
		return ""
	}
	r := []rune(s)
	if len(r) > maxLen {
		r = r[:maxLen]
	}
	return string(r)
}
func padRight(s string, width int) string {
	n := width - dispLen(s)
	if n <= 0 {
		return disp(s, width)
	}
	return s + repeat(" ", n)
}

type canvas struct {
	b strings.Builder
	w int
	h int
}

func (c *canvas) put(y, x int, s string) {
	// Ekran dışı koordinatları yoksay: resize anında taşan satırlar
	// terminalde kaymaya/bozulmaya yol açmasın.
	if y < 0 || x < 0 || (c.w > 0 && x >= c.w) || (c.h > 0 && y >= c.h) {
		return
	}
	fmt.Fprintf(&c.b, "\033[%d;%dH", y+1, x+1)
	c.b.WriteString(s)
}
func (c *canvas) fillRow(y int) {
	c.put(y, 0, th.BgDarkBg+repeat(" ", c.w)+stReset)
}

func counts(app *App) (total, active, done int) {
	total = len(app.Store.Tasks)
	for _, t := range app.Store.Tasks {
		if t.Done {
			done++
		}
	}
	return total, total - done, done
}

var helpLines = []string{
	"j / ↓ ,  k / ↑            aşağı / yukarı",
	"gg ,  G / $               en üst / en alt",
	"H  M  L                   üst / orta / alt",
	"Ctrl-D / Ctrl-U           yarım sayfa",
	"5j , 12k                  sayı ile tekrarla",
	"Space / x / l             tamamla / geri al",
	"i / o ,  O                altına / üstüne ekle",
	"e / Enter                 düzenle",
	"dd                        sil (onay popup'ı çıkar)",
	"u                         geri al",
	"p                         öncelik: yok ↓ * !",
	"J / K                     görevi aşağı / yukarı taşı",
	"Tab / h                   filtre değiştir",
	"/ , n / N , Esc           ara, sonraki/önceki, temizle",
	":  veya  Ctrl-P           komut paleti",
	"w                         which-key popup'ı",
	"?                         bu yardım",
	"q / Ctrl-C                çıkış",
}

// render: dashboard / editör / küçük terminal ayrımı
func render(app *App, w, h int) string {
	if w < 72 || h < 18 || (app.Dashboard && h < 24) {
		return renderClassic(app, w, h)
	}
	c := &canvas{w: w, h: h}
	app.TermHeight = h
	for y := 0; y < h; y++ {
		c.fillRow(y)
	}
	if app.Dashboard {
		drawDashboard(c, app, w, h)
	} else {
		drawEditor(c, app, w, h)
	}
	drawCmdline(c, app, w, h)
	drawStatusline(c, app, h-1, w, app.Visible())

	// Popup'lar en üstte
	if app.InputMode == "add" || app.InputMode == "edit" {
		drawInputFloat(c, app, w, h)
	} else if app.InputMode == "search" {
		drawSearchFloat(c, app, w, h)
	}
	if app.ConfirmDelete {
		drawConfirmFloat(c, app, w, h)
	}
	if app.ShowWhichKey {
		drawWhichKey(c, w, h)
	}
	if app.PaletteOpen {
		drawPalette(c, app, w, h)
	}
	if app.ShowHelp {
		drawHelpFloat(c, w, h)
	}
	if app.Message != "" && app.InputMode == "" && !app.PaletteOpen && !app.ConfirmDelete && !app.ShowHelp && !app.ShowWhichKey {
		drawToast(c, app, w, h)
	}
	return c.b.String()
}

// --- Editör görünümü: nvim açılmış gibi ---

const sideW = 27 // sidebar genişliği (ayraç dahil değil)

func drawEditor(c *canvas, app *App, w, h int) {
	vis := app.Visible()
	listTop := 2
	cmdY := h - 2
	page := cmdY - listTop
	if page < 1 {
		page = 1
	}
	app.ClampCursor()
	if app.Cursor < app.Offset {
		app.Offset = app.Cursor
	}
	if app.Cursor >= app.Offset+page {
		app.Offset = app.Cursor - page + 1
	}
	if app.Offset < 0 {
		app.Offset = 0
	}

	drawTabline(c, app, w)
	drawWinbar(c, app, w)
	// Sidebar ayracı
	for y := 1; y < cmdY; y++ {
		c.put(y, sideW, th.Border+"│"+stReset)
	}
	drawSidebar(c, app, cmdY)
	drawTaskList(c, app, w, listTop, cmdY, vis, page)
}

func drawTabline(c *canvas, app *App, w int) {
	total, active, done := counts(app)
	cnt := []int{total, active, done}
	icons := []string{"●", "○", "✓"}
	x := 0
	for i, name := range ModeNames {
		label := fmt.Sprintf(" %s %s %d ×", icons[i], name, cnt[i])
		if i == app.FilterMode {
			c.put(0, x, th.TabBg+th.Blue+stBold+padRight(label, dispLen(label)+2)+stReset)
		} else {
			c.put(0, x, th.BgDarkBg+th.Muted+padRight(label, dispLen(label)+2)+stReset)
		}
		x += dispLen(label) + 2
	}
	// Sağ taraf: yeni buffer ipucu
	hint := "+ yeni (i) "
	c.put(0, w-dispLen(hint)-1, th.Muted+hint+stReset)
}

func drawWinbar(c *canvas, app *App, w int) {
	// Sol: sidebar başlığı · Sağ: ana pencere başlığı (winbar)
	c.put(1, 1, th.Cyan+stBold+"Tasks"+stReset)
	c.put(1, sideW+2, th.Green+stBold+"✓ Tasks"+stReset)
	file := "  todos.json"
	if app.Query != "" {
		file += "  /" + app.Query
	}
	c.put(1, sideW+2+dispLen("✓ Tasks"), th.Muted+disp(file, w-sideW-12)+stReset)
	c.put(1, sideW+1, " "+stReset)
}

func drawSidebar(c *canvas, app *App, cmdY int) {
	total, active, done := counts(app)
	cnt := []int{total, active, done}
	icons := []string{"●", "○", "✓"}
	row := 3
	section := func(s string) {
		c.put(row, 1, th.Muted+stBold+s+stReset)
		row++
	}
	section("FİLTRE")
	for i, name := range ModeNames {
		line := fmt.Sprintf(" %s %s", icons[i], name)
		cs := fmt.Sprintf("%d", cnt[i])
		full := padRight(line, sideW-1-dispLen(cs)) + cs
		if i == app.FilterMode {
			c.put(row, 0, th.TabBg+th.Blue+stBold+padRight(" "+disp(full, sideW-1), sideW)+stReset)
		} else {
			c.put(row, 1, th.Fg+disp(full, sideW-1)+stReset)
		}
		row++
	}
	row++
	section("İLERLEME")
	barMax := sideW - 8
	filled, pct := 0, 0
	if total > 0 {
		filled = barMax * done / total
		pct = 100 * done / total
	}
	c.put(row, 1, th.Green+repeat("▓", filled)+th.Border+repeat("░", barMax-filled)+stReset+" "+th.Fg+fmt.Sprintf("%d%%", pct)+stReset)
	row += 2
	section("ÖNCELİK")
	c.put(row, 1, th.Red+stBold+" ! "+stReset+th.Fg+"yüksek"+stReset)
	row++
	c.put(row, 1, th.Yellow+stBold+" * "+stReset+th.Fg+"orta"+stReset)
	row++
	c.put(row, 1, th.Blue+stBold+" ↓ "+stReset+th.Fg+"düşük"+stReset)
	row += 2
	section("İSTATİSTİK")
	c.put(row, 1, th.Muted+" toplam  "+stReset+th.Fg+fmt.Sprintf("%d", total)+stReset)
	row++
	c.put(row, 1, th.Muted+" aktif   "+stReset+th.Fg+fmt.Sprintf("%d", active)+stReset)
	row++
	c.put(row, 1, th.Muted+" biten   "+stReset+th.Fg+fmt.Sprintf("%d", done)+stReset)
	row += 2
	if app.Query != "" {
		c.put(row, 1, th.Magenta+"/ "+disp(app.Query, sideW-4)+stReset)
	}
	// Sidebar altı ipuçları
	footY := cmdY - 2
	if footY > row+1 {
		c.put(footY, 1, th.Muted+": palet · w tuşlar"+stReset)
		c.put(footY+1, 1, th.Muted+"? yardım · q çıkış"+stReset)
	}
}

func drawTaskList(c *canvas, app *App, w, top, cmdY int, vis []visItem, page int) {
	mainX := sideW + 1
	mainW := w - mainX
	if len(vis) == 0 {
		empty := "○  Henüz görev yok"
		hint := "i / o ile ilk görevi ekle"
		if len(app.Store.Tasks) > 0 {
			empty = "∅  Bu filtrede görev yok"
			hint = "Tab ile filtreyi değiştir"
		}
		cx := mainX + (mainW-dispLen(empty))/2
		c.put(top+2, cx, th.Muted+stBold+empty+stReset)
		cx2 := mainX + (mainW-dispLen(hint))/2
		c.put(top+3, cx2, th.Muted+hint+stReset)
		// boş satırlara ~ işareti (nvim'deki boş satır dolgusu gibi)
		for y := top; y < cmdY; y++ {
			if y == top+2 || y == top+3 {
				continue
			}
			c.put(y, mainX+2, th.Border+"~"+stReset)
		}
		return
	}
	for r := 0; r < page; r++ {
		pos := app.Offset + r
		if pos >= len(vis) {
			// sonrasındaki boş satırlar
			c.put(top+r, mainX+2, th.Border+"~"+stReset)
			continue
		}
		t := vis[pos].Task
		y := top + r
		selected := pos == app.Cursor
		num := fmt.Sprintf("%3d ", pos+1)
		checkbox := "☐"
		if t.Done {
			checkbox = "☑"
		}
		prio := " "
		prioColor := th.Fg
		if t.Priority > 0 && t.Priority < 4 {
			prio = Priorities[t.Priority]
			switch t.Priority {
			case 3:
				prioColor = th.Red
			case 2:
				prioColor = th.Yellow
			case 1:
				prioColor = th.Blue
			}
		}
		textW := mainW - 11
		text := disp(t.Text, textW)
		if selected {
			line := num + checkbox + " " + prio + " " + text
			c.put(y, mainX, th.TabBg+th.Fg+stBold+padRight(line, mainW)+stReset)
		} else if t.Done {
			c.put(y, mainX, th.Muted+num+stReset)
			c.put(y, mainX+4, th.Green+checkbox+" "+stReset)
			c.put(y, mainX+6, prioColor+prio+" "+stReset)
			c.put(y, mainX+8, th.Muted+stStrike+text+stReset)
		} else {
			c.put(y, mainX, th.Muted+num+stReset)
			c.put(y, mainX+4, th.Blue+checkbox+" "+stReset)
			style := ""
			if prioColor != th.Fg {
				style = prioColor + stBold
			}
			c.put(y, mainX+6, style+prio+" "+stReset)
			c.put(y, mainX+8, th.Fg+text+stReset)
		}
	}
}

// --- Dashboard (LazyVim açılış ekranı) ---

var logoLines = []string{
	"████████╗ ██████╗ ██████╗  ██████╗ ",
	"╚══██╔══╝██╔══██╗██╔══██╗██╔═══╝ ",
	"   ██║   ██████╔╝██████╔╝██║      ",
	"   ██║   ██╔══██╗██╔══██╗██║      ",
	"   ██║   ██████╔╝██████╔╝╚██████╗ ",
	"   ╚═╝   ╚═════╝ ╚═════╝  ╚═════╝ ",
}

func drawDashboard(c *canvas, app *App, w, h int) {
	total, active, done := counts(app)
	logoW := 36
	x := (w - logoW) / 2
	y := 2
	if h > 24 {
		y = (h - 18) / 2
	}
	// Logo: her satıra dönüşümlü mavi/cyan tonu (gradient hissi)
	grad := []string{th.Blue, th.Blue, th.Cyan, th.Cyan, th.Magenta, th.Magenta}
	for i, line := range logoLines {
		col := grad[i%len(grad)]
		c.put(y+i, x, col+stBold+line+stReset)
	}
	y += len(logoLines) + 1
	sub := "Neovim tarzı terminal görev yöneticisi"
	c.put(y, (w-dispLen(sub))/2, th.Muted+sub+stReset)
	y += 2
	stats := fmt.Sprintf("✓ %d aktif   ■ %d bitti   ● %d toplam", active, done, total)
	c.put(y, (w-dispLen(stats))/2, th.Fg+stats+stReset)
	y += 2
	// İlerleme çubuğu (merkezli)
	barMax := 36
	filled, pct := 0, 0
	if total > 0 {
		filled = barMax * done / total
		pct = 100 * done / total
	}
	bar := fmt.Sprintf("%s %d%%", repeat("▓", filled)+repeat("░", barMax-filled), pct)
	c.put(y, (w-dispLen(bar))/2, th.Green+bar+stReset)
	y += 2
	// Menü
	items := DashboardItems()
	menuW := 44
	mx := (w - menuW) / 2
	for i, it := range items {
		sel := i == app.DashIndex
		label := "  " + it.Label
		line := padRight(label, menuW-dispLen(it.Hint)-2) + it.Hint
		if sel {
			c.put(y+i, mx, th.TabBg+th.Blue+stBold+padRight("› "+disp(line, menuW-1), menuW)+stReset)
		} else {
			c.put(y+i, mx, th.Fg+"  "+disp(line, menuW-2)+stReset)
		}
	}
	y += len(items) + 2
	foot := "j/k ile seç · Enter aç · : palet · w tuşlar · q çıkış"
	c.put(y, (w-dispLen(foot))/2, th.Muted+foot+stReset)
}

// --- Komut satırı + statusline ---

func drawCmdline(c *canvas, app *App, w, h int) {
	y := h - 2
	text := ""
	if app.Message != "" && app.InputMode == "" {
		text = app.Message
	} else if app.Count != "" || app.Pending != "" {
		text = app.Count + app.Pending
	} else if !app.Dashboard {
		text = "j/k hareket · Space tamamla · i ekle · : palet · ? yardım"
	}
	if text != "" {
		c.put(y, 1, th.Fg+disp(text, w-10)+stReset)
	}
	if mode := app.InputMode; mode != "" {
		// input popup içinde zaten yazılıyor; cmdline boş kalsın
	}
}

func drawStatusline(c *canvas, app *App, y, w int, vis []visItem) {
	c.put(y-1, 0, th.Border+repeat("─", w)+stReset)
	mode, modeBg := "NORMAL", th.BlueBg
	if app.InputMode != "" {
		mode, modeBg = "INSERT", th.GreenBg
		if app.InputMode == "search" {
			mode, modeBg = "SEARCH", th.YellowBg
		}
	} else if app.PaletteOpen {
		mode, modeBg = "COMMAND", th.YellowBg
	}
	c.put(y, 0, modeBg+th.Black+stBold+" "+mode+" "+stReset)
	left := " ◈ todo "
	x := dispLen(" " + mode + " ")
	c.put(y, x, th.BgDarkBg+th.Fg+left+stReset)
	x += dispLen(left)
	fileInfo := "todos.json"
	if app.Query != "" {
		fileInfo += "  /" + app.Query
	}
	c.put(y, x, th.Muted+fileInfo+stReset)
	x += dispLen(fileInfo) + 2
	if app.Pending != "" || app.Count != "" {
		c.put(y, x, th.Magenta+app.Count+app.Pending+stReset)
	}
	pct := 0
	if len(vis) > 0 {
		pct = 100 * (app.Cursor + 1) / len(vis)
	}
	right := fmt.Sprintf("%s  %d%%  Ln %d  %s  UTF-8 ", ModeNames[app.FilterMode], pct, app.Cursor+1, time.Now().Format("15:04"))
	c.put(y, w-dispLen(right)-1, th.Muted+right+stReset)
}

// renderClassic: küçük terminaller (tema renkleriyle sade düzen)
func renderClassic(app *App, w, h int) string {
	c := &canvas{w: w, h: h}
	b := &c.b
	b.WriteString("\033[H\033[2J")
	if h < 8 || w < 24 {
		b.WriteString(th.Muted + "Terminal çok küçük" + stReset)
		return b.String()
	}
	boxW := 80
	if w-2 < boxW {
		boxW = w - 2
	}
	boxX := (w - boxW) / 2
	boxY := 1
	boxH := h - 4
	if boxH < 5 {
		boxH = h - 2
	}
	innerW := boxW - 2
	put := func(y, x int, s string) {
		if y < 0 || y >= h || x < 0 || x >= w {
			return
		}
		fmt.Fprintf(b, "\033[%d;%dH", y+1, x+1)
		b.WriteString(s)
	}
	put(boxY, boxX, th.Border+"╭"+repeat("─", innerW)+"╮"+stReset)
	for y := boxY + 1; y < boxY+boxH-1; y++ {
		put(y, boxX, th.Border+"│"+stReset)
		put(y, boxX+boxW-1, th.Border+"│"+stReset)
	}
	put(boxY+boxH-1, boxX, th.Border+"╰"+repeat("─", innerW)+"╯"+stReset)
	total, active, done := counts(app)
	put(boxY+1, boxX+1, th.Blue+stBold+" ◈ TODO"+stReset)
	cs := fmt.Sprintf(" %d aktif · %d bitti ", active, done)
	put(boxY+1, boxX+boxW-1-dispLen(cs), th.Muted+cs+stReset)
	var tabs strings.Builder
	for i, name := range ModeNames {
		if i == app.FilterMode {
			tabs.WriteString(" [" + name + "] ")
		} else {
			tabs.WriteString("  " + name + "  ")
		}
	}
	put(boxY+2, boxX+2, th.Muted+tabs.String()+stReset)
	listY0 := boxY + 4
	page := boxY + boxH - 3 - listY0
	if page < 1 {
		page = 1
	}
	app.TermHeight = h
	app.ClampCursor()
	if app.Cursor < app.Offset {
		app.Offset = app.Cursor
	}
	if app.Cursor >= app.Offset+page {
		app.Offset = app.Cursor - page + 1
	}
	vis := app.Visible()
	if app.Dashboard {
		// Küçük terminalde de dashboard menüsü görünür olsun
		// (Ctrl++ ile küçülen pencerede j/k görünmez menüyü kaydırmasın).
		put(listY0, boxX+3, th.Muted+fmt.Sprintf("%d aktif · %d bitti · %d toplam", active, done, total)+stReset)
		for i, it := range DashboardItems() {
			yy := listY0 + 2 + i
			if yy >= boxY+boxH-2 {
				break
			}
			if i == app.DashIndex {
				put(yy, boxX+1, th.TabBg+th.Fg+stBold+padRight("› "+it.Label+"  "+it.Hint, innerW)+stReset)
			} else {
				put(yy, boxX+3, th.Fg+disp(it.Label+"  "+it.Hint, innerW-2)+stReset)
			}
		}
	} else if len(vis) == 0 {
		put(listY0+1, boxX+3, th.Muted+"○  Henüz görev yok — i/o ile ekle"+stReset)
	} else {
		for r := 0; r < page; r++ {
			pos := app.Offset + r
			if pos >= len(vis) {
				break
			}
			t := vis[pos].Task
			checkbox := "☐"
			if t.Done {
				checkbox = "☑"
			}
			prio := " "
			if t.Priority > 0 && t.Priority < 4 {
				prio = Priorities[t.Priority]
			}
			line := fmt.Sprintf(" %s %s %s", checkbox, prio, t.Text)
			if pos == app.Cursor {
				put(listY0+r, boxX+1, th.TabBg+th.Fg+stBold+padRight(line, innerW)+stReset)
			} else if t.Done {
				put(listY0+r, boxX+1, th.Muted+stStrike+disp(line, innerW)+stReset)
			} else {
				put(listY0+r, boxX+1, th.Fg+disp(line, innerW)+stReset)
			}
		}
	}
	statusY := boxY + boxH - 2
	// Sığarsa popup'lar klasik görünümde de çizilir; çok küçükse input satır içi kalır.
	floatsOK := w >= 46 && h >= 11
	if app.InputMode != "" && !floatsOK {
		put(statusY, boxX+2, th.Blue+stBold+"> "+string(app.InputText)+stReset)
		b.WriteString(fmt.Sprintf("\033[%d;%dH", statusY+1, boxX+2+2+app.InputPos+1))
		b.WriteString("\033[?25h")
	} else {
		b.WriteString("\033[?25l")
		put(statusY, boxX+2, th.Muted+disp(app.Message, innerW-6)+stReset)
		put(boxY+boxH, boxX+1, th.Muted+disp("j/k · gg/G · Space ✓ · i ekle · : palet · ? yardım · q çıkış", boxW)+stReset)
	}
	if floatsOK {
		if app.InputMode == "add" || app.InputMode == "edit" {
			drawInputFloat(c, app, w, h)
		} else if app.InputMode == "search" {
			drawSearchFloat(c, app, w, h)
		}
		if app.ConfirmDelete {
			drawConfirmFloat(c, app, w, h)
		}
		if app.ShowWhichKey {
			drawWhichKey(c, w, h)
		}
		if app.PaletteOpen {
			drawPalette(c, app, w, h)
		}
		if app.ShowHelp {
			drawHelpFloat(c, w, h)
		}
		if app.Message != "" && app.InputMode == "" && !app.PaletteOpen && !app.ConfirmDelete && !app.ShowHelp && !app.ShowWhichKey {
			drawToast(c, app, w, h)
		}
	}
	return b.String()
}

package main

import (
	"bufio"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"
	"unsafe"
)

// --- Terminal: raw mod + pencere boyutu (sadece standart kütüphane) ---

type winsize struct{ Row, Col, Xpixel, Ypixel uint16 }

func ioctl(fd uintptr, req uintptr, arg unsafe.Pointer) bool {
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, req, uintptr(arg))
	return errno == 0
}

func getWinsize() (int, int) {
	ws := winsize{}
	if ioctl(os.Stdout.Fd(), syscall.TIOCGWINSZ, unsafe.Pointer(&ws)) && ws.Col > 0 {
		return int(ws.Col), int(ws.Row)
	}
	return 80, 24
}

func makeRaw(fd uintptr) (*syscall.Termios, bool) {
	old := &syscall.Termios{}
	if !ioctl(fd, syscall.TCGETS, unsafe.Pointer(old)) {
		return nil, false
	}
	raw := *old
	raw.Iflag &^= syscall.IGNBRK | syscall.BRKINT | syscall.PARMRK | syscall.ISTRIP |
		syscall.INLCR | syscall.IGNCR | syscall.ICRNL | syscall.IXON
	raw.Oflag &^= syscall.OPOST
	raw.Lflag &^= syscall.ECHO | syscall.ECHONL | syscall.ICANON | syscall.ISIG | syscall.IEXTEN
	raw.Cflag &^= syscall.CSIZE | syscall.PARENB
	raw.Cflag |= syscall.CS8
	raw.Cc[syscall.VMIN] = 1
	raw.Cc[syscall.VTIME] = 0
	if !ioctl(fd, syscall.TCSETS, unsafe.Pointer(&raw)) {
		return nil, false
	}
	return old, true
}

func restoreTerm(fd uintptr, old *syscall.Termios) {
	ioctl(fd, syscall.TCSETS, unsafe.Pointer(old))
}

// --- Tuş okuma ---

type keyReader struct{ r *bufio.Reader }

func (k *keyReader) next() (Key, bool) {
	rn, _, err := k.r.ReadRune()
	if err != nil {
		return Key{}, false
	}
	switch rn {
	case 27:
		if k.r.Buffered() == 0 {
			return Key{Type: KeyEsc}, true
		}
		b, err := k.r.ReadByte()
		if err != nil {
			return Key{Type: KeyEsc}, true
		}
		if b != '[' && b != 'O' {
			k.r.UnreadByte()
			return Key{Type: KeyEsc}, true
		}
		var seq []byte
		for {
			c, err := k.r.ReadByte()
			if err != nil {
				break
			}
			seq = append(seq, c)
			if (c >= 'A' && c <= 'Z') || c == '~' || c == 'Z' {
				break
			}
			if len(seq) > 6 {
				break
			}
		}
		s := string(seq)
		switch {
		case strings.HasSuffix(s, "A"):
			return Key{Type: KeyUp}, true
		case strings.HasSuffix(s, "B"):
			return Key{Type: KeyDown}, true
		case strings.HasSuffix(s, "C"):
			return Key{Type: KeyRight}, true
		case strings.HasSuffix(s, "D"):
			return Key{Type: KeyLeft}, true
		case strings.HasSuffix(s, "H"):
			return Key{Type: KeyHome}, true
		case strings.HasSuffix(s, "F"):
			return Key{Type: KeyEnd}, true
		case s == "Z":
			return Key{Type: KeyBacktab}, true
		case strings.HasPrefix(s, "5"):
			return Key{Type: KeyPgUp}, true
		case strings.HasPrefix(s, "6"):
			return Key{Type: KeyPgDn}, true
		case strings.HasPrefix(s, "3"):
			return Key{Type: KeyDelete}, true
		case strings.HasPrefix(s, "1") || strings.HasPrefix(s, "7"):
			return Key{Type: KeyHome}, true
		case strings.HasPrefix(s, "4") || strings.HasPrefix(s, "8"):
			return Key{Type: KeyEnd}, true
		}
		return Key{Type: KeyEsc}, true
	case '\r', '\n':
		return Key{Type: KeyEnter}, true
	case '\t':
		return Key{Type: KeyTab}, true
	case 127, 8:
		return Key{Type: KeyBackspace}, true
	case 3:
		return Key{Type: KeyCtrlC}, true
	case 4:
		return Key{Type: KeyCtrlD}, true
	case 21:
		return Key{Type: KeyCtrlU}, true
	case 23:
		return Key{Type: KeyCtrlW}, true
	case 1:
		return Key{Type: KeyCtrlA}, true
	case 5:
		return Key{Type: KeyCtrlE}, true
	case 11:
		return Key{Type: KeyCtrlK}, true
	case 16:
		return Key{Type: KeyCtrlP}, true
	case 14:
		return Key{Type: KeyCtrlN}, true
	default:
		return Key{Type: KeyRune, Rune: rn}, true
	}
}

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

func runTUI(store *Store) int {
	fd := os.Stdin.Fd()
	old, ok := makeRaw(fd)
	out := bufio.NewWriter(os.Stdout)
	out.WriteString("\033[?1049h\033[?25l")
	out.Flush()

	app := NewApp(store)
	reader := &keyReader{r: bufio.NewReader(os.Stdin)}

	defer func() {
		out.WriteString("\033[?25h\033[?1049l")
		out.Flush()
		if ok && old != nil {
			restoreTerm(fd, old)
		}
	}()

	// Tuşları ayrı goroutine'de oku; ana döngü SIGWINCH'te de uyanabilsin.
	// (Ctrl++ ile font büyüyünce terminal boyutu değişir, tuş basılmadan da
	//  ekranın yeni boyuta göre yeniden çizilmesi gerekir.)
	keyCh := make(chan Key, 32)
	go func() {
		for {
			k, okRead := reader.next()
			if !okRead {
				close(keyCh)
				return
			}
			keyCh <- k
		}
	}()

	winchCh := make(chan os.Signal, 4)
	signal.Notify(winchCh, syscall.SIGWINCH)
	defer signal.Stop(winchCh)

	// Dışarıdan kapatılırsak (SIGTERM/SIGINT) terminali restore ederek çık.
	termCh := make(chan os.Signal, 2)
	signal.Notify(termCh, syscall.SIGTERM, syscall.SIGINT)
	defer signal.Stop(termCh)

	for !app.Quit {
		w, h := getWinsize()
		app.TermHeight = h
		out.WriteString(render(app, w, h))
		out.Flush()
		select {
		case k, okRead := <-keyCh:
			if !okRead {
				return 0
			}
			app.HandleKey(k)
		case <-winchCh:
			// Boyut değişti: döngünün başına dön, yeni boyuta göre çiz.
		case <-termCh:
			return 0
		}
	}
	return 0
}

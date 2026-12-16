package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"syscall"
	"unicode/utf8"
	"unsafe"
)

// --- Terminal: raw mod + pencere boyutu (sadece standart kütüphane) ---

type winsize struct {
	Row, Col, Xpixel, Ypixel uint16
}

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

// --- Tuş okuma: byte akışını Key'e çevir ---

type keyReader struct {
	r *bufio.Reader
}

func (k *keyReader) next() (Key, bool) {
	rn, _, err := k.r.ReadRune()
	if err != nil {
		return Key{}, false
	}
	switch rn {
	case 27: // ESC veya kaçış dizisi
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
		// CSI son harfine kadar oku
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
	default:
		return Key{Type: KeyRune, Rune: rn}, true
	}
}

// --- Çizim ---

const (
	escReset   = "\033[0m"
	escBold    = "\033[1m"
	escDim     = "\033[2m"
	escCyan    = "\033[36m"
	escGreen   = "\033[32m"
	escRed     = "\033[31m"
	escYellow  = "\033[33m"
	escBlue    = "\033[34m"
	escGray    = "\033[90m"
	escWhite   = "\033[37m"
	escReverse = "\033[7m"
)

var helpLines = []string{
	"HAREKET",
	"j / ↓ ,  k / ↑           aşağı / yukarı",
	"gg ,  G / $              en üst / en alt",
	"H  M  L                  üst / orta / alt",
	"Ctrl-D / Ctrl-U , PgUp/Dn  yarım / tam sayfa",
	"5j , 12k                 sayı ile tekrarla",
	"GÖREV",
	"Space / x / l            tamamla / geri al",
	"i / a / o ,  O           altına / üstüne ekle",
	"e / Enter                düzenle",
	"dd ,  u                  sil , geri al",
	"p                        öncelik: yok ↓ * !",
	"J / K                    görevi aşağı / yukarı taşı",
	"Tab / h                  filtre: Tümü Aktif Bitti",
	"/ , n / N , Esc          ara, sonraki/önceki, temizle",
	"?  yardım     ·     q / Ctrl-C  çıkış",
	"Düzenleme: Enter kaydet · Esc iptal · Ctrl-U/W sil",
}

func repeat(s string, n int) string {
	if n <= 0 {
		return ""
	}
	return strings.Repeat(s, n)
}

// runeLen: ekrandaki genişlik (Türkçe karakterler 1 sayılır; emoji kullanmıyoruz)
func disp(text string, maxLen int) string {
	r := []rune(text)
	if len(r) > maxLen {
		r = r[:maxLen]
	}
	return string(r)
}

func dispLen(text string) int { return utf8.RuneCountInString(text) }

func render(app *App, w, h int) string {
	var b strings.Builder
	b.WriteString("\033[H\033[2J")
	if h < 8 || w < 24 {
		b.WriteString(escGray + "Terminal çok küçük" + escReset)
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

	move := func(y, x int) { fmt.Fprintf(&b, "\033[%d;%dH", y+1, x+1) }
	put := func(y, x int, s string) {
		move(y, x)
		b.WriteString(s)
	}

	// Çerçeve
	put(boxY, boxX, escGray+"╭"+repeat("─", innerW)+"╮"+escReset)
	for y := boxY + 1; y < boxY+boxH-1; y++ {
		put(y, boxX, escGray+"│"+escReset)
		put(y, boxX+boxW-1, escGray+"│"+escReset)
	}
	put(boxY+boxH-1, boxX, escGray+"╰"+repeat("─", innerW)+"╯"+escReset)

	tasks := app.Store.Tasks
	total, doneN := len(tasks), 0
	for _, t := range tasks {
		if t.Done {
			doneN++
		}
	}
	activeN := total - doneN

	put(boxY+1, boxX+1, escCyan+escBold+" ◈ TODO"+escReset)
	counts := fmt.Sprintf(" %d aktif · %d bitti ", activeN, doneN)
	put(boxY+1, boxX+boxW-1-dispLen(counts), escGray+counts+escReset)

	// Filtre sekmeleri
	var tabs strings.Builder
	for i, name := range ModeNames {
		if i == app.FilterMode {
			tabs.WriteString(" [" + name + "] ")
		} else {
			tabs.WriteString("  " + name + "  ")
		}
	}
	if app.Query != "" {
		tabs.WriteString("  /" + app.Query)
	}
	put(boxY+2, boxX+2, escGray+tabs.String()+escReset)

	// İlerleme çubuğu
	barMax := innerW - 4
	if barMax > 40 {
		barMax = 40
	}
	filled := 0
	pct := 0
	if total > 0 {
		filled = barMax * doneN / total
		pct = 100 * doneN / total
	}
	bar := repeat("▓", filled) + repeat("░", barMax-filled)
	put(boxY+3, boxX+2, escGreen+fmt.Sprintf(" %s %d%%", bar, pct)+escReset)

	listY0 := boxY + 5
	listY1 := boxY + boxH - 3
	page := listY1 - listY0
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
	if app.Offset < 0 {
		app.Offset = 0
	}

	vis := app.Visible()
	if len(vis) == 0 {
		empty := "○  Henüz görev yok"
		if total > 0 {
			empty = "∅  Bu filtrede görev yok"
		}
		put(listY0+2, boxX+4, escGray+escBold+empty+escReset)
		put(listY0+3, boxX+4, escGray+"i / o ile ekle   ·   ? yardım   ·   Tab filtre değiştir"+escReset)
	} else {
		for row := 0; row < page; row++ {
			pos := app.Offset + row
			if pos >= len(vis) {
				break
			}
			t := vis[pos].Task
			y := listY0 + row
			selected := pos == app.Cursor
			checkbox := "[ ]"
			if t.Done {
				checkbox = "[✓]"
			}
			prio := " "
			if t.Priority > 0 && t.Priority < 4 {
				prio = Priorities[t.Priority]
			}
			line := fmt.Sprintf(" %s %s %s ", checkbox, prio, t.Text)
			line = disp(line, innerW)
			if selected {
				pad := repeat(" ", innerW-dispLen(line))
				put(y, boxX+1, escReverse+escBold+line+pad+escReset)
			} else if t.Done {
				put(y, boxX+1, escGray+"\033[9m"+line+escReset)
			} else {
				prioColor := ""
				switch t.Priority {
				case 3:
					prioColor = escRed
				case 2:
					prioColor = escYellow
				case 1:
					prioColor = escBlue
				}
				move(y, boxX+1)
				b.WriteString(escGreen + escBold + fmt.Sprintf(" %s ", checkbox) + escReset)
				b.WriteString(prioColor + escBold + prio + " " + escReset)
				b.WriteString(escWhite + disp(t.Text, innerW-8) + escReset)
			}
		}
	}

	statusY := boxY + boxH - 2
	if len(vis) > 0 {
		info := fmt.Sprintf(" %d/%d ", app.Cursor+1, len(vis))
		put(statusY, boxX+boxW-1-dispLen(info), escGray+info+escReset)
	}

	footer := "j/k hareket · gg/G baş/son · Space ✓ · i ekle · e düzenle · dd sil · p öncelik · ? yardım · q çıkış"
	if app.InputMode != "" {
		label := " + "
		modeLabel := "[INSERT]"
		if app.InputMode == "edit" {
			label = " ✎ "
		} else if app.InputMode == "search" {
			label = " / "
			modeLabel = "[ARA]"
		}
		put(statusY, boxX+2, escCyan+escBold+label+string(app.InputText)+escReset)
		put(statusY, boxX+boxW-10, escRed+escBold+modeLabel+escReset)
		cx := boxX + 2 + dispLen(label) + app.InputPos
		fmt.Fprintf(&b, "\033[%d;%dH", statusY+1, cx+1)
		b.WriteString("\033[?25h") // imleci göster
	} else {
		b.WriteString("\033[?25l") // imleci gizle
		text := ""
		if app.Message != "" {
			text = " " + app.Message
		}
		prefix := strings.TrimSpace(app.Count + app.Pending)
		if prefix != "" {
			text += "    [" + prefix + "…]"
		}
		maxMsg := innerW - 8
		if len(vis) > 0 {
			maxMsg = innerW - 14
		}
		put(statusY, boxX+2, escGray+disp(text, maxMsg)+escReset)
		put(boxY+boxH, boxX+1, escGray+disp(footer, boxW)+escReset)
	}

	if app.ShowHelp {
		drawHelp(&b, w, h)
	}
	return b.String()
}

func drawHelp(b *strings.Builder, w, h int) {
	hw := 66
	if w-6 < hw {
		hw = w - 6
	}
	hh := len(helpLines) + 4
	if h-2 < hh {
		hh = h - 2
	}
	hx := (w - hw) / 2
	hy := (h - hh) / 2
	move := func(y, x int) { fmt.Fprintf(b, "\033[%d;%dH", y+1, x+1) }
	put := func(y, x int, s string) { move(y, x); b.WriteString(s) }

	for y := hy; y < hy+hh; y++ {
		put(y, hx+1, escGray+repeat(" ", hw)+escReset)
	}
	put(hy, hx, escCyan+escBold+"╭"+repeat("─", hw-2)+"╮"+escReset)
	for y := hy + 1; y < hy+hh-1; y++ {
		put(y, hx, escWhite+"│"+repeat(" ", hw-2)+"│"+escReset)
	}
	put(hy+hh-1, hx, escCyan+escBold+"╰"+repeat("─", hw-2)+"╯"+escReset)
	put(hy+1, hx+3, escCyan+escBold+"Kısayollar"+escReset)
	y := hy + 3
	for _, line := range helpLines {
		if line == "HAREKET" || line == "GÖREV" {
			put(y, hx+3, escGreen+escBold+line+escReset)
		} else if strings.HasPrefix(line, "Düzenleme:") {
			put(y, hx+3, escGray+disp(line, hw-6)+escReset)
		} else {
			put(y, hx+3, escWhite+disp(line, hw-6)+escReset)
		}
		y++
		if y >= hy+hh-2 {
			break
		}
	}
	put(hy+hh-2, hx+3, escGray+escDim+"Kapatmak için herhangi bir tuş"+escReset)
}

func runTUI(store *Store) int {
	fd := os.Stdin.Fd()
	old, ok := makeRaw(fd)
	out := bufio.NewWriter(os.Stdout)
	// Alternatif ekran + gizli imleç
	out.WriteString("\033[?1049h\033[?25l")
	out.Flush()

	app := NewApp(store)
	reader := &keyReader{r: bufio.NewReader(os.Stdin)}

	exit := func() int {
		out.WriteString("\033[?25h\033[?1049l")
		out.Flush()
		if ok && old != nil {
			restoreTerm(fd, old)
		}
		return 0
	}
	defer func() { _ = exit }()

	for !app.Quit {
		w, h := getWinsize()
		app.TermHeight = h
		out.WriteString(render(app, w, h))
		out.Flush()
		k, okRead := reader.next()
		if !okRead {
			break
		}
		app.HandleKey(k)
	}
	return 0
}

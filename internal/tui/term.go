package tui

import (
	"bufio"
	"fmt"
	todoapp "github.com/akamusti/todo/internal/app"
	"github.com/akamusti/todo/internal/config"
	"github.com/akamusti/todo/internal/i18n"
	"github.com/akamusti/todo/internal/store"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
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
	ok := ioctl(os.Stdout.Fd(), syscall.TIOCGWINSZ, unsafe.Pointer(&ws))
	return winsizeOr(ws, ok)
}

func winsizeOr(ws winsize, ok bool) (int, int) {
	if ok && ws.Col > 0 && ws.Row > 0 {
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

type keyReader struct {
	r  *bufio.Reader
	fd int // poll için (negatifse poll yok)
}

// waitReadable fd'ye ms süre bekleyerek veri gelip gelmediğini söyler.
func waitReadable(fd int, ms int) bool {
	if fd < 0 || fd >= 1024 { // FD_SETSIZE: Bits[16] sınırı, aksi hâlde panic
		return false
	}
	var rfds syscall.FdSet
	rfds.Bits[fd/64] |= 1 << (uint(fd) % 64)
	tv := syscall.NsecToTimeval(int64(ms) * int64(time.Millisecond))
	n, err := syscall.Select(fd+1, &rfds, nil, nil, &tv)
	return err == nil && n > 0
}

func (k *keyReader) next() (todoapp.Key, bool) {
	rn, _, err := k.r.ReadRune()
	if err != nil {
		return todoapp.Key{}, false
	}
	switch rn {
	case 27:
		if k.r.Buffered() == 0 && !waitReadable(k.fd, 25) {
			// Tek başına ESC (dizi yoksa 25ms bekle; bölük gelen dizileri de yakala)
			return todoapp.Key{Type: todoapp.KeyEsc}, true
		}
		b, err := k.r.ReadByte()
		if err != nil {
			return todoapp.Key{Type: todoapp.KeyEsc}, true
		}
		if b != '[' && b != 'O' {
			k.r.UnreadByte()
			return todoapp.Key{Type: todoapp.KeyEsc}, true
		}
		var seq []byte
		isMouse := false
		release := false
		for {
			if k.r.Buffered() == 0 && !waitReadable(k.fd, 25) {
				break
			}
			c, err := k.r.ReadByte()
			if err != nil {
				break
			}
			seq = append(seq, c)
			if len(seq) == 1 && c == '<' {
				isMouse = true
				continue
			}
			if isMouse {
				if c == 'M' || c == 'm' {
					release = c == 'm'
					break
				}
				if len(seq) > 24 {
					break
				}
				continue
			}
			if (c >= 'A' && c <= 'Z') || c == '~' || c == 'Z' {
				break
			}
			if len(seq) > 6 {
				break
			}
		}
		if isMouse {
			return parseMouseSeq(seq, release, k)
		}
		s := string(seq)
		// Odak (ESC[I/O) ve SS3 F1-F4 dizileri olay değildir: atla.
		if s == "200~" {
			return k.readPaste()
		}
		switch s {
		case "I", "O", "P", "Q", "R", "S", "201~":
			return k.next()
		}
		switch {
		case strings.HasSuffix(s, "A"):
			return todoapp.Key{Type: todoapp.KeyUp}, true
		case strings.HasSuffix(s, "B"):
			return todoapp.Key{Type: todoapp.KeyDown}, true
		case strings.HasSuffix(s, "C"):
			return todoapp.Key{Type: todoapp.KeyRight}, true
		case strings.HasSuffix(s, "D"):
			return todoapp.Key{Type: todoapp.KeyLeft}, true
		case strings.HasSuffix(s, "H"):
			return todoapp.Key{Type: todoapp.KeyHome}, true
		case strings.HasSuffix(s, "F"):
			return todoapp.Key{Type: todoapp.KeyEnd}, true
		case s == "Z":
			return todoapp.Key{Type: todoapp.KeyBacktab}, true
		case strings.HasPrefix(s, "5"):
			return todoapp.Key{Type: todoapp.KeyPgUp}, true
		case strings.HasPrefix(s, "6"):
			return todoapp.Key{Type: todoapp.KeyPgDn}, true
		case strings.HasPrefix(s, "3"):
			return todoapp.Key{Type: todoapp.KeyDelete}, true
		case strings.HasPrefix(s, "1") || strings.HasPrefix(s, "7"):
			return todoapp.Key{Type: todoapp.KeyHome}, true
		case strings.HasPrefix(s, "4") || strings.HasPrefix(s, "8"):
			return todoapp.Key{Type: todoapp.KeyEnd}, true
		}
		return todoapp.Key{Type: todoapp.KeyEsc}, true
	case '\r', '\n':
		return todoapp.Key{Type: todoapp.KeyEnter}, true
	case '\t':
		return todoapp.Key{Type: todoapp.KeyTab}, true
	case 127, 8:
		return todoapp.Key{Type: todoapp.KeyBackspace}, true
	case 3:
		return todoapp.Key{Type: todoapp.KeyCtrlC}, true
	case 4:
		return todoapp.Key{Type: todoapp.KeyCtrlD}, true
	case 21:
		return todoapp.Key{Type: todoapp.KeyCtrlU}, true
	case 23:
		return todoapp.Key{Type: todoapp.KeyCtrlW}, true
	case 1:
		return todoapp.Key{Type: todoapp.KeyCtrlA}, true
	case 5:
		return todoapp.Key{Type: todoapp.KeyCtrlE}, true
	case 11:
		return todoapp.Key{Type: todoapp.KeyCtrlK}, true
	case 16:
		return todoapp.Key{Type: todoapp.KeyCtrlP}, true
	case 14:
		return todoapp.Key{Type: todoapp.KeyCtrlN}, true
	default:
		return todoapp.Key{Type: todoapp.KeyRune, Rune: rn}, true
	}
}

// shouldRedrawOnTick: ticker uyandığında ekran yeniden çizilmeli mi?
// Yalnızca bildirim az önce süresi dolduysa veya dakika değiştiyse (saat) çizer;
// boşta her 500ms'de tam ekran yeniden çizme yapılmaz.
func shouldRedrawOnTick(now time.Time, a *todoapp.App, wasActive bool, lastMinute int) (bool, bool, int) {
	active := a.MessageActiveAt(now)
	redraw := (wasActive && !active) || now.Minute() != lastMinute
	return redraw, active, now.Minute()
}

func Run(store *store.Store) int {
	fd := os.Stdin.Fd()
	old, ok := makeRaw(fd)
	out := bufio.NewWriter(os.Stdout)
	out.WriteString("\033[?1049h\033[?25l\033[?1000h\033[?1002h\033[?1006h\033[?2004h")
	out.Flush()

	app := todoapp.NewApp(store)
	if config.Current.Sidebar != nil {
		app.ShowSidebar = *config.Current.Sidebar
	}
	reader := &keyReader{r: bufio.NewReader(os.Stdin), fd: int(os.Stdin.Fd())}

	defer func() {
		out.WriteString("\033[?2004l\033[?1006l\033[?1002l\033[?1000l\033[?25h\033[?1049l")
		out.Flush()
		if ok && old != nil {
			restoreTerm(fd, old)
		}
	}()

	// Tuşları ayrı goroutine'de oku; ana döngü SIGWINCH'te de uyanabilsin.
	// (Ctrl++ ile font büyüyünce terminal boyutu değişir, tuş basılmadan da
	//  ekranın yeni boyuta göre yeniden çizilmesi gerekir.)
	keyCh := make(chan todoapp.Key, 32)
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

	// Bildirimlerin süresi dolunca ekranı kendiliğinden tazele.
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	renderNow := func() {
		w, h := getWinsize()
		app.TermHeight = h
		out.WriteString(render(app, w, h))
		out.Flush()
	}
	renderNow()
	wasActive := app.MessageActive()
	lastMin := time.Now().Minute()
	track := func() {
		wasActive = app.MessageActive()
		lastMin = time.Now().Minute()
	}
	for !app.Quit {
		select {
		case k, okRead := <-keyCh:
			if !okRead {
				return 0
			}
			w, h := getWinsize()
			if k.Type == todoapp.KeyMousePress || k.Type == todoapp.KeyWheelUp || k.Type == todoapp.KeyWheelDown {
				handleMouse(app, k, w, h)
			} else {
				app.HandleKey(k)
			}
			if !app.Quit {
				renderNow()
				track()
			}
		case <-winchCh:
			renderNow()
			track()
		case <-ticker.C:
			var redraw bool
			redraw, wasActive, lastMin = shouldRedrawOnTick(time.Now(), app, wasActive, lastMin)
			if redraw {
				renderNow()
			}
		case <-termCh:
			return 0
		}
	}
	return 0
}

// parseMouseSeq: "<b;x;yM" gövdesini fare olayına çevirir.
func parseMouseSeq(seq []byte, release bool, k *keyReader) (todoapp.Key, bool) {
	if release {
		return k.next() // bırakma olayı yoksayılır
	}
	body := strings.TrimSuffix(string(seq[1:]), "M")
	parts := strings.Split(body, ";")
	if len(parts) != 3 {
		return todoapp.Key{Type: todoapp.KeyEsc}, true
	}
	var b, x, y int
	if _, err := fmt.Sscanf(parts[0], "%d", &b); err != nil {
		return todoapp.Key{Type: todoapp.KeyEsc}, true
	}
	if _, err := fmt.Sscanf(parts[1], "%d", &x); err != nil {
		return todoapp.Key{Type: todoapp.KeyEsc}, true
	}
	if _, err := fmt.Sscanf(parts[2], "%d", &y); err != nil {
		return todoapp.Key{Type: todoapp.KeyEsc}, true
	}
	if b&64 != 0 { // tekerlek biti
		if b&1 == 0 {
			return todoapp.Key{Type: todoapp.KeyWheelUp, X: x, Y: y}, true
		}
		return todoapp.Key{Type: todoapp.KeyWheelDown, X: x, Y: y}, true
	}
	return todoapp.Key{Type: todoapp.KeyMousePress, X: x, Y: y, Button: b & 3}, true
}

// handleMouse: tıklama/tekerlek olaylarını uygulama eylemine çevirir.
func handleMouse(a *todoapp.App, k todoapp.Key, w, h int) {
	switch k.Type {
	case todoapp.KeyWheelDown, todoapp.KeyWheelUp:
		down := k.Type == todoapp.KeyWheelDown
		switch {
		case a.InputMode != "":
			return // yazarken tekerlek metni kirletmesin
		case a.PaletteOpen:
			kt := todoapp.KeyDown
			if !down {
				kt = todoapp.KeyUp
			}
			for i := 0; i < 3; i++ {
				a.HandleKey(todoapp.Key{Type: kt})
			}
		case a.ShowHelp || a.ShowWhichKey || a.ConfirmDelete:
			return // modal popup'larda tekerlek yok sayılır
		default:
			r := 'j'
			if !down {
				r = 'k'
			}
			for i := 0; i < 3; i++ {
				a.HandleKey(todoapp.Key{Type: todoapp.KeyRune, Rune: r})
			}
		}
		return
	case todoapp.KeyMousePress:
		if a.InputMode != "" || a.PaletteOpen || a.ShowHelp ||
			a.ShowWhichKey || a.ShowSettings || a.ConfirmDelete {
			return
		}
		if a.Dashboard {
			// Menü satırına tıklama öğeyi seçer (çalıştırma Enter/çift tıkla değil, tek tık seçim)
			_, _, _, menuY := dashboardLayout(h)
			row := k.Y - 1
			items := todoapp.DashboardItems()
			if idx := row - menuY; idx >= 0 && idx < len(items) {
				a.DashIndex = idx
				a.ExecuteDashboard(items[idx].ID)
			}
			return
		}
		cx, cy := k.X-1, k.Y-1
		setFilter := func(m int) {
			a.Visual = false
			if a.FilterMode != m {
				a.FilterMode = m
				a.Cursor, a.Offset = 0, 0
				a.Say(i18n.S.FilterMsgs[m])
			}
		}
		if cy == 0 { // sekme çubuğu (drawTabline ile aynı genişlikler)
			cnt := modeCounts(a)
			icons := []string{"●", "○", "✓", "◉", "◐", "!", "◷", "▦"}
			x := 0
			for i, name := range i18n.S.Modes {
				label := fmt.Sprintf(" %s %s %d ×", icons[i], name, cnt[i])
				width := dispLen(label) + 2
				if i > 0 && x+width > w {
					break // çizilmeyen sekmeye tıklama sayılmaz
				}
				if cx >= x && cx < x+width {
					setFilter(i)
					return
				}
				x += width
			}
			return
		}
		if a.FilterMode == 7 && cx >= mainXFor(a) {
			gx, gy := calendarGridOrigin(a, w, h)
			eff := a.EffectiveCalDate()
			first := time.Date(eff.Year(), eff.Month(), 1, 0, 0, 0, 0, eff.Location())
			offset := (int(first.Weekday()) + 6) % 7
			days := first.AddDate(0, 1, -1).Day()
			if cy > gy && cx >= gx && cx < gx+42 {
				cell := (cy-(gy+1))*7 + (cx-gx)/6
				if dayNum := cell - offset + 1; dayNum >= 1 && dayNum <= days {
					a.CalDate = time.Date(first.Year(), first.Month(), dayNum, 0, 0, 0, 0, first.Location())
				}
			}
			return
		}
		if a.ShowSidebar && cx < sideW { // sidebar filtre satırları (bölüm başlığından sonra)
			if idx := cy - 4; idx >= 0 && idx < len(i18n.S.Modes) {
				setFilter(idx)
			}
			return
		}
		// görev listesi: satır 2'den itibaren
		if cy >= 2 {
			pos := a.Offset + (cy - 2)
			if pos >= 0 && pos < len(a.Visible()) {
				a.Cursor = pos
			}
		}
	}
}

// readPaste: ESC[200~ ile ESC[201~ arasındaki içeriği tek Paste olayına çevirir.
func (k *keyReader) readPaste() (todoapp.Key, bool) {
	var txt []rune
	for {
		if k.r.Buffered() == 0 && !waitReadable(k.fd, 50) {
			break
		}
		rn, _, err := k.r.ReadRune()
		if err != nil {
			break
		}
		if rn == 0x1b {
			var peek []rune
			matched := true
			for _, want := range []rune{'[', '2', '0', '1', '~'} {
				if k.r.Buffered() == 0 && !waitReadable(k.fd, 25) {
					matched = false
					break
				}
				c, _, err := k.r.ReadRune()
				if err != nil {
					matched = false
					break
				}
				peek = append(peek, c)
				if c != want {
					matched = false
					break
				}
			}
			if matched {
				break
			}
			txt = append(txt, 0x1b)
			txt = append(txt, peek...)
			continue
		}
		txt = append(txt, rn)
	}
	return todoapp.Key{Type: todoapp.KeyPaste, Text: string(txt)}, true
}

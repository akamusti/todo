package tui

import (
	"bufio"
	todoapp "github.com/akamusti/todo/internal/app"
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
		for {
			if k.r.Buffered() == 0 && !waitReadable(k.fd, 25) {
				break
			}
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

func Run(store *store.Store) int {
	fd := os.Stdin.Fd()
	old, ok := makeRaw(fd)
	out := bufio.NewWriter(os.Stdout)
	out.WriteString("\033[?1049h\033[?25l")
	out.Flush()

	app := todoapp.NewApp(store)
	reader := &keyReader{r: bufio.NewReader(os.Stdin), fd: int(os.Stdin.Fd())}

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

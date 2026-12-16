package tui

import (
	"bufio"
	todoapp "github.com/akamusti/todo/internal/app"
	"github.com/akamusti/todo/internal/store"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Her boyutta (Ctrl++ ile küçülen pencere dahil) panic olmamalı,
// küçük boyutta dashboard menüsü ve popup'lar yine görünmeli.

func tempStore(t *testing.T) *store.Store {
	t.Helper()
	s := store.NewStore(filepath.Join(t.TempDir(), "t.json"))
	s.Tasks = []store.Task{{Text: "bir"}, {Text: "iki"}, {Text: "üç"}}
	s.Save()
	return s
}

func TestRenderSizes(t *testing.T) {
	sizes := [][2]int{{110, 28}, {72, 18}, {71, 17}, {60, 16}, {50, 14}, {30, 10}, {24, 8}, {200, 50}}
	mkApp := func(dash bool) *todoapp.App {
		s := tempStore(t)
		a := todoapp.NewApp(s)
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

func TestInputWindowScrolling(t *testing.T) {
	text := []rune("0123456789ABCDEFGHIJ") // 20 karakter
	cases := []struct{ pos, avail, wantStart, wantEnd int }{
		{0, 10, 0, 10},
		{5, 10, 0, 10},
		{10, 10, 1, 11},
		{15, 10, 6, 16},
		{20, 10, 10, 20}, // pos == len (imleç sonda)
	}
	for _, c := range cases {
		start, end := inputWindow(text, c.pos, c.avail)
		if start != c.wantStart || end != c.wantEnd {
			t.Errorf("pos=%d avail=%d: got [%d,%d) want [%d,%d)", c.pos, c.avail, start, end, c.wantStart, c.wantEnd)
		}
		if c.pos < start || c.pos > end {
			t.Errorf("imleç görünür pencerede değil: pos=%d [%d,%d)", c.pos, start, end)
		}
	}
}

func TestDisplayWidthWideChars(t *testing.T) {
	if got := dispLen("hello"); got != 5 {
		t.Errorf("ascii: %d", got)
	}
	if got := dispLen("你好世界"); got != 8 {
		t.Errorf("CJK genişliği 8 olmalıydı, %d", got)
	}
	if got := dispLen("e\u0301"); got != 1 {
		t.Errorf("birleşik aksan 1 olmalıydı, %d", got)
	}
	if got := dispLen("a😀b"); got != 4 {
		t.Errorf("emoji 2 hücre: %d", got)
	}
	if got := disp("你好世界", 5); got != "你好" {
		t.Errorf("genişliğe göre kırpma: %q", got)
	}
	if got := disp("a😀b", 3); got != "a😀" {
		t.Errorf("emoji kırpma: %q", got)
	}
	if got := disp("abc", 0); got != "" {
		t.Errorf("sıfır genişlik boş olmalı: %q", got)
	}
	if _, cur := windowText([]rune("你好"), 2, 10); cur != 4 {
		t.Errorf("imleç genişliği 4 olmalıydı, %d", cur)
	}
}

func TestKeyReaderSplitEscapeSequence(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	go func() {
		_, _ = w.Write([]byte{27})
		time.Sleep(5 * time.Millisecond) // aynı pakette değil, bölük geldikçe
		_, _ = w.Write([]byte("[B"))
	}()
	kr := &keyReader{r: bufio.NewReader(r), fd: int(r.Fd())}
	k, ok := kr.next()
	if !ok || k.Type != todoapp.KeyDown {
		t.Fatalf("bölük ok tuşu Down olmalıydı: %+v ok=%v", k, ok)
	}
	_ = w.Close()
}

func TestKeyReaderEscAlone(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	go func() { _, _ = w.Write([]byte{27}) }()
	kr := &keyReader{r: bufio.NewReader(r), fd: int(r.Fd())}
	k, ok := kr.next()
	if !ok || k.Type != todoapp.KeyEsc {
		t.Fatalf("tek ESC, Esc olmalıydı: %+v ok=%v", k, ok)
	}
	_ = w.Close()
}

func TestWaitReadableGuardsBadFd(t *testing.T) {
	if waitReadable(-1, 1) {
		t.Error("-1 fd okunabilir sayılmamalı")
	}
	if waitReadable(5000, 1) {
		t.Error("FD_SETSIZE üstü fd okunabilir sayılmamalı (panic de olmamalı)")
	}
}

func TestSmallTerminalPopupsVisible(t *testing.T) {
	s := tempStore(t)
	a := todoapp.NewApp(s)
	a.Dashboard = false
	a.OpenPalette()
	if out := render(a, 30, 10); !strings.Contains(out, "Komut") {
		t.Fatal("küçük terminalde palet başlığı görünmeliydi")
	}
	a.PaletteOpen = false
	a.OpenSettings()
	if out := render(a, 30, 10); !strings.Contains(out, "Ayarlar") {
		t.Fatal("küçük terminalde ayarlar başlığı görünmeliydi")
	}
	a.ShowSettings = false
	a.StartInput("add", "kısa")
	if out := render(a, 30, 10); !strings.Contains(out, "kısa") {
		t.Fatal("küçük terminalde input popup'ı görünmeliydi")
	}
}

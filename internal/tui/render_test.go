package tui

import (
	"bufio"
	"fmt"
	todoapp "github.com/akamusti/todo/internal/app"
	"github.com/akamusti/todo/internal/i18n"
	"github.com/akamusti/todo/internal/store"
	"github.com/akamusti/todo/internal/theme"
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

func TestCanvasBackgroundPrefix(t *testing.T) {
	if theme.TH.BgDarkBg == "" {
		t.Skip("NO_COLOR ortamında arka plan yok")
	}
	c := &canvas{w: 20, h: 3}
	c.fillRow(0)
	c.put(0, 0, theme.TH.Fg+"X")
	if !strings.Contains(c.b.String(), theme.TH.BgDarkBg+theme.TH.Fg+"X") {
		t.Fatal("foreground-only segment, zemin rengiyle başlamalıydı (yama bug'ı)")
	}
	// Float sonrası zemin editör rengine geri dönmeli
	// Segment İÇİNDEKİ Reset de zemini geri getirmeli ("! yüksek" bug'ı buydu)
	c.put(1, 0, theme.TH.Fg+"a"+theme.Reset+theme.TH.Fg+"b"+theme.Reset)
	if !strings.Contains(c.b.String(), theme.Reset+theme.TH.BgDarkBg+theme.TH.Fg+"b") {
		t.Fatal("iç Reset sonrası zemin geri basılmalıydı")
	}
	c2 := &canvas{w: 30, h: 10}
	c2.fillRow(0)
	floatBox(c2, 30, 10, 12, 5, theme.TH.Blue, "t")
	c2.put(0, 0, theme.TH.Fg+"Y")
	if !strings.Contains(c2.b.String(), theme.TH.BgDarkBg+theme.TH.Fg+"Y") {
		t.Fatal("float sonrası zemin BgDarkBg olmalıydı")
	}
}

func TestPopupContentUsesFloatBg(t *testing.T) {
	if theme.TH.FloatBg == "" {
		t.Skip("NO_COLOR ortamında arka plan yok")
	}
	s := tempStore(t)
	a := todoapp.NewApp(s)
	a.Dashboard = false
	a.StartInput("add", "deneme")
	out := render(a, 110, 28)
	want := theme.TH.FloatBg + theme.TH.Blue + theme.Bold + "›"
	if !strings.Contains(out, want) {
		t.Fatal("popup içeriği FloatBg zeminini taşımalıydı (yama bug'ı)")
	}
}

func TestSettingsShowsNoColorSuffix(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	s := tempStore(t)
	a := todoapp.NewApp(s)
	a.Dashboard = false
	a.OpenSettings()
	out := render(a, 110, 28)
	if !strings.Contains(out, "(NO_COLOR)") {
		t.Fatal("NO_COLOR aktifken tema satırında (NO_COLOR) uyarısı olmalıydı")
	}
}

// simulateScreen: ANSI çıkışını son ekran hâline çevirir (test yardımcısı).
func simulateScreen(out string, w, h int) []string {
	grid := make([][]rune, h)
	for i := range grid {
		grid[i] = make([]rune, w)
		for j := range grid[i] {
			grid[i][j] = ' '
		}
	}
	x, y := 0, 0
	rs := []rune(out)
	for i := 0; i < len(rs); {
		if rs[i] == 0x1b && i+1 < len(rs) && rs[i+1] == '[' {
			j := i + 2
			for j < len(rs) && !(rs[j] >= '@' && rs[j] <= '~') {
				j++
			}
			if j >= len(rs) {
				break
			}
			params := string(rs[i+2 : j])
			switch rs[j] {
			case 'H':
				yy, xx := 1, 1
				fmt.Sscanf(params, "%d;%d", &yy, &xx)
				y, x = yy-1, xx-1
			case 'J':
				for a := range grid {
					for b := range grid[a] {
						grid[a][b] = ' '
					}
				}
			}
			i = j + 1
			continue
		}
		if rs[i] == '\n' {
			y++
			x = 0
			i++
			continue
		}
		if rs[i] == '\r' {
			x = 0
			i++
			continue
		}
		if y >= 0 && y < h && x >= 0 && x < w {
			grid[y][x] = rs[i]
		}
		x++
		i++
	}
	lines := make([]string, h)
	for i := range grid {
		lines[i] = string(grid[i])
	}
	return lines
}

func TestStatuslineLongQueryTruncated(t *testing.T) {
	s := tempStore(t)
	a := todoapp.NewApp(s)
	a.Dashboard = false
	a.Query = strings.Repeat("q", 60)
	lines := simulateScreen(render(a, 72, 18), 72, 18)
	last := lines[17]
	if !strings.Contains(last, "UTF-8") {
		t.Fatalf("sağ segment bozuldu: %q", last)
	}
	if n := strings.Count(last, "q"); n > 11 {
		t.Fatalf("uzun sorgu statusline'ı ezmemeliydi (q sayısı=%d): %q", n, last)
	}
}

func TestSidebarStatsVisibleAtSmallHeight(t *testing.T) {
	s := tempStore(t)
	a := todoapp.NewApp(s)
	a.Dashboard = false
	lines := simulateScreen(render(a, 110, 18), 110, 18)
	joined := strings.Join(lines, "\n")
	if !strings.Contains(joined, "İSTATİSTİK") || !strings.Contains(joined, "toplam") || !strings.Contains(joined, "biten") {
		t.Fatalf("h=18'de istatistik görünmeliydi:\n%s", joined)
	}
}

func TestMouseReaderSequences(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	kr := &keyReader{r: bufio.NewReader(r), fd: int(r.Fd())}

	_, _ = w.WriteString("\x1b[<0;10;5M")
	k, ok := kr.next()
	if !ok || k.Type != todoapp.KeyMousePress || k.X != 10 || k.Y != 5 || k.Button != 0 {
		t.Fatalf("sol tıklama: %+v ok=%v", k, ok)
	}
	_, _ = w.WriteString("\x1b[<65;3;4M")
	k, ok = kr.next()
	if !ok || k.Type != todoapp.KeyWheelDown {
		t.Fatalf("tekerlek aşağı: %+v ok=%v", k, ok)
	}
	// Bırakma (release) yoksayılmalı, sonraki tuş okunmalı
	_, _ = w.WriteString("\x1b[<0;10;5mj")
	k, ok = kr.next()
	if !ok || k.Type != todoapp.KeyRune || k.Rune != 'j' {
		t.Fatalf("release sonrası j: %+v ok=%v", k, ok)
	}
	_ = w.Close()
}

func TestHandleMouseClicks(t *testing.T) {
	s := tempStore(t)
	a := todoapp.NewApp(s)
	a.Dashboard = false

	handleMouse(a, todoapp.Key{Type: todoapp.KeyWheelDown}, 110, 28)
	if a.Cursor != 2 {
		t.Fatalf("tekerlek aşağı imleci sona taşımalıydı, %d", a.Cursor)
	}
	handleMouse(a, todoapp.Key{Type: todoapp.KeyWheelUp}, 110, 28)
	if a.Cursor != 0 {
		t.Fatalf("tekerlek yukarı başa almalıydı (3 adım), %d", a.Cursor)
	}
	// Görev satırına tıklama (ekran satırı 3 -> ikinci görev)
	handleMouse(a, todoapp.Key{Type: todoapp.KeyMousePress, X: 40, Y: 4, Button: 0}, 110, 28)
	if a.Cursor != 1 {
		t.Fatalf("satır tıklaması imleci taşımalıydı, %d", a.Cursor)
	}
	// Sekme çubuğunda ikinci sekmeye tıklama (Aktif)
	handleMouse(a, todoapp.Key{Type: todoapp.KeyMousePress, X: 20, Y: 1, Button: 0}, 110, 28)
	if a.FilterMode != 1 {
		t.Fatalf("sekme tıklaması filtreyi Aktif yapmalıydı, %d", a.FilterMode)
	}
	// Sidebar'da üçüncü filtre satırına tıklama (Bitti, ekran satırı 7)
	handleMouse(a, todoapp.Key{Type: todoapp.KeyMousePress, X: 5, Y: 7, Button: 0}, 110, 28)
	if a.FilterMode != 2 {
		t.Fatalf("sidebar tıklaması filtreyi Bitti yapmalıydı, %d", a.FilterMode)
	}
}

func TestHandleMouseAllTabsAndSidebarRows(t *testing.T) {
	s := tempStore(t)
	a := todoapp.NewApp(s)
	a.Dashboard = false

	// Tüm sekme modları (6 mod) tıklanabilmeli, panic olmamalı.
	cnt := modeCounts(a)
	icons := []string{"●", "○", "✓", "◉", "◐", "!", "◷", "▦"}
	x := 0
	for i, name := range i18n.S.Modes {
		width := dispLen(fmt.Sprintf(" %s %s %d ×", icons[i], name, cnt[i])) + 2
		handleMouse(a, todoapp.Key{Type: todoapp.KeyMousePress, X: x + 2, Y: 1, Button: 0}, 200, 30)
		if a.FilterMode != i {
			t.Fatalf("sekme %d (%s) tıklaması filtreyi %d yapmalıydı, %d", i, name, i, a.FilterMode)
		}
		x += width
	}
	// Sidebar'daki tüm filtre satırları tıklanabilmeli (son mod Gecikmiş dahil).
	for i := range i18n.S.Modes {
		a.FilterMode = 0
		handleMouse(a, todoapp.Key{Type: todoapp.KeyMousePress, X: 5, Y: 4 + i + 1, Button: 0}, 200, 30)
		if a.FilterMode != i {
			t.Fatalf("sidebar satır %d tıklaması filtreyi %d yapmalıydı, %d", i, i, a.FilterMode)
		}
	}
}

func TestSelectedRowAccentBar(t *testing.T) {
	if theme.TH.SelBg == "" || theme.TH.BlueBg == "" {
		t.Skip("NO_COLOR ortamında seçim rengi yok")
	}
	s := tempStore(t)
	a := todoapp.NewApp(s)
	a.Dashboard = false
	out := render(a, 110, 28)
	if !strings.Contains(out, theme.TH.BlueBg+theme.TH.Black+"●") {
		t.Fatal("seçili satırda parlak aksan çubuğu (●) olmalıydı")
	}
	if !strings.Contains(out, theme.TH.SelBg+theme.TH.Fg+theme.Bold) {
		t.Fatal("seçili görev satırı SelBg zemini taşımalıydı")
	}
}

func TestDashboardMouseClickExecutes(t *testing.T) {
	s := tempStore(t)
	a := todoapp.NewApp(s) // dashboard açık
	_, _, _, menuY := dashboardLayout(28)
	// 2. öğe (Yeni görev ekle) tıklanırsa çalışmalı: input açılır
	handleMouse(a, todoapp.Key{Type: todoapp.KeyMousePress, X: 55, Y: menuY + 1 + 1, Button: 0}, 110, 28)
	if a.Dashboard || a.InputMode != "add" {
		t.Fatalf("tıklama Yeni görev ekle'yi çalıştırmalıydı: dashboard=%v input=%q", a.Dashboard, a.InputMode)
	}
}

func TestReaderSkipsFocusAndPasteMarkers(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	kr := &keyReader{r: bufio.NewReader(r), fd: int(r.Fd())}

	// Focus dizisi atlanır, yapıştırma içeriği tek Paste olayı olur.
	_, _ = w.WriteString("\x1b[I\x1b[200~ab\x1b[201~j")
	k, ok := kr.next()
	if !ok || k.Type != todoapp.KeyPaste || k.Text != "ab" {
		t.Fatalf("paste olayı gelmeliydi: %+v ok=%v", k, ok)
	}
	k, _ = kr.next()
	if k.Type != todoapp.KeyRune || k.Rune != 'j' {
		t.Fatalf("paste sonrası j gelmeliydi: %+v", k)
	}
	// F1 (SS3) atlanır.
	_, _ = w.WriteString("\x1bOPj")
	k, _ = kr.next()
	if k.Type != todoapp.KeyRune || k.Rune != 'j' {
		t.Fatalf("F1 atlanıp j gelmeliydi: %+v", k)
	}
	_ = w.Close()
}

func TestWinsizeFallback(t *testing.T) {
	if w, h := winsizeOr(winsize{Row: 0, Col: 100}, true); w != 80 || h != 24 {
		t.Fatalf("satır=0 fallback vermeliydi: %d,%d", w, h)
	}
	if w, h := winsizeOr(winsize{Row: 30, Col: 0}, true); w != 80 || h != 24 {
		t.Fatalf("sütun=0 fallback vermeliydi: %d,%d", w, h)
	}
	if w, h := winsizeOr(winsize{Row: 30, Col: 100}, true); w != 100 || h != 30 {
		t.Fatalf("normal boyut korunmalıydı: %d,%d", w, h)
	}
	if w, h := winsizeOr(winsize{}, false); w != 80 || h != 24 {
		t.Fatalf("ioctl başarısızsa fallback: %d,%d", w, h)
	}
}

func TestWheelInModalStates(t *testing.T) {
	s := tempStore(t)
	a := todoapp.NewApp(s)
	a.Dashboard = false
	// Palet açıkken: tekerlek sorguya yazmamalı, seçimde gezmeli
	a.OpenPalette()
	handleMouse(a, todoapp.Key{Type: todoapp.KeyWheelDown}, 110, 28)
	if len(a.PaletteQuery) != 0 {
		t.Fatalf("palet sorgusu kirlenmemeliydi: %q", a.PaletteQuery)
	}
	if a.PaletteIndex != 3 {
		t.Fatalf("palet seçimi 3 adım ilerlemeliydi, idx=%d", a.PaletteIndex)
	}
	// Input açıkken: tekerlek yok sayılmalı
	a.PaletteOpen = false
	a.StartInput("add", "")
	handleMouse(a, todoapp.Key{Type: todoapp.KeyWheelDown}, 110, 28)
	if len(a.InputText) != 0 {
		t.Fatalf("input metni kirlenmemeliydi: %q", a.InputText)
	}
}

func TestTinyClassicDashboardShowsItems(t *testing.T) {
	s := tempStore(t)
	a := todoapp.NewApp(s) // dashboard açık, klasik düzene düşecek boyutta
	out := render(a, 40, 10)
	if !strings.Contains(out, "Görevleri aç") {
		t.Fatal("40x10'da dashboard menüsü ilk öğesi görünmeliydi")
	}
	a.DashIndex = 7 // Çıkış seçili: pencere onu göstermeli
	out = render(a, 50, 14)
	if !strings.Contains(out, "Çıkış") {
		t.Fatal("seçili öğe (Çıkış) küçük pencerede de görünmeliydi")
	}
}

func TestHelpShowsAllLinesAtSmallHeight(t *testing.T) {
	s := tempStore(t)
	a := todoapp.NewApp(s)
	a.Dashboard = false
	a.ShowHelp = true
	out := render(a, 110, 18)
	if !strings.Contains(out, "Ctrl-C") {
		t.Fatal("h=18'de yardımın son satırı (q / Ctrl-C) görünmeliydi")
	}
}

func TestRenderShowsDueSuffix(t *testing.T) {
	s := tempStore(t)
	todayStr := time.Now().Format("2006-01-02")
	s.Tasks = append(s.Tasks, store.Task{Text: "tarihli xyz", Due: todayStr})
	s.Save()
	a := todoapp.NewApp(s)
	a.Dashboard = false
	out := render(a, 110, 28)
	if !strings.Contains(out, "tarihli xyz") {
		t.Fatal("görev görünmeliydi")
	}
	if !strings.Contains(out, i18n.S.DueToday) {
		t.Fatal("bugün etiketi görünmeliydi")
	}
}

func TestInputFloatShowsDuePicker(t *testing.T) {
	if theme.TH.SelBg == "" {
		t.Skip("NO_COLOR ortamında arka plan yok")
	}
	s := tempStore(t)
	a := todoapp.NewApp(s)
	a.Dashboard = false
	a.StartInput("add", "deneme")
	out := render(a, 110, 28)
	if !strings.Contains(out, i18n.S.DueLabel) {
		t.Fatal("popup'ta son tarih seçicisi etiketi olmalıydı")
	}
	a.HandleKey(todoapp.Key{Type: todoapp.KeyTab}) // Bugün seçili
	out = render(a, 110, 28)
	want := theme.TH.SelBg + theme.TH.Fg + theme.Bold + " " + i18n.S.DueToday + " "
	if !strings.Contains(out, want) {
		t.Fatal("Tab sonrası Bugün seçili görünmeliydi")
	}
}

func TestCustomDateErrorTruncatedToFloat(t *testing.T) {
	s := tempStore(t)
	a := todoapp.NewApp(s)
	a.Dashboard = false
	a.StartInput("add", "x")
	a.InputDueCustom = true
	a.InputDueError = strings.Repeat("x", 100)
	out := render(a, 110, 28)
	if strings.Contains(out, strings.Repeat("x", 80)) {
		t.Fatal("hata metni float kutusuna sığacak şekilde kırpılmalıydı")
	}
}

func TestSidebarHiddenRender(t *testing.T) {
	s := tempStore(t)
	a := todoapp.NewApp(s)
	a.Dashboard = false
	a.ShowSidebar = false
	out := render(a, 110, 28)
	if strings.Contains(out, "FİLTRE") {
		t.Fatal("gizli panelde FİLTRE başlığı çizilmemeliydi")
	}
	lines := simulateScreen(out, 110, 28)
	if joined := strings.Join(lines, "\n"); !strings.Contains(joined, "bir") {
		t.Fatal("gizli panelde görevler yine görünmeliydi")
	}
}

func TestToastExpires(t *testing.T) {
	s := tempStore(t)
	a := todoapp.NewApp(s)
	a.Dashboard = false
	a.Say("geçicimesajxyz")
	if out := render(a, 110, 28); !strings.Contains(out, "geçicimesajxyz") {
		t.Fatal("taze mesaj toast'ta görünmeliydi")
	}
	a.MessageUntil = time.Now().Add(-time.Second)
	if out := render(a, 110, 28); strings.Contains(out, "geçicimesajxyz") {
		t.Fatal("süresi dolan mesaj toast'ta/cmdline'da görünmemeliydi")
	}
}

func TestShouldRedrawOnTick(t *testing.T) {
	s := tempStore(t)
	a := todoapp.NewApp(s)
	base := time.Now()
	if base.Second() > 50 {
		t.Skip("dakika sınırı yakın, test atlandı")
	}
	a.Say("x")
	a.MessageUntil = base.Add(2 * time.Second)

	redraw, active, _ := shouldRedrawOnTick(base.Add(1*time.Second), a, true, base.Minute())
	if redraw || !active {
		t.Fatalf("süre dolmadan redraw olmamalıydı: redraw=%v active=%v", redraw, active)
	}
	redraw, active, _ = shouldRedrawOnTick(base.Add(5*time.Second), a, true, base.Minute())
	if !redraw || active {
		t.Fatalf("süre dolunca redraw olmalıydı: redraw=%v active=%v", redraw, active)
	}
	redraw, _, _ = shouldRedrawOnTick(base.Add(time.Minute), a, false, base.Minute())
	if !redraw {
		t.Fatal("dakika değişince saat tazelenmeliydi")
	}
}

func TestTroubleFloatShowsGroups(t *testing.T) {
	s := tempStore(t)
	s.Tasks = append(s.Tasks, store.Task{Text: "gecikmiş xyz", Due: time.Now().AddDate(0, 0, -1).Format("2006-01-02")})
	s.Save()
	a := todoapp.NewApp(s)
	a.Dashboard = false
	a.OpenTrouble()
	out := render(a, 110, 28)
	if !strings.Contains(out, i18n.S.TroubleTitle) {
		t.Fatal("trouble başlığı görünmeliydi")
	}
	if !strings.Contains(out, "gecikmiş xyz") {
		t.Fatal("gecikmiş görev trouble listesinde olmalıydı")
	}
}

func TestPalettePreviewShowsTaskDetails(t *testing.T) {
	s := tempStore(t)
	todayStr := time.Now().Format("2006-01-02")
	s.Tasks = append(s.Tasks, store.Task{Text: "önizleme görevi xyz", Due: todayStr, Priority: 3})
	s.Save()
	a := todoapp.NewApp(s)
	a.Dashboard = false
	a.OpenPalette()
	for _, r := range "önizleme" {
		a.HandleKey(todoapp.Key{Type: todoapp.KeyRune, Rune: r})
	}
	// Görev öğesini seç
	for i, it := range a.PaletteItems() {
		if it.Kind == "task" {
			a.PaletteIndex = i
		}
	}
	out := render(a, 110, 28)
	if !strings.Contains(out, i18n.S.DueLabel) {
		t.Fatal("önizlemede son tarih satırı olmalıydı")
	}
	if !strings.Contains(out, todayStr) {
		t.Fatal("önizlemede due tarihi olmalıydı")
	}
}

func TestVisualRangeHighlight(t *testing.T) {
	if theme.TH.SelBg == "" {
		t.Skip("NO_COLOR ortamında arka plan yok")
	}
	s := tempStore(t)
	a := todoapp.NewApp(s)
	a.Dashboard = false
	a.Visual = true
	a.VisualAnchor = 0
	a.Cursor = 1
	out := render(a, 110, 28)
	// sekme + sidebar + seçili satır + aralık satırı = en az 4 SelBg kullanımı
	if n := strings.Count(out, theme.TH.SelBg); n < 4 {
		t.Fatalf("aralık satırı SelBg ile vurgulanmalıydı (sayı=%d)", n)
	}
}

func TestCalendarRenderViews(t *testing.T) {
	s := tempStore(t)
	a := todoapp.NewApp(s)
	monthName := i18n.S.Months[int(time.Now().Month())-1]
	// Dashboard'da takvim widget'ı YOK (takvim sekmede)
	out := render(a, 110, 28)
	if strings.Contains(out, monthName) {
		t.Fatal("dashboard'da ay takvimi widget'ı olmamalıydı")
	}
	// Takvim sekmesi (editör)
	a.Dashboard = false
	a.FilterMode = 7
	a.CalDate = time.Now()
	out = render(a, 110, 28)
	if !strings.Contains(out, monthName) {
		t.Fatal("takvim sekmesinde ay adı olmalıydı")
	}
	if !strings.Contains(out, i18n.S.Weekdays[0]) {
		t.Fatal("takvim sekmesinde hafta başlıkları olmalıydı")
	}
	// Klasik küçük görünümde tam ekran takvim başlığı
	out = render(a, 50, 14)
	if !strings.Contains(out, i18n.S.CalendarTitle) {
		t.Fatal("küçük terminalde tam ekran takvim başlığı olmalıydı")
	}
}

func TestDashboardMenuYMatchesDrawnMenu(t *testing.T) {
	s := tempStore(t)
	a := todoapp.NewApp(s) // dashboard
	_, _, _, menuY := dashboardLayout(28)
	lines := simulateScreen(render(a, 110, 28), 110, 28)
	if menuY < 0 || menuY >= len(lines) {
		t.Fatalf("menuY aralık dışı: %d", menuY)
	}
	if !strings.Contains(lines[menuY], "Görevleri aç") {
		t.Fatalf("menuY=%d satırı ilk menü öğesini (Görevleri aç) içermeliydi, satır=%q", menuY, lines[menuY])
	}
}

func TestDashboardCountdown(t *testing.T) {
	mk := func(tasks []store.Task) *todoapp.App {
		s := tempStore(t)
		s.Tasks = tasks
		s.Save()
		return todoapp.NewApp(s)
	}
	yesterday := time.Now().AddDate(0, 0, -2).Format("2006-01-02")
	a := mk([]store.Task{{Text: "gecikmiş iş", Due: yesterday}})
	out := render(a, 110, 28)
	if !strings.Contains(out, "gecikmiş iş") || !strings.Contains(out, "2 gün gecikti") {
		t.Fatalf("gecikme sayacı görünmeliydi:\n%s", out)
	}
	in3 := time.Now().AddDate(0, 0, 3).Format("2006-01-02")
	a = mk([]store.Task{{Text: "gelecek iş", Due: in3}})
	out = render(a, 110, 28)
	if !strings.Contains(out, "3 gün kaldı") {
		t.Fatalf("kalan gün sayacı görünmeliydi:\n%s", out)
	}
	a = mk([]store.Task{{Text: "tarihsiz iş"}})
	out = render(a, 110, 28)
	if strings.Contains(out, "En yakın son tarih") {
		t.Fatal("tarihli görev yokken sayaç satırı olmamalıydı")
	}
}

func TestCalendarZeroDateRendersToday(t *testing.T) {
	s := tempStore(t)
	a := todoapp.NewApp(s)
	a.Dashboard = false
	a.FilterMode = 7 // CalDate hiç başlatılmadı (sıfır değer)
	out := render(a, 110, 28)
	if strings.Contains(out, "0001") {
		t.Fatalf("yıl 0001 görünmemeliydi:\n%s", out)
	}
	monthName := i18n.S.Months[int(time.Now().Month())-1]
	if !strings.Contains(out, monthName) {
		t.Fatalf("geçerli ay adı (%s) görünmeliydi", monthName)
	}
	out = render(a, 50, 14)
	if strings.Contains(out, "0001") || !strings.Contains(out, i18n.S.CalendarTitle) {
		t.Fatal("klasik görünümde de geçerli tarih + başlık olmalıydı")
	}
}

package app

import (
	"github.com/akamusti/todo/internal/config"
	"github.com/akamusti/todo/internal/i18n"
	"github.com/akamusti/todo/internal/store"
	"github.com/akamusti/todo/internal/theme"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func tempStore(t *testing.T) *store.Store {
	t.Helper()
	s := store.NewStore(filepath.Join(t.TempDir(), "t.json"))
	s.Tasks = []store.Task{{Text: "bir"}, {Text: "iki"}, {Text: "üç"}}
	s.Save()
	return s
}

func keyR(r rune) Key { return Key{Type: KeyRune, Rune: r} }

func keyEnter(k Key) Key { return Key{Type: KeyEnter} }

func typeText(a *App, s string) {
	for _, r := range s {
		a.HandleKey(keyR(r))
	}
}

func TestAppKeys(t *testing.T) {
	s := tempStore(t)
	a := NewApp(s)
	a.Dashboard = false // testler editörde başlasın

	a.HandleKey(keyR('j'))
	if a.Cursor != 1 {
		t.Fatalf("j: %d", a.Cursor)
	}
	a.HandleKey(keyR('k'))
	a.HandleKey(keyR('2'))
	a.HandleKey(keyR('j'))
	if a.Cursor != 2 {
		t.Fatalf("2j: %d", a.Cursor)
	}
	a.HandleKey(keyR('G'))
	if a.Cursor != 2 {
		t.Fatalf("G: %d", a.Cursor)
	}
	a.HandleKey(keyR('g'))
	a.HandleKey(keyR('g'))
	if a.Cursor != 0 {
		t.Fatalf("gg: %d", a.Cursor)
	}
	a.HandleKey(keyR(' '))
	if !s.Tasks[0].Done {
		t.Fatal("space toggle")
	}
	a.HandleKey(keyR('x'))
	if s.Tasks[0].Done {
		t.Fatal("x toggle")
	}
	// dd → onay popup'ı → y ile sil → u ile geri al
	a.HandleKey(keyR('d'))
	a.HandleKey(keyR('d'))
	if !a.ConfirmDelete || len(s.Tasks) != 3 {
		t.Fatal("dd onay popup'ı açılmalı, hemen silinmemeli")
	}
	a.HandleKey(keyR('n')) // vazgeç
	if a.ConfirmDelete || len(s.Tasks) != 3 {
		t.Fatal("n ile iptal")
	}
	a.HandleKey(keyR('d'))
	a.HandleKey(keyR('d'))
	a.HandleKey(keyR('y'))
	if len(s.Tasks) != 2 {
		t.Fatal("dd + y sil")
	}
	a.HandleKey(keyR('u'))
	if len(s.Tasks) != 3 {
		t.Fatal("undo")
	}
	// o ile altına ekle
	a.HandleKey(keyR('o'))
	typeText(a, "yeni")
	a.HandleKey(keyEnter(Key{}))
	want := []string{"bir", "yeni", "iki", "üç"}
	for i, w := range want {
		if s.Tasks[i].Text != w {
			t.Fatalf("add below %d: %q != %q", i, s.Tasks[i].Text, w)
		}
	}
	// öncelik döngüsü (imleç "yeni"de)
	a.HandleKey(keyR('p'))
	if s.Tasks[1].Priority != 1 {
		t.Fatal("priority")
	}
	// K ile yukarı taşı
	a.HandleKey(keyR('j')) // iki'ye in
	a.HandleKey(keyR('K'))
	if s.Tasks[1].Text != "iki" {
		t.Fatalf("K move: %+v", s.Tasks)
	}
	// Esc eklemeyi iptal eder
	a.HandleKey(keyR('i'))
	typeText(a, "iptal")
	a.HandleKey(Key{Type: KeyEsc})
	if len(s.Tasks) != 4 {
		t.Fatal("esc cancel")
	}
}

func TestCtrlCInInputCancels(t *testing.T) {
	s := tempStore(t)
	a := NewApp(s)
	a.Dashboard = false
	a.HandleKey(keyR('i'))
	typeText(a, "yarım")
	a.HandleKey(Key{Type: KeyCtrlC})
	if a.InputMode != "" {
		t.Fatal("Ctrl-C input modundan çıkarmalı")
	}
	if len(s.Tasks) != 3 {
		t.Fatalf("Ctrl-C ile ekleme yapılmamalı: %+v", s.Tasks)
	}
}

func TestEscCancelsPendingOnly(t *testing.T) {
	s := tempStore(t)
	a := NewApp(s)
	a.Dashboard = false
	a.Query = "i" // bir, iki görünür
	a.HandleKey(keyR('j'))
	if a.Cursor != 1 {
		t.Fatalf("setup cursor %d", a.Cursor)
	}
	a.HandleKey(keyR('g')) // pending
	a.HandleKey(Key{Type: KeyEsc})
	if a.Cursor != 1 || a.Query != "i" {
		t.Fatalf("Esc sadece pending'i iptal etmeliydi: cursor=%d query=%q", a.Cursor, a.Query)
	}
}

func TestGGRespectsCount(t *testing.T) {
	s := tempStore(t)
	a := NewApp(s)
	a.Dashboard = false
	a.HandleKey(keyR('2'))
	a.HandleKey(keyR('g'))
	a.HandleKey(keyR('g'))
	if a.Cursor != 1 {
		t.Fatalf("2gg 2. göreve gitmeliydi, cursor=%d", a.Cursor)
	}
	a.HandleKey(keyR('9'))
	a.HandleKey(keyR('9'))
	a.HandleKey(keyR('g'))
	a.HandleKey(keyR('g'))
	if a.Cursor != 2 {
		t.Fatalf("99gg sonda durmalıydı (clamp), cursor=%d", a.Cursor)
	}
}

func TestDashboard(t *testing.T) {
	s := tempStore(t)
	a := NewApp(s)
	if !a.Dashboard {
		t.Fatal("yeni uygulama dashboard ile başlamalı (nvim açılışı gibi)")
	}
	a.HandleKey(keyR('j'))
	if a.DashIndex != 1 {
		t.Fatalf("dashboard j: %d", a.DashIndex)
	}
	a.HandleKey(Key{Type: KeyEnter}) // "Yeni görev ekle" seçili
	if a.Dashboard || a.InputMode != "add" {
		t.Fatalf("dashboard enter: dashboard=%v input=%q", a.Dashboard, a.InputMode)
	}
	a.HandleKey(Key{Type: KeyEsc}) // iptal, editöre dön
	a.HandleKey(keyR(':'))         // komut paleti
	if !a.PaletteOpen {
		t.Fatal("palet açılmalı")
	}
	typeText(a, "tamam")
	acts := a.PaletteActions()
	if len(acts) == 0 || !strings.Contains(acts[0].Title, "Tamamla") {
		t.Fatalf("palet filtre: %+v", acts)
	}
	a.HandleKey(Key{Type: KeyEnter})
	if !s.Tasks[a.Cursor].Done {
		t.Fatal("paletten tamamla çalışmalı")
	}
	if a.PaletteOpen {
		t.Fatal("palet enter sonrası kapanmalı")
	}
	// which-key
	a.HandleKey(keyR('w'))
	if !a.ShowWhichKey {
		t.Fatal("which-key açılmalı")
	}
	a.HandleKey(keyR('x'))
	if a.ShowWhichKey {
		t.Fatal("which-key herhangi tuşla kapanmalı")
	}
}

func TestSearchNavWrapsAround(t *testing.T) {
	s := tempStore(t)
	a := NewApp(s)
	a.Dashboard = false
	a.HandleKey(keyR('G'))
	if a.Cursor != 2 {
		t.Fatalf("setup %d", a.Cursor)
	}
	a.HandleKey(keyR('n'))
	if a.Cursor != 0 {
		t.Fatalf("n sonda başa sarmalıydı, cursor=%d", a.Cursor)
	}
	a.HandleKey(keyR('N'))
	if a.Cursor != 2 {
		t.Fatalf("N başta sona sarmalıydı, cursor=%d", a.Cursor)
	}
}

func TestSearchCancelRestoresQuery(t *testing.T) {
	s := tempStore(t)
	a := NewApp(s)
	a.Dashboard = false
	a.Query = "bir"
	a.HandleKey(keyR('/'))
	a.HandleKey(Key{Type: KeyCtrlU})
	typeText(a, "iki")
	if a.Query != "iki" {
		t.Fatalf("canlı arama query=%q", a.Query)
	}
	a.HandleKey(Key{Type: KeyEsc})
	if a.Query != "bir" {
		t.Fatalf("Esc eski aramayı geri getirmeliydi, query=%q", a.Query)
	}
	if a.InputMode != "" {
		t.Fatal("input kapanmalıydı")
	}
}

func TestMultiDeleteSingleUndo(t *testing.T) {
	s := tempStore(t)
	a := NewApp(s)
	a.Dashboard = false
	a.HandleKey(keyR('2'))
	a.HandleKey(keyR('d'))
	a.HandleKey(keyR('d'))
	a.HandleKey(keyR('y'))
	if len(s.Tasks) != 1 || s.Tasks[0].Text != "üç" {
		t.Fatalf("2dd sonrası: %+v", s.Tasks)
	}
	a.HandleKey(keyR('u'))
	if len(s.Tasks) != 3 || s.Tasks[0].Text != "bir" || s.Tasks[1].Text != "iki" {
		t.Fatalf("tek u ikisini de geri getirmeliydi: %+v", s.Tasks)
	}
}

func TestMoveTaskClamps(t *testing.T) {
	s := tempStore(t)
	a := NewApp(s)
	a.Dashboard = false
	a.HandleKey(keyR('j')) // iki
	a.HandleKey(keyR('5'))
	a.HandleKey(keyR('K'))
	if s.Tasks[0].Text != "iki" {
		t.Fatalf("5K en üste taşımalıydı: %+v", s.Tasks)
	}
}

func TestAddUnderSearchClearsQuery(t *testing.T) {
	s := tempStore(t)
	a := NewApp(s)
	a.Dashboard = false
	a.Query = "bir"
	a.HandleKey(keyR('i'))
	typeText(a, "xyz")
	a.HandleKey(Key{Type: KeyEnter})
	if a.Query != "" {
		t.Fatalf("eşleşmeyen görevde query temizlenmeliydi, query=%q", a.Query)
	}
	if cur, ok := a.Current(); !ok || cur.Task.Text != "xyz" {
		t.Fatalf("imleç yeni görevde olmalıydı: %+v", cur)
	}
}

func TestDashboardEOpensEditor(t *testing.T) {
	s := tempStore(t)
	a := NewApp(s)
	a.HandleKey(keyR('e'))
	if a.Dashboard {
		t.Fatal("e dashboard'dan editöre geçmeliydi")
	}
}

func TestSaveErrorSurfacedInTUI(t *testing.T) {
	dir := t.TempDir()
	ro := filepath.Join(dir, "ro")
	if err := os.Mkdir(ro, 0o755); err != nil {
		t.Fatal(err)
	}
	store := store.NewStore(filepath.Join(ro, "t.json")) // seed kayıt da başarısız olabilir
	if err := os.Chmod(ro, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(ro, 0o755) })
	a := NewApp(store)
	a.Dashboard = false
	a.HandleKey(keyR(' '))
	if !strings.Contains(a.Message, "Kaydedilemedi") {
		t.Fatalf("kayıt hatası kullanıcıya gösterilmeliydi, mesaj=%q", a.Message)
	}
}

func TestLanguageSwitch(t *testing.T) {
	defer func() {
		i18n.SetLang("tr")
		theme.SetTheme("night")
		config.Current = config.Config{Lang: "tr", Theme: "night"}
	}()
	i18n.SetLang("en")
	if i18n.S.Modes[0] != "All" || i18n.S.SectionFilter != "FILTER" {
		t.Fatalf("EN tablosu gelmedi: %+v", i18n.S.Modes)
	}
	found := false
	for _, it := range DashboardItems() {
		if it.Label == "Settings" {
			found = true
		}
	}
	if !found {
		t.Fatal("dashboard'da Settings öğesi olmalı")
	}
	foundEn := false
	for _, act := range allPaletteActions() {
		if act.Title == "Add new task" {
			foundEn = true
		}
	}
	if !foundEn {
		t.Fatal("EN palet başlıkları gelmeliydi")
	}
}

func TestSettingsTogglePersists(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	t.Setenv("TODO_CONFIG_FILE", cfgPath)
	defer func() {
		i18n.SetLang("tr")
		theme.SetTheme("night")
		config.Current = config.Config{Lang: "tr", Theme: "night"}
	}()
	config.Current = config.Load()
	i18n.SetLang(config.Current.Lang)
	theme.SetTheme(config.Current.Theme)
	nightBg := theme.TH.BgDarkBg

	s := tempStore(t)
	a := NewApp(s)
	a.Dashboard = false
	a.HandleKey(keyR(',')) // ayarlar menüsü
	if !a.ShowSettings {
		t.Fatal("',' ayarları açmalı")
	}
	a.HandleKey(Key{Type: KeyEnter}) // dili EN yap
	if i18n.LangCode() != "en" {
		t.Fatalf("dil EN olmalıydı, %s", i18n.LangCode())
	}
	data, err := os.ReadFile(cfgPath)
	if err != nil || !strings.Contains(string(data), `"lang": "en"`) {
		t.Fatalf("config yazılmalıydı: %q err=%v", data, err)
	}
	a.HandleKey(keyR('j'))           // tema satırına in
	a.HandleKey(Key{Type: KeyEnter}) // Day teması
	if config.Current.Theme != "day" || theme.TH.BgDarkBg == nightBg {
		t.Fatalf("tema Day olmalıydı: %s", config.Current.Theme)
	}
	// Yeniden yükleme aynı değerleri vermeli
	c2 := config.Load()
	if c2.Lang != "en" || c2.Theme != "day" {
		t.Fatalf("config reload: %+v", c2)
	}
	a.HandleKey(Key{Type: KeyEsc})
	if a.ShowSettings {
		t.Fatal("Esc ayarları kapatmalı")
	}
}

func TestDeleteWithStaleCursorDoesNotPanic(t *testing.T) {
	s := tempStore(t)
	a := NewApp(s)
	a.Dashboard = false
	a.Cursor = 99 // bayat/bozuk imleç durumu
	a.DeleteCurrent()
	if len(s.Tasks) != 2 {
		t.Fatalf("clamp sonrası son görev silinmeliydi: %+v", s.Tasks)
	}
}

func TestSearchArrowsNavigate(t *testing.T) {
	s := tempStore(t)
	a := NewApp(s)
	a.Dashboard = false
	a.HandleKey(keyR('/'))
	// canlı sorgu "bir" ile başlar (önceki query boş; ilk harf birleşir diye Ctrl-U)
	a.HandleKey(Key{Type: KeyCtrlU})
	typeText(a, "i") // bir, iki eşleşir
	if a.Cursor != 0 {
		t.Fatalf("setup cursor %d", a.Cursor)
	}
	a.HandleKey(Key{Type: KeyDown})
	if a.Cursor != 1 {
		t.Fatalf("aşağı ok sonraki sonuca gitmeliydi, cursor=%d", a.Cursor)
	}
	a.HandleKey(Key{Type: KeyUp})
	if a.Cursor != 0 {
		t.Fatalf("yukarı ok geri dönmeliydi, cursor=%d", a.Cursor)
	}
}

func TestSettingsReopenResetsIndex(t *testing.T) {
	s := tempStore(t)
	a := NewApp(s)
	a.SettingsIndex = 2
	a.HandleKey(keyR(','))
	if !a.ShowSettings || a.SettingsIndex != 0 {
		t.Fatalf("ayarlar başa dönmeliydi: show=%v idx=%d", a.ShowSettings, a.SettingsIndex)
	}
}

func TestStaleIndicesClamped(t *testing.T) {
	s := tempStore(t)
	a := NewApp(s)
	a.DashIndex = 99
	a.HandleKey(Key{Type: KeyEnter}) // panic olmamalı, ilk öğeyi açmalı
	if a.Dashboard {
		t.Fatal("DashIndex=99 iken Enter ilk öğeyi (Görevleri aç) seçmeliydi")
	}
	a.Offset = -5
	a.ClampCursor()
	if a.Offset < 0 {
		t.Fatalf("negatif Offset clamp'lenmeliydi: %d", a.Offset)
	}
}

func TestMoveTaskInFilteredView(t *testing.T) {
	s := tempStore(t)
	s.Tasks = []store.Task{{Text: "A"}, {Text: "B", Done: true}, {Text: "C"}}
	s.Save()
	a := NewApp(s)
	a.Dashboard = false
	a.FilterMode = 1       // sadece aktif: A, C görünür
	a.HandleKey(keyR('j')) // C'ye in
	if cur, _ := a.Current(); cur.Task.Text != "C" {
		t.Fatalf("setup: %q", cur.Task.Text)
	}
	a.HandleKey(keyR('K')) // görünürde üste taşı
	vis := a.Visible()
	if len(vis) != 2 || vis[0].Task.Text != "C" || vis[1].Task.Text != "A" {
		t.Fatalf("görünür sıra C,A olmalıydı, ham liste: %+v", s.Tasks)
	}
}

func TestSearchPageKeysNavigate(t *testing.T) {
	s := tempStore(t)
	a := NewApp(s)
	a.Dashboard = false
	a.HandleKey(keyR('/'))
	a.HandleKey(Key{Type: KeyPgDn})
	if a.Cursor != 2 {
		t.Fatalf("PgDn sonuca taşımalıydı, cursor=%d", a.Cursor)
	}
	a.HandleKey(Key{Type: KeyPgUp})
	if a.Cursor != 0 {
		t.Fatalf("PgUp başa taşımalıydı, cursor=%d", a.Cursor)
	}
}

func TestPaletteNavigationWraps(t *testing.T) {
	s := tempStore(t)
	a := NewApp(s)
	a.Dashboard = false
	a.OpenPalette()
	n := len(a.PaletteActions())
	a.HandleKey(Key{Type: KeyUp})
	if a.PaletteIndex != n-1 {
		t.Fatalf("başta yukarı son öğeye sarmalıydı, idx=%d (n=%d)", a.PaletteIndex, n)
	}
	a.HandleKey(Key{Type: KeyDown})
	if a.PaletteIndex != 0 {
		t.Fatalf("sonda aşağı başa sarmalıydı, idx=%d", a.PaletteIndex)
	}
	a.HandleKey(Key{Type: KeyCtrlP})
	if a.PaletteIndex != n-1 {
		t.Fatalf("Ctrl-P de sarmalıydı, idx=%d", a.PaletteIndex)
	}
}

func TestPaletteRanksSubstringMatchesFirst(t *testing.T) {
	defer i18n.SetLang("tr")
	i18n.SetLang("tr")
	s := tempStore(t)
	a := NewApp(s)
	a.Dashboard = false
	a.OpenPalette()
	for _, r := range "ara" {
		a.HandleKey(Key{Type: KeyRune, Rune: r})
	}
	acts := a.PaletteActions()
	if len(acts) == 0 || acts[0].ID != "search" {
		t.Fatalf("'ara' için ilk sonuç Ara (substring) olmalıydı: %+v", acts)
	}
}

func TestInputDueTag(t *testing.T) {
	s := tempStore(t)
	a := NewApp(s)
	a.Dashboard = false
	todayStr := time.Now().Format("2006-01-02")
	tomorrowStr := time.Now().AddDate(0, 0, 1).Format("2006-01-02")

	a.HandleKey(keyR('i'))
	typeText(a, "raporu bitir @bugün")
	a.HandleKey(Key{Type: KeyEnter})
	find := func(prefix string) store.Task {
		for _, t := range s.Tasks {
			if strings.HasPrefix(t.Text, prefix) {
				return t
			}
		}
		return store.Task{}
	}
	last := find("raporu bitir")
	if last.Text != "raporu bitir" || last.Due != todayStr {
		t.Fatalf("@bugün etiketi: %+v (tüm liste: %+v)", last, s.Tasks)
	}
	// Düzenlemede etiket tarihi değiştirir
	a.HandleKey(keyR('e'))
	a.HandleKey(Key{Type: KeyCtrlU})
	typeText(a, "raporu bitir @yarın")
	a.HandleKey(Key{Type: KeyEnter})
	if got := find("raporu bitir"); got.Due != tomorrowStr {
		t.Fatalf("edit @yarın: %+v", got)
	}
	// Geçersiz etiket düz metin kalır
	a.HandleKey(keyR('i'))
	typeText(a, "toplantı @pazartesi")
	a.HandleKey(Key{Type: KeyEnter})
	last = find("toplantı")
	if last.Text != "toplantı @pazartesi" || last.Due != "" {
		t.Fatalf("geçersiz etiket literal kalmalıydı: %+v", last)
	}
}

func TestDueTagCanClearDate(t *testing.T) {
	s := tempStore(t)
	s.Tasks[0].Due = time.Now().Format("2006-01-02")
	s.Save()
	a := NewApp(s)
	a.Dashboard = false
	a.HandleKey(keyR('e'))
	a.HandleKey(Key{Type: KeyCtrlU})
	typeText(a, "bir @yok")
	a.HandleKey(Key{Type: KeyEnter})
	if s.Tasks[0].Text != "bir" || s.Tasks[0].Due != "" {
		t.Fatalf("@yok tarihi temizlemeliydi: %+v", s.Tasks[0])
	}
	a.HandleKey(keyR('i'))
	typeText(a, "temiz @none")
	a.HandleKey(Key{Type: KeyEnter})
	found := false
	for _, task := range s.Tasks {
		if task.Text == "temiz" && task.Due == "" {
			found = true
		}
	}
	if !found {
		t.Fatalf("@none ile eklenen görev tarihsiz olmalıydı: %+v", s.Tasks)
	}
}

func TestInputDuePicker(t *testing.T) {
	s := tempStore(t)
	a := NewApp(s)
	a.Dashboard = false
	todayStr := time.Now().Format("2006-01-02")
	tomorrowStr := time.Now().AddDate(0, 0, 1).Format("2006-01-02")

	// Eklerken Tab ile Bugün seç
	a.HandleKey(keyR('i'))
	typeText(a, "rapor")
	a.HandleKey(Key{Type: KeyTab}) // Yok -> Bugün
	typeText(a, " bitir")
	a.HandleKey(Key{Type: KeyEnter})
	found := false
	for _, task := range s.Tasks {
		if task.Text == "rapor bitir" && task.Due == todayStr {
			found = true
		}
	}
	if !found {
		t.Fatalf("Tab ile Bugün seçilmeliydi: %+v", s.Tasks)
	}

	// Düzenlemede mevcut tarih önden seçili gelir; dokunmadan Enter mevcut tarihi korur
	s.Tasks[1].Due = "2027-01-05"
	s.Save()
	a.Cursor = 1
	a.HandleKey(keyR('e'))
	a.HandleKey(Key{Type: KeyEnter})
	if s.Tasks[1].Due != "2027-01-05" {
		t.Fatalf("dokunulmayan düzenleme tarihi korumalıydı: %+v", s.Tasks[1])
	}

	// Editörde Tab ile Yarın'a geçip kaydetme
	a.HandleKey(keyR('e'))         // idx: özel tarih (2027-01-05) olmalı
	a.HandleKey(Key{Type: KeyTab}) // özel -> Yok
	a.HandleKey(Key{Type: KeyTab}) // Yok -> Bugün
	a.HandleKey(Key{Type: KeyTab}) // Bugün -> Yarın
	a.HandleKey(Key{Type: KeyEnter})
	if s.Tasks[1].Due != tomorrowStr {
		t.Fatalf("Tab ile Yarın seçilmeliydi: %+v", s.Tasks[1])
	}
}

func TestInputCustomDateFlow(t *testing.T) {
	defer i18n.SetLang("tr")
	i18n.SetLang("tr")
	s := tempStore(t)
	a := NewApp(s)
	a.Dashboard = false

	a.HandleKey(keyR('i'))
	typeText(a, "is")
	// Yok -> Bugün -> Yarın -> Haftaya -> Tarih yaz…
	for i := 0; i < 4; i++ {
		a.HandleKey(Key{Type: KeyTab})
	}
	a.HandleKey(Key{Type: KeyEnter}) // tarih girişine geç
	if !a.InputDueCustom {
		t.Fatal("özel tarih giriş modu açılmalıydı")
	}
	typeText(a, "pazartesi")
	a.HandleKey(Key{Type: KeyEnter}) // geçersiz: kalmalı
	if !a.InputDueCustom || a.InputDueError == "" {
		t.Fatalf("geçersiz tarih reddedilmeliydi: custom=%v err=%q", a.InputDueCustom, a.InputDueError)
	}
	a.HandleKey(Key{Type: KeyCtrlU})
	typeText(a, "2027-1-5")
	a.HandleKey(Key{Type: KeyEnter}) // onayla, görev metnine dön
	if a.InputDueCustom {
		t.Fatal("onay sonrası görev girişine dönülmeliydi")
	}
	typeText(a, " bitir")
	a.HandleKey(Key{Type: KeyEnter})
	found := false
	for _, task := range s.Tasks {
		if task.Text == "is bitir" && task.Due == "2027-01-05" {
			found = true
		}
	}
	if !found {
		t.Fatalf("özel tarih kaydedilmeliydi: %+v", s.Tasks)
	}

	// Esc ile tarih girişinden vazgeçince seçim Yok'a döner, görev tarihsiz eklenir
	a.HandleKey(keyR('i'))
	for i := 0; i < 4; i++ {
		a.HandleKey(Key{Type: KeyTab})
	}
	a.HandleKey(Key{Type: KeyEnter})
	typeText(a, "2027-01-01")
	a.HandleKey(Key{Type: KeyEsc})
	if a.InputDueCustom {
		t.Fatal("Esc tarih girişini iptal etmeliydi")
	}
	typeText(a, "vazgeçilen")
	a.HandleKey(Key{Type: KeyEnter})
	// İptal, seçiciyi özel tarihten bir önceki seçeneğe (Haftaya) geri alır.
	weekStr := time.Now().AddDate(0, 0, 7).Format("2006-01-02")
	found = false
	for _, task := range s.Tasks {
		if task.Text == "vazgeçilen" && task.Due == weekStr {
			found = true
		}
	}
	if !found {
		t.Fatalf("iptal sonrası önceki seçim (Haftaya) uygulanmalıydı: %+v", s.Tasks)
	}
}

func TestCustomDateEnterViaRune(t *testing.T) {
	s := tempStore(t)
	a := NewApp(s)
	a.Dashboard = false
	a.HandleKey(keyR('i'))
	typeText(a, "plan")
	for i := 0; i < 4; i++ {
		a.HandleKey(Key{Type: KeyTab})
	}
	a.HandleKey(Key{Type: KeyEnter}) // tarih girişine geç
	typeText(a, "2027-01-05")
	a.HandleKey(Key{Type: KeyRune, Rune: '\r'}) // rune yolu da onaylamalı
	if a.InputDueCustom {
		t.Fatal("KeyRune '\\r' özel tarihi onaylamalıydı")
	}
	if a.InputDueValue != "2027-01-05" {
		t.Fatalf("değer kaydedilmeliydi: %q", a.InputDueValue)
	}
	if string(a.InputText) != "plan" {
		t.Fatalf("görev metnine dönülmeliydi: %q", a.InputText)
	}
}

func TestCustomDateCancelRestoresPicker(t *testing.T) {
	s := tempStore(t)
	weekStr := time.Now().AddDate(0, 0, 7).Format("2006-01-02")
	s.Tasks[0].Due = weekStr // Haftaya seçili başlar, dokunulmamış
	s.Save()
	a := NewApp(s)
	a.Dashboard = false
	a.HandleKey(keyR('e'))
	a.HandleKey(Key{Type: KeyTab}) // Haftaya -> Tarih yaz…
	a.HandleKey(Key{Type: KeyEnter})
	if !a.InputDueCustom {
		t.Fatal("tarih girişinde olmalıydı")
	}
	typeText(a, "2027-01-01")
	a.HandleKey(Key{Type: KeyEsc})
	if a.InputDueCustom {
		t.Fatal("Esc tarih girişinden çıkmalıydı")
	}
	if a.InputDueIdx != 3 {
		t.Fatalf("iptal Haftaya seçimine dönmeliydi, idx=%d", a.InputDueIdx)
	}
	a.HandleKey(Key{Type: KeyEnter})
	if s.Tasks[0].Due != weekStr {
		t.Fatalf("vazgeçilen tarih mevcut tarihi korumalıydı: %+v", s.Tasks[0])
	}
}

func TestCustomDateTabAwayOverridesStoredValue(t *testing.T) {
	s := tempStore(t)
	a := NewApp(s)
	a.Dashboard = false
	a.HandleKey(keyR('i'))
	typeText(a, "plan")
	for i := 0; i < 4; i++ {
		a.HandleKey(Key{Type: KeyTab})
	}
	a.HandleKey(Key{Type: KeyEnter})
	typeText(a, "2027-01-05")
	a.HandleKey(Key{Type: KeyEnter}) // özel tarih onayla
	a.HandleKey(Key{Type: KeyTab})   // seçiciyi Yok'a sar
	typeText(a, " bitir")
	a.HandleKey(Key{Type: KeyEnter})
	for _, task := range s.Tasks {
		if task.Text == "plan bitir" && task.Due != "" {
			t.Fatalf("Yok seçiliyken eski özel tarih uygulanmamalıydı: %+v", task)
		}
	}
}

func TestSidebarToggleKeyAndPalette(t *testing.T) {
	s := tempStore(t)
	a := NewApp(s)
	a.Dashboard = false
	if !a.ShowSidebar {
		t.Fatal("panel varsayılan açık olmalıydı")
	}
	a.HandleKey(Key{Type: KeyRune, Rune: '\\'})
	if a.ShowSidebar {
		t.Fatal("\\ paneli gizlemeliydi")
	}
	a.HandleKey(Key{Type: KeyRune, Rune: '\\'})
	if !a.ShowSidebar {
		t.Fatal("\\ paneli geri açmalıydı")
	}
	a.ExecutePalette("sidebar")
	if a.ShowSidebar {
		t.Fatal("palet eylemi paneli gizlemeliydi")
	}
}

func TestMessageExpires(t *testing.T) {
	s := tempStore(t)
	a := NewApp(s)
	a.Say("aktif görevler")
	if !a.MessageActive() {
		t.Fatal("yeni mesaj aktif olmalıydı")
	}
	a.MessageUntil = time.Now().Add(-time.Second)
	if a.MessageActive() {
		t.Fatal("süresi dolan mesaj pasif olmalıydı")
	}
	a.Say("yeni mesaj")
	if !a.MessageActive() {
		t.Fatal("Say() süreyi tazelemeliydi")
	}
	a.Say("")
	if a.MessageActive() {
		t.Fatal("boş mesaj pasif olmalıydı")
	}
}

func TestMessageActiveAt(t *testing.T) {
	s := tempStore(t)
	a := NewApp(s)
	a.Say("deneme")
	base := time.Now()
	a.MessageUntil = base.Add(2 * time.Second)
	if !a.MessageActiveAt(base) {
		t.Fatal("süre içinde aktif olmalıydı")
	}
	if a.MessageActiveAt(base.Add(3 * time.Second)) {
		t.Fatal("süre dolunca pasif olmalıydı")
	}
}

func TestSidebarTogglePersists(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	t.Setenv("TODO_CONFIG_FILE", cfgPath)
	defer func() {
		config.Current = config.Config{Lang: "tr", Theme: "night"}
		i18n.SetLang("tr")
	}()
	config.Current = config.Load()
	s := tempStore(t)
	a := NewApp(s)
	a.Dashboard = false
	a.HandleKey(Key{Type: KeyRune, Rune: '\\'})
	if a.ShowSidebar {
		t.Fatal("panel gizlenmeliydi")
	}
	data, err := os.ReadFile(cfgPath)
	if err != nil || !strings.Contains(string(data), `"sidebar": false`) {
		t.Fatalf("config'e sidebar=false yazılmalıydı: %q err=%v", data, err)
	}
	if c := config.Load(); c.Sidebar == nil || *c.Sidebar {
		t.Fatalf("reload sonrası false olmalıydı: %+v", c.Sidebar)
	}
}

func TestPasteRouting(t *testing.T) {
	s := tempStore(t)
	a := NewApp(s)
	a.Dashboard = false
	// Normal modda paste uygulama kapatmamalı
	a.HandleKey(Key{Type: KeyPaste, Text: "q"})
	if a.Quit {
		t.Fatal("normal modda paste 'q' uygulamayı kapatmamalıydı")
	}
	// Input modunda imleç konumuna eklenir
	a.HandleKey(keyR('i'))
	typeText(a, "ab")
	a.InputPos = 1
	a.HandleKey(Key{Type: KeyPaste, Text: "XY"})
	if string(a.InputText) != "aXYb" || a.InputPos != 3 {
		t.Fatalf("paste yanlış yere eklendi: %q pos=%d", a.InputText, a.InputPos)
	}
	// Satır sonları boşluğa çevrilir
	a.HandleKey(Key{Type: KeyPaste, Text: "\nZ"})
	if string(a.InputText) != "aXY Zb" {
		t.Fatalf("newline boşluk olmalıydı: %q", a.InputText)
	}
}

func TestTroubleGroupsAndJump(t *testing.T) {
	defer i18n.SetLang("tr")
	i18n.SetLang("tr")
	s := tempStore(t)
	todayStr := time.Now().Format("2006-01-02")
	yesterdayStr := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	s.Tasks = []store.Task{
		{Text: "normal"},
		{Text: "gecikmiş iş", Due: yesterdayStr},
		{Text: "acil iş", Priority: 3, Due: todayStr},
		{Text: "bitmiş gecikmiş", Done: true, Due: yesterdayStr},
		{Text: "hem gecikmiş hem acil", Priority: 3, Due: yesterdayStr},
	}
	s.Save()
	a := NewApp(s)
	a.Dashboard = false
	a.HandleKey(Key{Type: KeyRune, Rune: 'X'})
	if !a.ShowTrouble {
		t.Fatal("X trouble listesini açmalıydı")
	}
	groups := a.TroubleGroups()
	if len(groups) != 3 {
		t.Fatalf("3 grup olmalıydı (gecikmiş/yüksek/tarihsiz): %+v", groups)
	}
	// Gecikmiş grubu: gecikmiş iş + hem gecikmiş hem acil (tekrar yok)
	if len(groups[0].Items) != 2 {
		t.Fatalf("gecikmiş grubunda 2 öğe olmalıydı: %+v", groups[0].Items)
	}
	// j ile ikinci öğeye (hem gecikmiş hem acil) gel, Enter ile atla
	a.HandleKey(Key{Type: KeyRune, Rune: 'j'})
	a.HandleKey(Key{Type: KeyEnter})
	if a.ShowTrouble {
		t.Fatal("atlayınca trouble kapanmalıydı")
	}
	if cur, ok := a.Current(); !ok || cur.Task.Text != "hem gecikmiş hem acil" {
		t.Fatalf("Enter göreve atlamalıydı, current=%+v", cur)
	}
}

func TestPaletteUnifiedSearchAndJump(t *testing.T) {
	defer i18n.SetLang("tr")
	i18n.SetLang("tr")
	s := tempStore(t)
	s.Tasks = append(s.Tasks, store.Task{Text: "para işi", Due: time.Now().Format("2006-01-02")})
	s.Save()
	a := NewApp(s)
	a.Dashboard = false

	// Boş sorguda yalnızca aksiyonlar
	a.OpenPalette()
	if items := a.PaletteItems(); len(items) == 0 || items[0].Kind != "action" {
		t.Fatalf("boş sorguda aksiyonlar listelenmeliydi: %+v", items)
	}
	for _, r := range "para" {
		a.HandleKey(Key{Type: KeyRune, Rune: r})
	}
	items := a.PaletteItems()
	taskPos := -1
	for i, it := range items {
		if it.Kind == "task" {
			taskPos = i
		}
	}
	if taskPos < 0 {
		t.Fatalf("görevler palet sonuçlarına girmeliydi: %+v", items)
	}
	a.PaletteIndex = taskPos
	a.HandleKey(Key{Type: KeyEnter})
	if a.PaletteOpen {
		t.Fatal("palet kapanmalıydı")
	}
	if cur, ok := a.Current(); !ok || cur.Task.Text != "para işi" {
		t.Fatalf("Enter göreve atlamalıydı, current=%+v", cur)
	}
}

func TestVisualRangeToggleAndDelete(t *testing.T) {
	s := tempStore(t)
	a := NewApp(s)
	a.Dashboard = false

	a.HandleKey(keyR('V'))
	if !a.Visual {
		t.Fatal("V görsel modu açmalıydı")
	}
	a.HandleKey(keyR('j'))
	a.HandleKey(keyR('j'))
	a.HandleKey(keyR(' '))
	for i, task := range s.Tasks {
		if !task.Done {
			t.Fatalf("aralık (0-2) tamamlanmalıydı, görev %d: %+v", i, task)
		}
	}
	a.HandleKey(keyR(' '))
	for _, task := range s.Tasks {
		if task.Done {
			t.Fatalf("ikinci Space aralığı geri almalıydı: %+v", task)
		}
	}
	// Görsel aralık silme: imleç 2'de, anchor 0 -> hepsini sil onayı çıkar
	a.HandleKey(keyR('d'))
	if !a.ConfirmDelete || a.PendingDeleteCount != 3 {
		t.Fatalf("aralık silme onay popuptı açılmalıydı: confirm=%v count=%d", a.ConfirmDelete, a.PendingDeleteCount)
	}
	a.HandleKey(keyR('y'))
	if len(s.Tasks) != 0 {
		t.Fatalf("aralık silinmeliydi: %+v", s.Tasks)
	}
	if a.Visual {
		t.Fatal("silme sonrası görsel mod kapanmalıydı")
	}
}

func TestVisualRangeDeleteMiddleKeepsOutside(t *testing.T) {
	s := tempStore(t)
	s.Tasks = append(s.Tasks, store.Task{Text: "dört"})
	s.Save()
	a := NewApp(s)
	a.Dashboard = false
	a.HandleKey(keyR('j')) // iki
	a.HandleKey(keyR('V'))
	a.HandleKey(keyR('j')) // üç (aralık: iki,üç)
	a.HandleKey(keyR('d'))
	a.HandleKey(keyR('y'))
	if len(s.Tasks) != 2 || s.Tasks[0].Text != "bir" || s.Tasks[1].Text != "dört" {
		t.Fatalf("yalnızca aralık silinmeliydi (bir,dört kalmalıydı): %+v", s.Tasks)
	}
}

func TestVisualClearsOnFilterChange(t *testing.T) {
	s := tempStore(t)
	a := NewApp(s)
	a.Dashboard = false
	a.HandleKey(keyR('V'))
	a.HandleKey(Key{Type: KeyTab})
	if a.Visual {
		t.Fatal("filtre değişince görsel mod kapanmalıydı")
	}
	a.HandleKey(keyR('V'))
	a.ExecutePalette("filter1")
	if a.Visual {
		t.Fatal("palet filtre eylemi görsel modu kapatmalıydı")
	}
}

func TestVisualClearsOnInputStart(t *testing.T) {
	s := tempStore(t)
	a := NewApp(s)
	a.Dashboard = false
	a.HandleKey(keyR('V'))
	a.HandleKey(keyR('i'))
	if a.Visual {
		t.Fatal("input açılırken görsel mod kapanmalıydı")
	}
	a.HandleKey(Key{Type: KeyEsc})
	a.HandleKey(keyR('V'))
	a.HandleKey(keyR('/'))
	if a.Visual {
		t.Fatal("arama açılırken görsel mod kapanmalıydı")
	}
}

func TestCalendarNavigationAndJump(t *testing.T) {
	s := tempStore(t)
	todayStr := time.Now().Format("2006-01-02")
	tomorrowStr := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	s.Tasks = []store.Task{
		{Text: "bugünkü iş", Due: todayStr},
		{Text: "yarınki iş", Due: tomorrowStr},
		{Text: "tarihsiz iş"},
	}
	s.Save()
	a := NewApp(s)
	a.Dashboard = false
	a.HandleKey(keyR('c'))
	if a.FilterMode != 7 {
		t.Fatal("c Takvim sekmesini açmalıydı")
	}
	base := a.CalDate
	a.HandleKey(Key{Type: KeyRight}) // +1 gün
	if !a.CalDate.Equal(base.AddDate(0, 0, 1)) {
		t.Fatalf("sağ ok günü ilerletmeliydi: %v -> %v", base, a.CalDate)
	}
	a.HandleKey(keyR('l')) // +1 ay
	if a.CalDate.Month() == base.Month() {
		t.Fatal("l ayı değiştirmeliydi")
	}
	a.HandleKey(keyR('h'))          // -1 ay (geri)
	a.HandleKey(Key{Type: KeyLeft}) // tekrar bugün
	a.HandleKey(Key{Type: KeyEnter})
	if a.FilterMode != 6 || a.FilterDate != todayStr {
		t.Fatalf("Enter gün filtresine atlamalıydı: mode=%d date=%q", a.FilterMode, a.FilterDate)
	}
	vis := a.Visible()
	if len(vis) != 1 || vis[0].Task.Text != "bugünkü iş" {
		t.Fatalf("gün filtresi yanlış: %+v", vis)
	}
}

func TestSettingsSaveFailureSurfaced(t *testing.T) {
	defer func() {
		i18n.SetLang("tr")
		theme.SetTheme("night")
		config.Current = config.Config{Lang: "tr", Theme: "night"}
	}()
	dir := t.TempDir()
	ro := filepath.Join(dir, "ro")
	if err := os.Mkdir(ro, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TODO_CONFIG_FILE", filepath.Join(ro, "config.json"))
	if err := os.Chmod(ro, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(ro, 0o755) })
	config.Current = config.Load()

	s := tempStore(t)
	a := NewApp(s)
	a.Dashboard = false
	a.OpenSettings()
	a.HandleKey(Key{Type: KeyEnter}) // dil değiştir -> kaydetme denemesi (başarısız olmalı)
	if !strings.Contains(a.Message, "permission denied") {
		t.Fatalf("kayıt hatası kullanıcıya gösterilmeliydi, mesaj=%q", a.Message)
	}
	a.ShowSettings = false
	a.HandleKey(Key{Type: KeyRune, Rune: '\\'})
	if !strings.Contains(a.Message, "permission denied") {
		t.Fatalf("sidebar kayıt hatası gösterilmeliydi, mesaj=%q", a.Message)
	}
}

func TestSelectedDayDefaultsToToday(t *testing.T) {
	s := tempStore(t)
	todayStr := time.Now().Format("2006-01-02")
	s.Tasks = []store.Task{
		{Text: "bugünkü", Due: todayStr},
		{Text: "tarihsiz iş"},
	}
	s.Save()
	a := NewApp(s)
	a.Dashboard = false
	for i := 0; i < 6; i++ {
		a.CycleFilter()
	}
	if a.FilterMode != 6 || a.FilterDate != todayStr {
		t.Fatalf("mod 6 bugüne varsayılanlanmalıydı: mode=%d date=%q", a.FilterMode, a.FilterDate)
	}
	if vis := a.Visible(); len(vis) != 1 || vis[0].Task.Text != "bugünkü" {
		t.Fatalf("yalnızca bugünün görevi görünmeliydi: %+v", vis)
	}
	// Boş FilterDate ile doğrudan mod 6: liste boş (tarihsizler sızmasın)
	a2 := NewApp(s)
	a2.FilterMode = 6
	if len(a2.Visible()) != 0 {
		t.Fatalf("boş FilterDate ile mod 6 boş dönmeliydi: %+v", a2.Visible())
	}
	// Palet filter6 da bugüne varsayılanlar
	a3 := NewApp(s)
	a3.Dashboard = false
	a3.ExecutePalette("filter6")
	if a3.FilterDate != todayStr {
		t.Fatalf("palet filter6 bugüne varsayılanlanmalıydı: %q", a3.FilterDate)
	}
}

func TestCalendarTabViaCycleInitializesDate(t *testing.T) {
	s := tempStore(t)
	a := NewApp(s)
	a.Dashboard = false
	for i := 0; i < 7; i++ {
		a.CycleFilter()
	}
	if a.FilterMode != 7 {
		t.Fatalf("7 tur sonra Takvim sekmesinde olmalıydı, mode=%d", a.FilterMode)
	}
	todayStr := time.Now().Format("2006-01-02")
	if a.CalDate.Format("2006-01-02") != todayStr {
		t.Fatalf("CalDate bugün olmalıydı (sıfır tarih bug'ı): %v", a.CalDate)
	}
	// Palet filter7 de başlatmalı
	a2 := NewApp(s)
	a2.Dashboard = false
	a2.ExecutePalette("filter7")
	if a2.CalDate.Format("2006-01-02") != todayStr {
		t.Fatalf("palet filter7 CalDate'i bugüne başlatmalıydı: %v", a2.CalDate)
	}
	// Sıfır CalDate ile doğrudan sekmede gezinme de bugüne göre olmalı
	a3 := NewApp(s)
	a3.Dashboard = false
	a3.FilterMode = 7
	a3.HandleKey(Key{Type: KeyRight})
	tomorrowStr := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	if a3.CalDate.Format("2006-01-02") != tomorrowStr {
		t.Fatalf("sıfır CalDate + sağ ok yarın olmalıydı: %v", a3.CalDate)
	}
}

func TestSettingsTerminalCycle(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	t.Setenv("TODO_CONFIG_FILE", cfgPath)
	defer func() {
		config.Current = config.Config{Lang: "tr", Theme: "night"}
		i18n.SetLang("tr")
		theme.SetTheme("night")
	}()
	config.Current = config.Load()

	s := tempStore(t)
	a := NewApp(s)
	a.Dashboard = false
	a.OpenSettings()
	a.SettingsIndex = 2 // Terminal satırı
	a.HandleKey(Key{Type: KeyEnter})
	if config.Current.Terminal == "" {
		t.Fatal("ilk seçimde kurulu bir terminal seçilmeliydi (boş=Otomatik)")
	}
	if _, err := exec.LookPath(config.Current.Terminal); err != nil {
		t.Fatalf("seçilen terminal kurulu olmalıydı: %q err=%v", config.Current.Terminal, err)
	}
	data, err := os.ReadFile(cfgPath)
	if err != nil || !strings.Contains(string(data), `"terminal": "`+config.Current.Terminal+`"`) {
		t.Fatalf("seçim config'e yazılmalıydı: %q err=%v", data, err)
	}
	// Döngü sonunda tekrar Otomatik'e dönmeli
	for i := 0; i < 20 && config.Current.Terminal != ""; i++ {
		a.HandleKey(Key{Type: KeyEnter})
	}
	if config.Current.Terminal != "" {
		t.Fatalf("döngü Otomatik'e dönmeliydi, terminal=%q", config.Current.Terminal)
	}
}

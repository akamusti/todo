package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func tempStore(t *testing.T) *Store {
	t.Helper()
	s := NewStore(filepath.Join(t.TempDir(), "t.json"))
	s.Tasks = []Task{{Text: "bir"}, {Text: "iki"}, {Text: "üç"}}
	s.Save()
	return s
}

func keyR(r rune) Key    { return Key{Type: KeyRune, Rune: r} }
func keyEnter(k Key) Key { return Key{Type: KeyEnter} }

func typeText(a *App, s string) {
	for _, r := range s {
		a.HandleKey(keyR(r))
	}
}

func TestStoreRoundtrip(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "t.json")
	s := NewStore(p)
	s.Tasks = []Task{{Text: "süt al", Done: true, Priority: 3}, {Text: "koş"}}
	s.Save()
	s2 := NewStore(p)
	if len(s2.Tasks) != 2 || s2.Tasks[0].Text != "süt al" || !s2.Tasks[0].Done || s2.Tasks[0].Priority != 3 {
		t.Fatalf("roundtrip bozuk: %+v", s2.Tasks)
	}
}

func TestStoreCorruptAndClamp(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "bozuk.json")
	bozuk := `[{"text":"x","done":false,"priority":99,"created":""},{"text":"y","done":false,"priority":-5,"created":""}]`
	if err := os.WriteFile(p, []byte(bozuk), 0o644); err != nil {
		t.Fatal(err)
	}
	s := NewStore(p) // panic olmamalı, öncelikler aralığa çekilmeli
	if len(s.Tasks) != 2 || s.Tasks[0].Priority != 3 || s.Tasks[1].Priority != 0 {
		t.Fatalf("clamp: %+v", s.Tasks)
	}
	// Bozuk JSON: dosya olduğu gibi kalmalı (üzerine seed yazılmamalı)
	p2 := filepath.Join(dir, "cop.json")
	if err := os.WriteFile(p2, []byte("{bozuk"), 0o644); err != nil {
		t.Fatal(err)
	}
	s2 := NewStore(p2)
	if len(s2.Tasks) != 0 {
		t.Fatalf("bozuk json boş liste vermeli: %+v", s2.Tasks)
	}
	data, _ := os.ReadFile(p2)
	if string(data) != "{bozuk" {
		t.Fatalf("bozuk dosya değiştirilmemeliydi: %q", data)
	}
	// Okunamayan yol (klasör): seed üzerine yazmaya kalkmamalı
	s3 := NewStore(dir)
	if len(s3.Tasks) != 0 {
		t.Fatalf("klasör yolunda boş liste beklenir: %+v", s3.Tasks)
	}
	// Boş liste "[]" olarak kaydedilmeli, "null" değil
	p4 := filepath.Join(dir, "bos.json")
	s4 := NewStore(p4)
	s4.Tasks = nil
	if err := s4.Save(); err != nil {
		t.Fatal(err)
	}
	data, _ = os.ReadFile(p4)
	if strings.TrimSpace(string(data)) != "[]" {
		t.Fatalf("boş liste [] olmalı: %q", data)
	}
}

func TestFilter(t *testing.T) {
	tasks := []Task{{Text: "a"}, {Text: "b", Done: true}, {Text: "abc"}}
	if len(visOf(tasks, 0, "")) != 3 || len(visOf(tasks, 1, "")) != 2 || len(visOf(tasks, 2, "")) != 1 {
		t.Fatal("filtre hatalı")
	}
	if len(visOf(tasks, 0, "ab")) != 1 {
		t.Fatal("arama hatalı")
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

func TestCLI(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "t.json")
	s := NewStore(p)
	s.Tasks = []Task{{Text: "bir"}, {Text: "iki"}}
	s.Save()

	run := func(vars ...string) (int, string, string) {
		var out, errb bytes.Buffer
		code := runWithFile(p, vars, &out, &errb)
		return code, out.String(), errb.String()
	}

	if code, out, _ := run("add", "süt", "al"); code != 0 || !strings.Contains(out, "Eklendi") {
		t.Fatalf("add: %d %q", code, out)
	}
	if _, out, _ := run("list"); !strings.Contains(out, "1. [ ]  bir") {
		t.Fatalf("list:\n%s", out)
	}
	if code, _, _ := run("done", "1"); code != 0 {
		t.Fatal("done code")
	}
	if st := NewStore(p); !st.Tasks[0].Done {
		t.Fatal("done uygulanmadı")
	}
	if code, _, err := run("done", "99"); code != 2 || !strings.Contains(err, "geçersiz") {
		t.Fatalf("invalid: %d %q", code, err)
	}
	if code, _, _ := run("rm", "1"); code != 0 {
		t.Fatal("rm code")
	}
	if st := NewStore(p); len(st.Tasks) != 2 || st.Tasks[0].Text != "iki" {
		t.Fatalf("rm: %+v", st.Tasks)
	}
}

func TestCLIRemoveDuplicateNumbers(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "t.json")
	s := NewStore(p)
	s.Tasks = []Task{{Text: "bir"}, {Text: "iki"}, {Text: "üç"}}
	s.Save()
	var out, errb bytes.Buffer
	code := runWithFile(p, []string{"rm", "1", "1"}, &out, &errb)
	if code != 0 {
		t.Fatalf("code %d err %q", code, errb.String())
	}
	st := NewStore(p)
	if len(st.Tasks) != 2 || st.Tasks[0].Text != "iki" || st.Tasks[1].Text != "üç" {
		t.Fatalf("rm 1 1 yanlış sildi: %+v", st.Tasks)
	}
}

func TestCLIOddArgs(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "t.json")
	s := NewStore(p)
	s.Tasks = []Task{{Text: "bir"}}
	s.Save()
	run := func(vars ...string) (int, string, string) {
		var out, errb bytes.Buffer
		return runWithFile(p, vars, &out, &errb), out.String(), errb.String()
	}
	// Alt komut --help yardım basmalı, hata vermemeli
	for _, cmd := range []string{"list", "add", "done", "rm", "edit"} {
		if code, out, _ := run(cmd, "--help"); code != 0 || !strings.Contains(out, "Kullanım") {
			t.Fatalf("%s --help: %d %q", cmd, code, out[:min(40, len(out))])
		}
	}
	// Değersiz -p hata vermeli, "-p" diye görev EKLENMEMELİ
	if code, _, _ := run("add", "-p"); code != 2 {
		t.Fatalf("bare -p code=%d", code)
	}
	if st := NewStore(p); len(st.Tasks) != 1 {
		t.Fatalf("bare -p görev ekledi: %+v", st.Tasks)
	}
	// -p3 ve --priority=2 formları
	if code, _, _ := run("add", "-p3", "acil"); code != 0 {
		t.Fatal("-p3")
	}
	if code, _, _ := run("add", "--priority=2", "orta"); code != 0 {
		t.Fatal("--priority=2")
	}
	st := NewStore(p)
	if st.Tasks[1].Priority != 3 || st.Tasks[2].Priority != 2 {
		t.Fatalf("öncelik formları: %+v", st.Tasks)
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
	store := NewStore(filepath.Join(ro, "t.json")) // seed kayıt da başarısız olabilir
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

func TestCorruptFileBackedUp(t *testing.T) {
	dir := t.TempDir()
	pth := filepath.Join(dir, "todos.json")
	if err := os.WriteFile(pth, []byte("{bozuk veri"), 0o644); err != nil {
		t.Fatal(err)
	}
	_ = NewStore(pth)
	bak, err := os.ReadFile(pth + ".bak")
	if err != nil || string(bak) != "{bozuk veri" {
		t.Fatalf("bozuk dosyanın .bak yedeği olmalıydı: %q err=%v", bak, err)
	}
	// İkinci yüklemede mevcut .bak ezilmemeli
	if err := os.WriteFile(pth+".bak", []byte("isaret"), 0o644); err != nil {
		t.Fatal(err)
	}
	_ = NewStore(pth)
	bak, _ = os.ReadFile(pth + ".bak")
	if string(bak) != "isaret" {
		t.Fatalf("var olan .bak ezilmemeliydi: %q", bak)
	}
}

func runWithFile(path string, args []string, out, errb *bytes.Buffer) int {
	argv := append([]string{"--file", path}, args...)
	return run(argv, out, errb)
}

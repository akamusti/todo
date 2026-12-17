package store

import (
	"github.com/akamusti/todo/internal/i18n"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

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
	if len(VisibleTasks(tasks, 0, "")) != 3 || len(VisibleTasks(tasks, 1, "")) != 2 || len(VisibleTasks(tasks, 2, "")) != 1 {
		t.Fatal("filtre hatalı")
	}
	if len(VisibleTasks(tasks, 0, "ab")) != 1 {
		t.Fatal("arama hatalı")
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

func TestVisibleTasksTurkishFold(t *testing.T) {
	defer i18n.SetLang("tr")
	i18n.SetLang("tr")
	tasks := []Task{{Text: "IŞIK hızı"}, {Text: "süt al"}}
	if got := VisibleTasks(tasks, 0, "ışık"); len(got) != 1 {
		t.Fatalf("TR: 'ışık' araması IŞIK görevini bulmalıydı, got=%d", len(got))
	}
	if got := VisibleTasks(tasks, 0, "IŞIK"); len(got) != 1 {
		t.Fatalf("TR: 'IŞIK' araması da bulmalıydı, got=%d", len(got))
	}
	i18n.SetLang("en")
	tasks2 := []Task{{Text: "TITLE CARD"}}
	if got := VisibleTasks(tasks2, 0, "title"); len(got) != 1 {
		t.Fatalf("EN: 'title' araması TITLE görevini bulmalıydı, got=%d", len(got))
	}
}

func TestLoadSanitizesControlChars(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "t.json")
	bozuk := "[{\"text\":\"a\\u001b[31mKIRMIZI\\nsatir2\\t!bitti\",\"done\":false,\"priority\":0,\"created\":\"\"}]"
	if err := os.WriteFile(p, []byte(bozuk), 0o644); err != nil {
		t.Fatal(err)
	}
	s := NewStore(p)
	if len(s.Tasks) != 1 {
		t.Fatalf("görev yüklenmeliydi: %+v", s.Tasks)
	}
	for _, r := range s.Tasks[0].Text {
		if r < 0x20 || r == 0x7f {
			t.Fatalf("kontrol karakteri kaldı: %q", s.Tasks[0].Text)
		}
	}
	if !strings.Contains(s.Tasks[0].Text, "KIRMIZI") || !strings.Contains(s.Tasks[0].Text, "satir2") {
		t.Fatalf("metin bozuldu: %q", s.Tasks[0].Text)
	}
}

func TestLockExclusive(t *testing.T) {
	p := filepath.Join(t.TempDir(), "t.json")
	s1 := NewStore(p)
	if err := s1.Lock(); err != nil {
		t.Fatalf("ilk kilit: %v", err)
	}
	s2 := NewStore(p)
	if err := s2.Lock(); err == nil {
		s2.Unlock()
		t.Fatal("ikinci kilit başarılı olmamalıydı (çakışma engellenmeli)")
	}
	s1.Unlock()
	if err := s2.Lock(); err != nil {
		t.Fatalf("unlock sonrası kilit alınabilmeliydi: %v", err)
	}
	s2.Unlock()
}

func TestSavePreservesSymlink(t *testing.T) {
	dir := t.TempDir()
	real := filepath.Join(dir, "gercek.json")
	if err := os.WriteFile(real, []byte("[]"), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link.json")
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	s := NewStore(link)
	s.Tasks = append(s.Tasks, Task{Text: "baglanti testi"})
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	got, err := os.Readlink(link)
	if err != nil || got != real {
		t.Fatalf("symlink korunmalıydı: %q err=%v", got, err)
	}
	data, _ := os.ReadFile(real)
	if !strings.Contains(string(data), "baglanti testi") {
		t.Fatalf("hedef dosyaya yazılmalıydı: %s", data)
	}
}

func TestExternalChangeDetectedOnSave(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "t.json")
	s := NewStore(p)
	s.Tasks = []Task{{Text: "orijinal"}}
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	// Dışarıdan değiştir
	if err := os.WriteFile(p, []byte("[\n  {\n    \"text\": \"dışarıdan\",\n    \"done\": false,\n    \"priority\": 0,\n    \"created\": \"\"\n  }\n]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s.Tasks = append(s.Tasks, Task{Text: "benim eklediğim"})
	err := s.Save()
	if err == nil {
		t.Fatal("dış değişiklik algılanmalıydı")
	}
	// Diskteki (dış) içerik korunmalı, bellek de ona dönmeli
	data, _ := os.ReadFile(p)
	if !strings.Contains(string(data), "dışarıdan") || strings.Contains(string(data), "benim eklediğim") {
		t.Fatalf("disk içeriği ezilmemeliydi: %s", data)
	}
	if len(s.Tasks) != 1 || s.Tasks[0].Text != "dışarıdan" {
		t.Fatalf("bellek diskteki hâle dönmeliydi: %+v", s.Tasks)
	}
	// Artık normal kayıt çalışmalı (hash güncel)
	s.Tasks = append(s.Tasks, Task{Text: "ikinci"})
	if err := s.Save(); err != nil {
		t.Fatalf("reload sonrası kayıt çalışmalıydı: %v", err)
	}
}

func TestLoadToleratesBOM(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "t.json")
	data := append([]byte{0xEF, 0xBB, 0xBF}, []byte(`[{"text":"bomlu görev","done":false,"priority":1,"created":""}]`)...)
	if err := os.WriteFile(p, data, 0o644); err != nil {
		t.Fatal(err)
	}
	s := NewStore(p)
	if len(s.Tasks) != 1 || s.Tasks[0].Text != "bomlu görev" {
		t.Fatalf("BOM'lu dosya okunmalıydı: %+v", s.Tasks)
	}
}

func TestSaveThroughDanglingSymlink(t *testing.T) {
	dir := t.TempDir()
	real := filepath.Join(dir, "henuz-yok.json")
	link := filepath.Join(dir, "link.json")
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	s := NewStore(link)
	s.Tasks = []Task{{Text: "hedefe yaz"}}
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	got, err := os.Readlink(link)
	if err != nil || got != real {
		t.Fatalf("dangling symlink korunmalıydı: %q err=%v", got, err)
	}
	data, err := os.ReadFile(real)
	if err != nil || !strings.Contains(string(data), "hedefe yaz") {
		t.Fatalf("içerik hedefe yazılmalıydı: %s err=%v", data, err)
	}
}

func TestSeedTasksLocalized(t *testing.T) {
	defer i18n.SetLang("tr")
	i18n.SetLang("en")
	s := NewStore(filepath.Join(t.TempDir(), "t.json"))
	if len(s.Tasks) == 0 || !strings.Contains(s.Tasks[0].Text, "Neovim shortcuts") {
		t.Fatalf("EN açılışında İngilizce örnek görevler gelmeliydi: %+v", s.Tasks)
	}
	i18n.SetLang("tr")
	s2 := NewStore(filepath.Join(t.TempDir(), "t.json"))
	if len(s2.Tasks) == 0 || !strings.Contains(s2.Tasks[0].Text, "Neovim kısayollarını") {
		t.Fatalf("TR açılışında Türkçe örnekler korunmalıydı: %+v", s2.Tasks)
	}
}

func TestDueParsingAndFilters(t *testing.T) {
	defer i18n.SetLang("tr")
	i18n.SetLang("tr")
	today := time.Date(2026, 12, 17, 15, 0, 0, 0, time.Local)
	for in, want := range map[string]string{
		"today": "2026-12-17", "bugün": "2026-12-17", "BUGUN": "2026-12-17",
		"tomorrow": "2026-12-18", "yarın": "2026-12-18", "2027-01-05": "2027-01-05",
	} {
		if got, ok := ParseDue(in, today); !ok || got != want {
			t.Errorf("ParseDue(%q) = %q,%v want %s", in, got, ok, want)
		}
	}
	if _, ok := ParseDue("2026-13-40", today); ok {
		t.Error("geçersiz tarih kabul edilmemeliydi")
	}
	if _, ok := ParseDue("pazartesi", today); ok {
		t.Error("serbest metin tarih kabul edilmemeliydi")
	}

	tasks := []Task{
		{Text: "bugünki", Due: "2026-12-17"},
		{Text: "gecikmiş", Due: "2026-12-16"},
		{Text: "yarınki", Due: "2026-12-18"},
		{Text: "gelecek", Due: "2026-12-25"},
		{Text: "tarihsiz"},
		{Text: "bitmiş bugün", Done: true, Due: "2026-12-17"},
	}
	// Not: VisibleTasks gerçek "bugün"ü kullanır; sistem tarihiyle hizalamak için
	// görevleri bugünün tarihine göre üret:
	todayStr := time.Now().Format("2006-01-02")
	tomorrowStr := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	yesterdayStr := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	tasks[0].Due = todayStr
	tasks[1].Due = yesterdayStr
	tasks[2].Due = tomorrowStr
	tasks[5].Due = todayStr
	if got := VisibleTasks(tasks, 3, ""); len(got) != 2 {
		t.Fatalf("Bugün filtresi bugün+geckmiş (bitmemiş) olmalıydı, got=%d", len(got))
	}
	if got := VisibleTasks(tasks, 4, ""); len(got) != 1 || got[0].Task.Text != "yarınki" {
		t.Fatalf("Yarın filtresi yanlış: %+v", got)
	}
	if got := VisibleTasks(tasks, 5, ""); len(got) != 1 || got[0].Task.Text != "gecikmiş" {
		t.Fatalf("Gecikmiş filtresi yanlış: %+v", got)
	}
	if s := DueSuffix(todayStr, false, time.Now()); !strings.Contains(s, "bugün") {
		t.Fatalf("bugün etiketi: %q", s)
	}
	if s := DueSuffix(yesterdayStr, false, time.Now()); !strings.HasPrefix(s, " · !") {
		t.Fatalf("gecikmiş etiketi ! ile başlamalıydı: %q", s)
	}
	if s := DueSuffix("", false, time.Now()); s != "" {
		t.Fatalf("tarihsizde etiket olmamalıydı: %q", s)
	}
	// Seed'de ilk görev bugün'e due olmalı
	seeds := SeedTasks()
	if seeds[0].Due != todayStr {
		t.Fatalf("seed[0] bugün due olmalıydı: %+v", seeds[0])
	}
}

func TestParseDueNormalizes(t *testing.T) {
	today := time.Date(2026, 12, 17, 12, 0, 0, 0, time.Local)
	if got, ok := ParseDue("2026-2-7", today); !ok || got != "2026-02-07" {
		t.Fatalf("tek haneli tarih kanonik olmalıydı: %q %v", got, ok)
	}
	if got, ok := ParseDue("@today", today); !ok || got != "2026-12-17" {
		t.Fatalf("@today kabul edilmeliydi: %q %v", got, ok)
	}
	// Load: boşluklu/tek haneli due da normalize edilmeli
	dir := t.TempDir()
	p := filepath.Join(dir, "t.json")
	data := []byte(`[{"text":"x","done":false,"priority":0,"created":"","due":" 2026-2-7 "}]`)
	if err := os.WriteFile(p, data, 0o644); err != nil {
		t.Fatal(err)
	}
	s := NewStore(p)
	if len(s.Tasks) != 1 || s.Tasks[0].Due != "2026-02-07" {
		t.Fatalf("load normalize etmeliydi: %+v", s.Tasks)
	}
}

func TestDueSuffixDoneAndYear(t *testing.T) {
	defer i18n.SetLang("tr")
	i18n.SetLang("tr")
	today := time.Date(2026, 12, 17, 12, 0, 0, 0, time.Local)
	if s := DueSuffix("2026-12-16", true, today); strings.Contains(s, "!") {
		t.Fatalf("bitmiş görevde ! olmamalıydı: %q", s)
	}
	if s := DueSuffix("2026-12-16", false, today); !strings.HasPrefix(s, " · !") {
		t.Fatalf("bitmemiş gecikmişte ! olmalıydı: %q", s)
	}
	if s := DueSuffix("2027-01-05", false, today); !strings.Contains(s, "2027") {
		t.Fatalf("farklı yıl tarih göstermeliydi: %q", s)
	}
	if s := DueSuffix("2026-12-25", false, today); strings.Contains(s, "2026") {
		t.Fatalf("aynı yıl tarihte yıl gerekmezdi: %q", s)
	}
}

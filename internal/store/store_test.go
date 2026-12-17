package store

import (
	"github.com/akamusti/todo/internal/i18n"
	"os"
	"path/filepath"
	"strings"
	"testing"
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

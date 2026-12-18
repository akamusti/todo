package cli

import (
	"bytes"
	"github.com/akamusti/todo/internal/i18n"
	"github.com/akamusti/todo/internal/store"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCLI(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "t.json")
	s := store.NewStore(p)
	s.Tasks = []store.Task{{Text: "bir"}, {Text: "iki"}}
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
	if st := store.NewStore(p); !st.Tasks[0].Done {
		t.Fatal("done uygulanmadı")
	}
	if code, _, err := run("done", "99"); code != 2 || !strings.Contains(err, "geçersiz") {
		t.Fatalf("invalid: %d %q", code, err)
	}
	if code, _, _ := run("rm", "1"); code != 0 {
		t.Fatal("rm code")
	}
	if st := store.NewStore(p); len(st.Tasks) != 2 || st.Tasks[0].Text != "iki" {
		t.Fatalf("rm: %+v", st.Tasks)
	}
}

func TestCLIRemoveDuplicateNumbers(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "t.json")
	s := store.NewStore(p)
	s.Tasks = []store.Task{{Text: "bir"}, {Text: "iki"}, {Text: "üç"}}
	s.Save()
	var out, errb bytes.Buffer
	code := runWithFile(p, []string{"rm", "1", "1"}, &out, &errb)
	if code != 0 {
		t.Fatalf("code %d err %q", code, errb.String())
	}
	st := store.NewStore(p)
	if len(st.Tasks) != 2 || st.Tasks[0].Text != "iki" || st.Tasks[1].Text != "üç" {
		t.Fatalf("rm 1 1 yanlış sildi: %+v", st.Tasks)
	}
}

func TestCLIOddArgs(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "t.json")
	s := store.NewStore(p)
	s.Tasks = []store.Task{{Text: "bir"}}
	s.Save()
	run := func(vars ...string) (int, string, string) {
		var out, errb bytes.Buffer
		return runWithFile(p, vars, &out, &errb), out.String(), errb.String()
	}
	if _, out, _ := run("--help"); !strings.Contains(out, "--due") {
		t.Fatal("yardım metni --due kullanımını anlatmalıydı")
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
	if st := store.NewStore(p); len(st.Tasks) != 1 {
		t.Fatalf("bare -p görev ekledi: %+v", st.Tasks)
	}
	// -p3 ve --priority=2 formları
	if code, _, _ := run("add", "-p3", "acil"); code != 0 {
		t.Fatal("-p3")
	}
	if code, _, _ := run("add", "--priority=2", "orta"); code != 0 {
		t.Fatal("--priority=2")
	}
	st := store.NewStore(p)
	if st.Tasks[1].Priority != 3 || st.Tasks[2].Priority != 2 {
		t.Fatalf("öncelik formları: %+v", st.Tasks)
	}
}

func runWithFile(path string, args []string, out, errb *bytes.Buffer) int {
	argv := append([]string{"--file", path}, args...)
	return Run(argv, out, errb)
}

func TestFileFlagPositions(t *testing.T) {
	dir := t.TempDir()
	f1 := filepath.Join(dir, "one.json")
	f2 := filepath.Join(dir, "two.json")
	var out, errb bytes.Buffer

	// Komuttan hemen sonra --file: çalışmalı (hedef f2)
	if code := Run([]string{"add", "--file", f2, "ikinci dosya"}, &out, &errb); code != 0 {
		t.Fatalf("add --file sonrası: code=%d err=%q", code, errb.String())
	}
	if st := store.NewStore(f2); len(st.Tasks) == 0 || st.Tasks[len(st.Tasks)-1].Text != "ikinci dosya" {
		t.Fatalf("görev f2'ye gitmeliydi: %+v", st.Tasks)
	}

	// Metnin ortasındaki --file bayrak DEĞİL, görev metni olmalı
	out.Reset()
	errb.Reset()
	if code := Run([]string{"--file", f1, "add", "buy", "--file", "milk"}, &out, &errb); code != 0 {
		t.Fatalf("metin --file: code=%d err=%q", code, errb.String())
	}
	st := store.NewStore(f1)
	last := st.Tasks[len(st.Tasks)-1].Text
	if last != "buy --file milk" {
		t.Fatalf("metin bozuldu: %q", last)
	}
	if _, err := os.Stat("milk"); err == nil {
		t.Fatal("'milk' dosyası oluştu: --file metinde bayrak sanılmış")
	}
}

func TestHelpAndUnknownDoNotCreateDataFile(t *testing.T) {
	dir := t.TempDir()
	data := filepath.Join(dir, "todos.json")
	t.Setenv("TODO_FILE", data)
	var out, errb bytes.Buffer
	if code := Run([]string{"--help"}, &out, &errb); code != 0 {
		t.Fatalf("--help code=%d", code)
	}
	if code := Run([]string{"list", "--help"}, &out, &errb); code != 0 {
		t.Fatalf("list --help code=%d", code)
	}
	if code := Run([]string{"bilinmeyen"}, &out, &errb); code != 2 {
		t.Fatalf("bilinmeyen komut code=%d", code)
	}
	if _, err := os.Stat(data); !os.IsNotExist(err) {
		t.Fatal("yardım/bilinmeyen komut veri dosyası OLUŞTURMAMALI")
	}
}

func TestRunRefusesWhenLocked(t *testing.T) {
	i18n.SetLang("tr")
	defer i18n.SetLang("tr")
	dir := t.TempDir()
	p := filepath.Join(dir, "t.json")
	holder := store.NewStore(p)
	holder.Tasks = []store.Task{{Text: "mevcut"}}
	holder.Save()
	if err := holder.Lock(); err != nil {
		t.Fatal(err)
	}
	defer holder.Unlock()
	var out, errb bytes.Buffer
	code := Run([]string{"--file", p, "add", "yeni"}, &out, &errb)
	if code != 2 || !strings.Contains(errb.String(), "kilitli") {
		t.Fatalf("kilitliyken add reddedilmeliydi: code=%d err=%q", code, errb.String())
	}
	// Okuma (list) kilitten etkilenmez
	out.Reset()
	errb.Reset()
	if code := Run([]string{"--file", p, "list"}, &out, &errb); code != 0 {
		t.Fatalf("list kilitten etkilenmemeliydi: code=%d err=%q", code, errb.String())
	}
}

func TestDoneOnEmptyListMessage(t *testing.T) {
	i18n.SetLang("tr")
	defer i18n.SetLang("tr")
	dir := t.TempDir()
	p := filepath.Join(dir, "bos.json")
	if err := os.WriteFile(p, []byte("[]"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	code := Run([]string{"--file", p, "done", "1"}, &out, &errb)
	if code != 2 || !strings.Contains(errb.String(), "görev yok") || strings.Contains(errb.String(), "1-0") {
		t.Fatalf("boş liste mesajı yanlış: code=%d err=%q", code, errb.String())
	}
}

func TestEditRejectsEmptyText(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "t.json")
	s := store.NewStore(p)
	s.Tasks = []store.Task{{Text: "asil görev"}}
	s.Save()
	var out, errb bytes.Buffer
	if code := Run([]string{"--file", p, "edit", "1", "   "}, &out, &errb); code != 2 {
		t.Fatalf("boş edit reddedilmeliydi, code=%d", code)
	}
	if st := store.NewStore(p); len(st.Tasks) != 1 || st.Tasks[0].Text != "asil görev" {
		t.Fatalf("görev korunmalıydı: %+v", st.Tasks)
	}
}

func TestEmptyFileFlagIsError(t *testing.T) {
	i18n.SetLang("tr")
	defer i18n.SetLang("tr")
	dir := t.TempDir()
	def := filepath.Join(dir, "default.json")
	t.Setenv("TODO_FILE", def)
	var out, errb bytes.Buffer
	if code := Run([]string{"--file=", "list"}, &out, &errb); code != 2 {
		t.Fatalf("--file= boş hata vermeliydi, code=%d out=%q", code, out.String())
	}
	if _, err := os.Stat(def); !os.IsNotExist(err) {
		t.Fatal("varsayılan dosya oluşmamalıydı")
	}
}

func TestConflictingListFiltersError(t *testing.T) {
	i18n.SetLang("tr")
	defer i18n.SetLang("tr")
	dir := t.TempDir()
	p := filepath.Join(dir, "t.json")
	s := store.NewStore(p)
	s.Tasks = []store.Task{{Text: "bir"}}
	s.Save()
	var out, errb bytes.Buffer
	if code := Run([]string{"--file", p, "list", "active", "done"}, &out, &errb); code != 2 {
		t.Fatalf("çelişkili filtre hata vermeliydi, code=%d", code)
	}
	out.Reset()
	errb.Reset()
	if code := Run([]string{"--file", p, "list", "active"}, &out, &errb); code != 0 {
		t.Fatalf("tek filtre çalışmalıydı, code=%d err=%q", code, errb.String())
	}
}

func TestDashDashTerminator(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "t.json")
	s := store.NewStore(p)
	s.Tasks = []store.Task{{Text: "bir"}}
	s.Save()
	var out, errb bytes.Buffer
	// add: -- sonrası literal metin (-p3 öncelik değil)
	if code := Run([]string{"--file", p, "add", "--", "-p3", "görev"}, &out, &errb); code != 0 {
		t.Fatalf("add --: code=%d err=%q", code, errb.String())
	}
	st := store.NewStore(p)
	last := st.Tasks[len(st.Tasks)-1]
	if last.Text != "-p3 görev" || last.Priority != 0 {
		t.Fatalf("-- sonrası literal olmalıydı: %+v", last)
	}
	// done: -- 1 çalışmalı
	out.Reset()
	errb.Reset()
	if code := Run([]string{"--file", p, "done", "--", "1"}, &out, &errb); code != 0 {
		t.Fatalf("done -- 1: code=%d err=%q", code, errb.String())
	}
	if st := store.NewStore(p); !st.Tasks[0].Done {
		t.Fatal("done -- 1 uygulanmalıydı")
	}
	// list: -- active çalışmalı
	out.Reset()
	errb.Reset()
	if code := Run([]string{"--file", p, "list", "--", "active"}, &out, &errb); code != 0 {
		t.Fatalf("list -- active: code=%d err=%q", code, errb.String())
	}
}

func TestAddWithDueAndDateFilters(t *testing.T) {
	i18n.SetLang("tr")
	defer i18n.SetLang("tr")
	dir := t.TempDir()
	p := filepath.Join(dir, "t.json")
	todayStr := time.Now().Format("2006-01-02")
	tomorrowStr := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	var out, errb bytes.Buffer
	run := func(vars ...string) (int, string, string) {
		out.Reset()
		errb.Reset()
		code := Run(append([]string{"--file", p}, vars...), &out, &errb)
		return code, out.String(), errb.String()
	}
	// seed yok: dosyayı boş başlat
	st := store.NewStore(p)
	st.Tasks = []store.Task{}
	st.Save()

	if code, _, err := run("add", "--due", "tomorrow", "yarınki iş"); code != 0 {
		t.Fatalf("add --due tomorrow: %d %q", code, err)
	}
	if code, _, err := run("add", "-d", todayStr, "bugünkü iş"); code != 0 {
		t.Fatalf("add -d tarih: %d %q", code, err)
	}
	if code, _, err := run("add", "tarihsiz"); code != 0 {
		t.Fatalf("add tarihsiz: %d %q", code, err)
	}
	if code, _, err := run("add", "--due", "pazartesi", "x"); code != 2 {
		t.Fatalf("geçersiz due reddedilmeliydi, code=%d err=%q", code, err)
	}
	st = store.NewStore(p)
	if len(st.Tasks) != 3 || st.Tasks[0].Due != tomorrowStr || st.Tasks[1].Due != todayStr {
		t.Fatalf("due alanları yanlış: %+v", st.Tasks)
	}
	// list today: sadece bugünkü (yarınki ve tarihsiz yok)
	_, outStr, _ := run("list", "today")
	if !strings.Contains(outStr, "bugünkü iş") || strings.Contains(outStr, "yarınki iş") || strings.Contains(outStr, "tarihsiz") {
		t.Fatalf("list today yanlış:\n%s", outStr)
	}
	// list tomorrow
	_, outStr, _ = run("list", "tomorrow")
	if !strings.Contains(outStr, "yarınki iş") || strings.Contains(outStr, "bugünkü iş") {
		t.Fatalf("list tomorrow yanlış:\n%s", outStr)
	}
	// list çıktısında tarih etiketi görünmeli
	_, outStr, _ = run("list")
	if !strings.Contains(outStr, "bugün") || !strings.Contains(outStr, "yarın") {
		t.Fatalf("liste tarih etiketi taşımalıydı:\n%s", outStr)
	}
}

func TestEditDueFlag(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "t.json")
	todayStr := time.Now().Format("2006-01-02")
	tomorrowStr := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	s := store.NewStore(p)
	s.Tasks = []store.Task{{Text: "eski", Due: todayStr}}
	s.Save()
	var out, errb bytes.Buffer
	run := func(vars ...string) int {
		out.Reset()
		errb.Reset()
		return Run(append([]string{"--file", p}, vars...), &out, &errb)
	}
	if code := run("edit", "1", "--due", "tomorrow", "yeni metin"); code != 0 {
		t.Fatalf("edit --due tomorrow: %d %q", code, errb.String())
	}
	if st := store.NewStore(p); st.Tasks[0].Text != "yeni metin" || st.Tasks[0].Due != tomorrowStr {
		t.Fatalf("due güncellenmeliydi: %+v", st.Tasks[0])
	}
	if code := run("edit", "1", "--due", "none", "temiz metin"); code != 0 {
		t.Fatalf("edit --due none: %d %q", code, errb.String())
	}
	if st := store.NewStore(p); st.Tasks[0].Due != "" {
		t.Fatalf("due temizlenmeliydi: %+v", st.Tasks[0])
	}
	if code := run("edit", "1", "--due", "bogus", "x"); code != 2 {
		t.Fatalf("geçersiz due reddedilmeliydi, code=%d", code)
	}
}

func TestListTurkishFilterAliases(t *testing.T) {
	i18n.SetLang("tr")
	defer i18n.SetLang("tr")
	dir := t.TempDir()
	p := filepath.Join(dir, "t.json")
	s := store.NewStore(p)
	s.Tasks = []store.Task{{Text: "bugünkü", Due: time.Now().Format("2006-01-02")}}
	s.Save()
	var out, errb bytes.Buffer
	for _, f := range []string{"bugün", "BUGÜN", "gecikmiş", "TÜMÜ"} {
		out.Reset()
		errb.Reset()
		if code := Run([]string{"--file", p, "list", f}, &out, &errb); code != 0 {
			t.Fatalf("list %s: code=%d err=%q", f, code, errb.String())
		}
	}
	out.Reset()
	errb.Reset()
	_ = Run([]string{"--file", p, "list", "bugün"}, &out, &errb)
	if !strings.Contains(out.String(), "bugünkü") {
		t.Fatalf("list bugün bugünkü görevi göstermeliydi: %q", out.String())
	}
}

func TestAddDueNoneMeansNoDate(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "t.json")
	s := store.NewStore(p)
	s.Tasks = []store.Task{}
	s.Save()
	var out, errb bytes.Buffer
	if code := Run([]string{"--file", p, "add", "--due", "none", "tarihsiz iş"}, &out, &errb); code != 0 {
		t.Fatalf("--due none kabul edilmeliydi: code=%d err=%q", code, errb.String())
	}
	if code := Run([]string{"--file", p, "add", "--due=yok", "ikinci"}, &out, &errb); code != 0 {
		t.Fatalf("--due=yok kabul edilmeliydi: code=%d err=%q", code, errb.String())
	}
	st := store.NewStore(p)
	if len(st.Tasks) != 2 || st.Tasks[0].Due != "" || st.Tasks[1].Due != "" {
		t.Fatalf("none/yok tarihsiz olmalıydı: %+v", st.Tasks)
	}
}

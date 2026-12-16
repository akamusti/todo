package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// todo add "..." · todo list · todo done 2 · todo rm 1 · todo (TUI)
func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

const usage = `todo — Neovim tarzı terminal todo listesi

Kullanım:
  todo                          arayüzü aç
  todo add [-p 0-3] METİN...    görev ekle (p: 1 düşük · 2 orta · 3 yüksek)
  todo list [all|active|done]   görevleri listele
  todo done NO...               görevi/leri bitir
  todo undone NO...             bitmişi geri al
  todo edit NO METİN...         görevi düzenle
  todo rm NO...                 görevi/leri sil
  todo clear-done               bitmişlerin hepsini temizle
  todo --help                   bu yardım

Numaralar 'todo list' çıktısındaki sıradır.
Veri: ~/.local/share/todo-terminal/todos.json (TODO_FILE veya --file ile değişir)
`

func run(argv []string, stdout, stderr io.Writer) int {
	// --file'ı argümanların her yerinden ayıkla (todo --file X add y / todo add y --file X)
	file := ""
	var args []string
	for i := 0; i < len(argv); i++ {
		a := argv[i]
		if a == "--file" && i+1 < len(argv) {
			file = argv[i+1]
			i++
		} else if strings.HasPrefix(a, "--file=") {
			file = strings.TrimPrefix(a, "--file=")
		} else {
			args = append(args, a)
		}
	}
	store := NewStore(file)

	if len(args) == 0 {
		if !isTTY(stdout) {
			cliList(store, 0, stdout)
			return 0
		}
		return runTUI(store)
	}

	// Alt komut yardımı: todo list --help / todo add --help / todo done --help ...
	if len(args) >= 2 && (args[1] == "--help" || args[1] == "-h") {
		fmt.Fprint(stdout, usage)
		return 0
	}

	switch args[0] {
	case "--help", "-h", "help":
		fmt.Fprint(stdout, usage)
		return 0
	case "--list", "list", "ls":
		mode := 0
		rest := args[1:]
		// eski kullanım: todo --list
		for _, a := range rest {
			switch a {
			case "active":
				mode = 1
			case "done":
				mode = 2
			case "all":
			default:
				fmt.Fprintf(stderr, "Bilinmeyen filtre: %s (all|active|done)\n", a)
				return 2
			}
		}
		cliList(store, mode, stdout)
		return 0
	case "--add":
		if len(args) < 2 {
			fmt.Fprintln(stderr, "Kullanım: todo add \"görev metni\"")
			return 2
		}
		return cliAdd(store, strings.Join(args[1:], " "), 0, stdout, stderr)
	case "add":
		rest := args[1:]
		prio := 0
		var words []string
		for i := 0; i < len(rest); i++ {
			a := rest[i]
			parsePrio := func(s string) bool {
				v, err := strconv.Atoi(s)
				if err != nil || v < 0 || v > 3 {
					fmt.Fprintln(stderr, "Öncelik 0-3 arası olmalı: -p 1|2|3")
					return false
				}
				prio = v
				return true
			}
			if a == "-p" || a == "--priority" {
				if i+1 >= len(rest) {
					fmt.Fprintln(stderr, "Öncelik gerekli: -p 1|2|3")
					return 2
				}
				if !parsePrio(rest[i+1]) {
					return 2
				}
				i++
			} else if strings.HasPrefix(a, "--priority=") {
				if !parsePrio(strings.TrimPrefix(a, "--priority=")) {
					return 2
				}
			} else if strings.HasPrefix(a, "-p") && len(a) > 2 {
				if !parsePrio(a[2:]) {
					return 2
				}
			} else {
				words = append(words, a)
			}
		}
		if len(words) == 0 {
			fmt.Fprintln(stderr, "Kullanım: todo add \"görev metni\"")
			return 2
		}
		return cliAdd(store, strings.Join(words, " "), prio, stdout, stderr)
	case "done", "undone":
		nums, ok := parseNums(args[1:], stderr)
		if !ok {
			return 2
		}
		return cliSetDone(store, nums, args[0] == "done", stdout, stderr)
	case "rm", "del", "delete", "remove":
		nums, ok := parseNums(args[1:], stderr)
		if !ok {
			return 2
		}
		return cliRemove(store, nums, stdout, stderr)
	case "edit":
		if len(args) < 3 {
			fmt.Fprintln(stderr, "Kullanım: todo edit NO \"yeni metin\"")
			return 2
		}
		n, err := strconv.Atoi(args[1])
		if err != nil {
			fmt.Fprintf(stderr, "Geçersiz numara: %s\n", args[1])
			return 2
		}
		return cliEdit(store, n, strings.Join(args[2:], " "), stdout, stderr)
	case "clear-done":
		n := 0
		var keep []Task
		for _, t := range store.Tasks {
			if t.Done {
				n++
			} else {
				keep = append(keep, t)
			}
		}
		store.Tasks = keep
		if err := store.Save(); err != nil {
			fmt.Fprintf(stderr, "Kaydedilemedi: %v\n", err)
			return 2
		}
		fmt.Fprintf(stdout, "%d bitmiş görev temizlendi.\n", n)
		return 0
	default:
		fmt.Fprintf(stderr, "Bilinmeyen komut: %s\n\n%s", args[0], usage)
		return 2
	}
}

func isTTY(w io.Writer) bool {
	if f, ok := w.(*os.File); ok {
		fi, err := f.Stat()
		return err == nil && fi.Mode()&os.ModeCharDevice != 0
	}
	return false
}

func cliList(store *Store, mode int, out io.Writer) {
	if len(store.Tasks) == 0 {
		fmt.Fprintln(out, "Görev yok. Eklemek için:  todo add \"ilk görev\"")
		return
	}
	width := len(strconv.Itoa(len(store.Tasks)))
	shown := 0
	for i, t := range store.Tasks {
		if mode == 1 && t.Done {
			continue
		}
		if mode == 2 && !t.Done {
			continue
		}
		shown++
		mark := " "
		if t.Done {
			mark = "✓"
		}
		prio := Priorities[t.Priority]
		line := fmt.Sprintf("%*d. [%s] %s %s", width, i+1, mark, prio, t.Text)
		fmt.Fprintln(out, strings.TrimRight(line, " "))
	}
	if shown == 0 {
		fmt.Fprintln(out, "Bu filtrede görev yok.")
	}
}

func cliAdd(store *Store, text string, prio int, out, stderr io.Writer) int {
	if prio < 0 {
		prio = 0
	}
	if prio > 3 {
		prio = 3
	}
	store.Tasks = append(store.Tasks, Task{Text: text, Priority: prio, Created: nowStr()})
	if err := store.Save(); err != nil {
		fmt.Fprintf(stderr, "Kaydedilemedi: %v\n", err)
		return 2
	}
	fmt.Fprintf(out, "Eklendi [%d]: %s\n", len(store.Tasks), text)
	return 0
}

func parseNums(args []string, stderr io.Writer) ([]int, bool) {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "Numara gerekli (bkz. todo list)")
		return nil, false
	}
	var nums []int
	for _, a := range args {
		n, err := strconv.Atoi(a)
		if err != nil {
			fmt.Fprintf(stderr, "Geçersiz numara: %s\n", a)
			return nil, false
		}
		nums = append(nums, n)
	}
	return nums, true
}

func checkNums(store *Store, nums []int, stderr io.Writer) bool {
	var bad []string
	for _, n := range nums {
		if n < 1 || n > len(store.Tasks) {
			bad = append(bad, strconv.Itoa(n))
		}
	}
	if len(bad) > 0 {
		fmt.Fprintf(stderr, "Hata: geçersiz numara: %s (1-%d arası olmalı, bkz. `todo list`)\n",
			strings.Join(bad, ", "), len(store.Tasks))
		return false
	}
	return true
}

func dedupe(nums []int) []int {
	seen := map[int]bool{}
	var out []int
	for _, n := range nums {
		if !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	return out
}

func cliSetDone(store *Store, nums []int, done bool, out, stderr io.Writer) int {
	nums = dedupe(nums)
	if !checkNums(store, nums, stderr) {
		return 2
	}
	for _, n := range nums {
		t := &store.Tasks[n-1]
		t.Done = done
		verb := "Geri alındı"
		if done {
			verb = "Bitti"
		}
		fmt.Fprintf(out, "%s [%d]: %s\n", verb, n, t.Text)
	}
	if err := store.Save(); err != nil {
		fmt.Fprintf(stderr, "Kaydedilemedi: %v\n", err)
		return 2
	}
	return 0
}

func cliRemove(store *Store, nums []int, out, stderr io.Writer) int {
	nums = dedupe(nums) // aynı numara iki kez silinirse yanlış görev uçar
	if !checkNums(store, nums, stderr) {
		return 2
	}
	// Büyükten küçüğe sil
	sorted := append([]int(nil), nums...)
	for i := 0; i < len(sorted); i++ {
		for j := i + 1; j < len(sorted); j++ {
			if sorted[j] > sorted[i] {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}
	for _, n := range sorted {
		t := store.Tasks[n-1]
		store.Tasks = append(store.Tasks[:n-1], store.Tasks[n:]...)
		fmt.Fprintf(out, "Silindi [%d]: %s\n", n, t.Text)
	}
	if err := store.Save(); err != nil {
		fmt.Fprintf(stderr, "Kaydedilemedi: %v\n", err)
		return 2
	}
	return 0
}

func cliEdit(store *Store, number int, text string, out, stderr io.Writer) int {
	if !checkNums(store, []int{number}, stderr) {
		return 2
	}
	store.Tasks[number-1].Text = text
	if err := store.Save(); err != nil {
		fmt.Fprintf(stderr, "Kaydedilemedi: %v\n", err)
		return 2
	}
	fmt.Fprintf(out, "Güncellendi [%d]: %s\n", number, text)
	return 0
}

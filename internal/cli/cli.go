package cli

import (
	"fmt"
	"github.com/akamusti/todo/internal/config"
	"github.com/akamusti/todo/internal/i18n"
	storepkg "github.com/akamusti/todo/internal/store"
	"github.com/akamusti/todo/internal/theme"
	"github.com/akamusti/todo/internal/tui"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
)

// todo add "..." · todo list · todo done 2 · todo rm 1 · todo (TUI)
func Run(argv []string, stdout, stderr io.Writer) int {
	config.Current = config.Load()
	lang := config.Current.Lang
	if v := strings.ToLower(os.Getenv("TODO_LANG")); v == "en" || v == "tr" {
		lang = v // env görüntüyü ezer ama kayıtlı tercihi değiştirmez
	}
	i18n.SetLang(lang)
	theme.SetTheme(config.Current.Theme)

	// --file yalnızca komut öncesi veya komuttan hemen sonra bayrak sayılır;
	// görev metninin içindeki "--file" metin olarak kalır.
	file := ""
	var args []string
	commandSeen := false
	afterCommand := false
	for i := 0; i < len(argv); i++ {
		a := argv[i]
		eligible := !commandSeen || afterCommand
		if eligible && a == "--file" && i+1 < len(argv) {
			file = argv[i+1]
			i++
			afterCommand = false
			continue
		}
		if eligible && strings.HasPrefix(a, "--file=") {
			file = strings.TrimPrefix(a, "--file=")
			if file == "" {
				fmt.Fprintln(stderr, i18n.S.ErrFileEmpty)
				return 2
			}
			afterCommand = false
			continue
		}
		args = append(args, a)
		if !commandSeen {
			commandSeen = true
			afterCommand = true
		} else {
			afterCommand = false
		}
	}
	// Yardım ve bilinmeyen komutlar veri dosyasını bile oluşturmamalı:
	// store'u bunları eledikten SONRA aç.
	if len(args) > 0 {
		if args[0] == "--help" || args[0] == "-h" || args[0] == "help" ||
			(len(args) >= 2 && (args[1] == "--help" || args[1] == "-h")) {
			fmt.Fprint(stdout, i18n.UsageText())
			return 0
		}
		switch args[0] {
		case "add", "list", "ls", "done", "undone", "rm", "del", "delete", "remove",
			"edit", "clear-done", "--list", "--add":
			// geçerli komut, devam et
		default:
			fmt.Fprintf(stderr, i18n.S.UnknownCmdFmt+"\n\n%s", args[0], i18n.UsageText())
			return 2
		}
	}

	store := storepkg.NewStore(file)

	// Değiştiren komutlar / TUI veri dosyasını kilitler: ikinci örnek üzerine yazamaz.
	mutating := false
	if len(args) == 0 {
		mutating = isTTY(stdout)
	} else {
		switch args[0] {
		case "add", "done", "undone", "rm", "del", "delete", "remove", "edit", "clear-done", "--add":
			mutating = true
		}
	}
	if mutating {
		if err := store.Lock(); err != nil {
			fmt.Fprintf(stderr, i18n.S.ErrLockedFmt+"\n", err)
			return 2
		}
		defer store.Unlock()
	}

	if len(args) == 0 {
		if !isTTY(stdout) {
			cliList(store, 0, stdout)
			return 0
		}
		return tui.Run(store)
	}

	switch args[0] {
	case "--help", "-h", "help":
		fmt.Fprint(stdout, i18n.UsageText())
		return 0
	case "--list", "list", "ls":
		mode := 0
		rest := args[1:]
		// eski kullanım: todo --list
		seenFilter := false
		for _, a := range rest {
			if a == "--" {
				continue
			}
			key := i18n.Fold(a) // Türkçe takma adlar da kabul edilir (bugün, aktif, ...)
			switch key {
			case "active", "aktif",
				"done", "bitti",
				"all", "tümü", "tumu",
				"today", "bugün", "bugun",
				"tomorrow", "yarın", "yarin",
				"overdue", "gecikmiş", "gecikmis":
				if seenFilter {
					fmt.Fprintf(stderr, i18n.S.ErrFilterConflict+"\n", a)
					return 2
				}
				seenFilter = true
				switch key {
				case "active", "aktif":
					mode = 1
				case "done", "bitti":
					mode = 2
				case "today", "bugün", "bugun":
					mode = 3
				case "tomorrow", "yarın", "yarin":
					mode = 4
				case "overdue", "gecikmiş", "gecikmis":
					mode = 5
				}
			default:
				fmt.Fprintf(stderr, i18n.S.UnknownFilterFmt+"\n", a)
				return 2
			}
		}
		cliList(store, mode, stdout)
		return 0
	case "--add":
		if len(args) < 2 {
			fmt.Fprintln(stderr, i18n.S.UsageAdd)
			return 2
		}
		return cliAdd(store, strings.Join(args[1:], " "), 0, "", stdout, stderr)
	case "add":
		rest := args[1:]
		prio := 0
		due := ""
		literal := false
		var words []string
		for i := 0; i < len(rest); i++ {
			a := rest[i]
			if a == "--" && !literal {
				literal = true // sonrası bayrak değil, düz metin
				continue
			}
			if literal {
				words = append(words, a)
				continue
			}
			parseDue := func(s string) bool {
				if v := strings.ToLower(s); v == "none" || v == "yok" {
					due = ""
					return true
				}
				v, ok := storepkg.ParseDue(s, time.Now())
				if !ok {
					fmt.Fprintf(stderr, i18n.S.InvalidDueFmt+"\n", s)
					return false
				}
				due = v
				return true
			}
			parsePrio := func(s string) bool {
				v, err := strconv.Atoi(s)
				if err != nil || v < 0 || v > 3 {
					fmt.Fprintln(stderr, i18n.S.PriorityErr)
					return false
				}
				prio = v
				return true
			}
			if a == "-d" || a == "--due" {
				if i+1 >= len(rest) {
					fmt.Fprintf(stderr, i18n.S.InvalidDueFmt+"\n", "")
					return 2
				}
				if !parseDue(rest[i+1]) {
					return 2
				}
				i++
			} else if strings.HasPrefix(a, "--due=") {
				if !parseDue(strings.TrimPrefix(a, "--due=")) {
					return 2
				}
			} else if strings.HasPrefix(a, "-d") && len(a) > 2 {
				if !parseDue(a[2:]) {
					return 2
				}
			} else if a == "-p" || a == "--priority" {
				if i+1 >= len(rest) {
					fmt.Fprintln(stderr, i18n.S.PriorityNeeded)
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
			fmt.Fprintln(stderr, i18n.S.UsageAdd)
			return 2
		}
		return cliAdd(store, strings.Join(words, " "), prio, due, stdout, stderr)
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
			fmt.Fprintln(stderr, i18n.S.UsageEdit)
			return 2
		}
		n, err := strconv.Atoi(args[1])
		if err != nil {
			fmt.Fprintf(stderr, i18n.S.InvalidNumFmt+"\n", args[1])
			return 2
		}
		// Metin içinde --due/-d de ayrıştırılır; "--" sonrası literaldir.
		due, setDue, literal := "", false, false
		var words []string
		rest := args[2:]
		for idx := 0; idx < len(rest); idx++ {
			a := rest[idx]
			if a == "--" && !literal {
				literal = true
				continue
			}
			if literal {
				words = append(words, a)
				continue
			}
			parseDue := func(s string) bool {
				v := strings.ToLower(s)
				if v == "none" || v == "yok" {
					due, setDue = "", true
					return true
				}
				parsed, ok := storepkg.ParseDue(s, time.Now())
				if !ok {
					fmt.Fprintf(stderr, i18n.S.InvalidDueFmt+"\n", s)
					return false
				}
				due, setDue = parsed, true
				return true
			}
			if a == "-d" || a == "--due" {
				if idx+1 >= len(rest) || !parseDue(rest[idx+1]) {
					if idx+1 >= len(rest) {
						fmt.Fprintf(stderr, i18n.S.InvalidDueFmt+"\n", "")
					}
					return 2
				}
				idx++
			} else if strings.HasPrefix(a, "--due=") {
				if !parseDue(strings.TrimPrefix(a, "--due=")) {
					return 2
				}
			} else if strings.HasPrefix(a, "-d") && len(a) > 2 {
				if !parseDue(a[2:]) {
					return 2
				}
			} else {
				words = append(words, a)
			}
		}
		if len(words) == 0 {
			fmt.Fprintln(stderr, i18n.S.UsageEdit)
			return 2
		}
		return cliEdit(store, n, strings.Join(words, " "), due, setDue, stdout, stderr)
	case "clear-done":
		n := 0
		var keep []storepkg.Task
		for _, t := range store.Tasks {
			if t.Done {
				n++
			} else {
				keep = append(keep, t)
			}
		}
		store.Tasks = keep
		if err := store.Save(); err != nil {
			fmt.Fprintf(stderr, i18n.S.SaveFailedFmt+"\n", err)
			return 2
		}
		fmt.Fprintf(stdout, i18n.S.ClearedFmt+"\n", n)
		return 0
	default:
		fmt.Fprintf(stderr, i18n.S.UnknownCmdFmt+"\n\n%s", args[0], i18n.UsageText())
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

func cliList(store *storepkg.Store, mode int, out io.Writer) {
	if len(store.Tasks) == 0 {
		fmt.Fprintln(out, i18n.S.NoTasks)
		return
	}
	width := len(strconv.Itoa(len(store.Tasks)))
	vis := storepkg.VisibleTasks(store.Tasks, mode, "")
	if len(vis) == 0 {
		fmt.Fprintln(out, i18n.S.ListEmptyFilter)
		return
	}
	for _, it := range vis {
		t := it.Task
		mark := " "
		if t.Done {
			mark = "✓"
		}
		prio := storepkg.Priorities[t.Priority]
		line := fmt.Sprintf("%*d. [%s] %s %s%s", width, it.Index+1, mark, prio, t.Text, storepkg.DueSuffix(t.Due, t.Done, time.Now()))
		fmt.Fprintln(out, strings.TrimRight(line, " "))
	}
}

func cliAdd(store *storepkg.Store, text string, prio int, due string, out, stderr io.Writer) int {
	if prio < 0 {
		prio = 0
	}
	if prio > 3 {
		prio = 3
	}
	text = storepkg.SanitizeText(text)
	if strings.TrimSpace(text) == "" {
		fmt.Fprintln(stderr, i18n.S.UsageAdd)
		return 2
	}
	store.Tasks = append(store.Tasks, storepkg.Task{Text: text, Priority: prio, Created: storepkg.NowStr(), Due: due})
	if err := store.Save(); err != nil {
		fmt.Fprintf(stderr, i18n.S.SaveFailedFmt+"\n", err)
		return 2
	}
	fmt.Fprintf(out, i18n.S.AddedFmt+"\n", len(store.Tasks), text)
	return 0
}

func parseNums(args []string, stderr io.Writer) ([]int, bool) {
	if len(args) == 0 {
		fmt.Fprintln(stderr, i18n.S.NumRequired)
		return nil, false
	}
	var nums []int
	for _, a := range args {
		if a == "--" {
			continue
		}
		n, err := strconv.Atoi(a)
		if err != nil {
			fmt.Fprintf(stderr, i18n.S.InvalidNumFmt+"\n", a)
			return nil, false
		}
		nums = append(nums, n)
	}
	return nums, true
}

func checkNums(store *storepkg.Store, nums []int, stderr io.Writer) bool {
	if len(store.Tasks) == 0 {
		fmt.Fprintln(stderr, i18n.S.ErrNoTasks)
		return false
	}
	var bad []string
	for _, n := range nums {
		if n < 1 || n > len(store.Tasks) {
			bad = append(bad, strconv.Itoa(n))
		}
	}
	if len(bad) > 0 {
		fmt.Fprintf(stderr, i18n.S.InvalidRangeFmt+"\n",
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

func cliSetDone(store *storepkg.Store, nums []int, done bool, out, stderr io.Writer) int {
	nums = dedupe(nums)
	if !checkNums(store, nums, stderr) {
		return 2
	}
	for _, n := range nums {
		t := &store.Tasks[n-1]
		t.Done = done
		verb := i18n.S.ReopenedVerb
		if done {
			verb = i18n.S.DoneVerb
		}
		fmt.Fprintf(out, "%s [%d]: %s\n", verb, n, t.Text)
	}
	if err := store.Save(); err != nil {
		fmt.Fprintf(stderr, i18n.S.SaveFailedFmt+"\n", err)
		return 2
	}
	return 0
}

func cliRemove(store *storepkg.Store, nums []int, out, stderr io.Writer) int {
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
		fmt.Fprintf(out, i18n.S.DeletedFmt+"\n", n, t.Text)
	}
	if err := store.Save(); err != nil {
		fmt.Fprintf(stderr, i18n.S.SaveFailedFmt+"\n", err)
		return 2
	}
	return 0
}

func cliEdit(store *storepkg.Store, number int, text string, due string, setDue bool, out, stderr io.Writer) int {
	if strings.TrimSpace(text) == "" {
		fmt.Fprintln(stderr, i18n.S.UsageEdit)
		return 2
	}
	if !checkNums(store, []int{number}, stderr) {
		return 2
	}
	store.Tasks[number-1].Text = text
	if setDue {
		store.Tasks[number-1].Due = due
	}
	if err := store.Save(); err != nil {
		fmt.Fprintf(stderr, i18n.S.SaveFailedFmt+"\n", err)
		return 2
	}
	fmt.Fprintf(out, i18n.S.EditedFmt+"\n", number, text)
	return 0
}

package i18n

import (
	"strings"
	"unicode"
)

// Dil desteği: arayüzdeki tüm metinler buradan gelir (S).
// Varsayılan Türkçe; TODO_LANG=en|tr ortam değişkeni veya ayarlar menüsü değiştirir.

type Strings struct {
	Modes                   [8]string
	PriorityNames           [4]string
	FilterMsgs              [8]string
	Usage                   string
	NoTasks                 string
	ListEmptyFilter         string
	AddedFmt                string
	DoneVerb                string
	ReopenedVerb            string
	DeletedFmt              string
	EditedFmt               string
	ClearedFmt              string
	UnknownFilterFmt        string
	UnknownCmdFmt           string
	NumRequired             string
	InvalidNumFmt           string
	InvalidRangeFmt         string
	UsageAdd                string
	UsageEdit               string
	PriorityErr             string
	PriorityNeeded          string
	SaveFailedFmt           string
	ErrLockedFmt            string
	ErrNoTasks              string
	ErrFileEmpty            string
	ErrFilterConflict       string
	ErrExternalChange       string
	DueToday                string
	DueTomorrow             string
	CountdownTodayFmt       string
	CountdownTomorrowFmt    string
	CountdownDaysFmt        string
	CountdownOverdueDayFmt  string
	CountdownOverdueDaysFmt string
	DueWeek                 string
	DueNone                 string
	DueLabel                string
	DueCustom               string
	DueCustomPrompt         string
	DueCustomHint           string
	StatusLabel             string
	CreatedLabel            string
	Months                  [12]string
	Weekdays                [7]string
	CalendarTitle           string
	CalendarEmpty           string
	CalendarHint            string
	PALCalendar             string
	InvalidDueFmt           string

	// App mesajları
	MsgDone            string
	MsgReopened        string
	MsgDeletedFmt      string
	MsgDeletedRangeFmt string
	MsgUndo            string
	MsgNoUndo          string
	MsgEmptyTask       string
	MsgAdded           string
	MsgUpdated         string
	MsgPriorityFmt     string
	MsgSearchFmt       string
	MsgDeleteCancel    string

	// Dashboard
	DashSubtitle string
	DashStatsFmt string
	DashFoot     string
	DashOpen     string
	DashAdd      string
	DashPalette  string
	DashSearch   string
	DashWhichKey string
	DashHelp     string
	DashSettings string
	DashQuit     string

	// Editör / sidebar
	TasksTitle      string
	SectionFilter   string
	SectionProgress string
	SectionPriority string
	SectionStats    string
	PrioHigh        string
	PrioMedium      string
	PrioLow         string
	StatTotal       string
	StatActive      string
	StatDone        string
	SidebarFoot1    string
	SidebarFoot2    string
	SidebarShown    string
	SidebarHidden   string
	PALSidebar      string
	PALTrouble      string
	TroubleTitle    string
	TroubleOverdue  string
	TroubleHigh     string
	TroubleUndated  string
	TroubleEmpty    string
	TroubleHint     string
	NewHint         string
	EmptyNone       string
	EmptyFilter     string
	EmptyHintAdd    string
	EmptyHintTab    string
	CmdlineHint     string

	// Popup'lar
	InputNewTitle     string
	InputEditTitle    string
	InputHint         string
	SearchTitle       string
	ConfirmTitle      string
	ConfirmText       string
	ConfirmRangeFmt   string
	VisualSelectedFmt string
	ConfirmYes        string
	ConfirmNo         string
	HelpTitle         string
	HelpClose         string
	HelpLines         []string
	WK1Title          string
	WK1               []string
	WK2Title          string
	WK2               []string
	WK3Title          string
	WK3               []string
	PaletteTitle      string
	PaletteNoRes      string
	PaletteFoot       string
	ClassicCountsFmt  string
	ClassicEmpty      string
	ClassicFoot       string
	TooSmall          string

	// Palet öğeleri
	PALAdd       string
	PALEdit      string
	PALToggle    string
	PALDelete    string
	PALPriority  string
	PALSetDue    string
	PALFilterPre string
	PALTop       string
	PALBottom    string
	PALSearch    string
	PALHelp      string
	PALWhichKey  string
	PALSettings  string
	PALClear     string
	PALDashboard string
	PALQuit      string

	// Ayarlar
	SettingsTitle   string
	SettingLang     string
	SettingTheme    string
	SettingTerminal string
	TerminalAuto    string
	SettingClose    string
	SettingsHint    string
	ThemeNight      string
	ThemeDay        string
	SavedMsg        string
}

var trStrings = Strings{
	Modes:         [8]string{"Tümü", "Aktif", "Bitti", "Bugün", "Yarın", "Gecikmiş", "Seçili gün", "Takvim"},
	PriorityNames: [4]string{"yok", "düşük", "orta", "yüksek"},
	FilterMsgs:    [8]string{"Tüm görevler", "Sadece aktif", "Sadece bitenler", "Bugün yapılacaklar", "Yarın yapılacaklar", "Gecikmiş görevler", "Seçili günün görevleri", "Takvim görünümü"},
	Usage: `todo — Neovim tarzı terminal todo listesi

Kullanım:
  todo                          arayüzü aç
  todo add [-p 0-3] [--due TARİH] METİN...  görev ekle (p: 1 düşük · 2 orta · 3 yüksek)
  todo list [all|active|done|today|tomorrow|overdue]  görevleri listele
  todo done NO...               görevi/leri bitir
  todo undone NO...             bitmişi geri al
  todo edit NO [--due TARİH|none] METİN...  görevi düzenle
  todo rm NO...                 görevi/leri sil
  todo clear-done               bitmişlerin hepsini temizle
  todo --help                   bu yardım

Numaralar 'todo list' çıktısındaki sıradır.
Veri: ~/.local/share/todo-terminal/todos.json (TODO_FILE veya --file ile değişir)
`,
	NoTasks:                 "Görev yok. Eklemek için:  todo add \"ilk görev\"",
	ListEmptyFilter:         "Bu filtrede görev yok.",
	AddedFmt:                "Eklendi [%d]: %s",
	DoneVerb:                "Bitti",
	ReopenedVerb:            "Geri alındı",
	DeletedFmt:              "Silindi [%d]: %s",
	EditedFmt:               "Güncellendi [%d]: %s",
	ClearedFmt:              "%d bitmiş görev temizlendi.",
	UnknownFilterFmt:        "Bilinmeyen filtre: %s (all|active|done)",
	UnknownCmdFmt:           "Bilinmeyen komut: %s",
	NumRequired:             "Numara gerekli (bkz. todo list)",
	InvalidNumFmt:           "Geçersiz numara: %s",
	InvalidRangeFmt:         "Hata: geçersiz numara: %s (1-%d arası olmalı, bkz. `todo list`)",
	UsageAdd:                "Kullanım: todo add \"görev metni\"",
	UsageEdit:               "Kullanım: todo edit NO \"yeni metin\"",
	PriorityErr:             "Öncelik 0-3 arası olmalı: -p 1|2|3",
	PriorityNeeded:          "Öncelik gerekli: -p 1|2|3",
	SaveFailedFmt:           "Kaydedilemedi: %v",
	ErrLockedFmt:            "todo başka bir terminalde açık ve kilitli (%v). Önce onu kapat.",
	ErrNoTasks:              "Hiç görev yok; önce 'todo add ...' ile görev ekle.",
	ErrFileEmpty:            "Dosya yolu boş olamaz (--file=...).",
	ErrFilterConflict:       "Filtre birden çok kez verilemez: %s",
	ErrExternalChange:       "dosya başka bir program tarafından değiştirildi (veriler yeniden yüklendi)",
	SidebarShown:            "Sol panel gösteriliyor",
	SidebarHidden:           "Sol panel gizlendi (\\ ile aç)",
	PALSidebar:              "Sol paneli aç/kapat",
	PALTrouble:              "Sorun listesi (Trouble)",
	TroubleTitle:            "Sorun Listesi",
	TroubleOverdue:          "Gecikmiş görevler",
	TroubleHigh:             "Yüksek öncelikli",
	TroubleUndated:          "Tarihsiz görevler",
	TroubleEmpty:            "Sorun yok",
	TroubleHint:             "j/k gez · Enter göreve git · Esc kapat",
	DueToday:                "bugün",
	DueTomorrow:             "yarın",
	CountdownTodayFmt:       "En yakın son tarih: %s — bugün",
	CountdownTomorrowFmt:    "En yakın son tarih: %s — yarın",
	CountdownDaysFmt:        "En yakın son tarih: %s — %d gün kaldı",
	CountdownOverdueDayFmt:  "En yakın son tarih: %s — %d gün gecikti",
	CountdownOverdueDaysFmt: "En yakın son tarih: %s — %d gün gecikti",
	DueWeek:                 "Haftaya",
	DueNone:                 "Yok",
	DueLabel:                "Son tarih: ",
	DueCustom:               "Tarih yaz…",
	DueCustomPrompt:         "Tarih (2026-12-31): ",
	DueCustomHint:           "Enter: onayla · Esc: vazgeç",
	StatusLabel:             "Durum",
	CreatedLabel:            "Oluşturulma",
	Months:                  [12]string{"Ocak", "Şubat", "Mart", "Nisan", "Mayıs", "Haziran", "Temmuz", "Ağustos", "Eylül", "Ekim", "Kasım", "Aralık"},
	Weekdays:                [7]string{"Pt", "Sa", "Ça", "Pe", "Cu", "Ct", "Pz"},
	CalendarTitle:           "Takvim",
	CalendarEmpty:           "Bu güne görev yok",
	CalendarHint:            "←/→ gün · h/l ay · j/k hafta · Enter görevler · Esc kapat",
	PALCalendar:             "Takvimi aç",
	InvalidDueFmt:           "Geçersiz tarih: %s (today|tomorrow|YYYY-MM-DD olmalı)",

	MsgDone:            "Tamamlandı ✓",
	MsgReopened:        "Geri alındı",
	MsgDeletedFmt:      "Silindi: %s  (u = geri al)",
	MsgDeletedRangeFmt: "%d görev silindi",
	MsgUndo:            "Geri alındı (u)",
	MsgNoUndo:          "Geri alınacak işlem yok",
	MsgEmptyTask:       "Boş görev eklenmedi",
	MsgAdded:           "Eklendi",
	MsgUpdated:         "Güncellendi",
	MsgPriorityFmt:     "Öncelik: %s",
	MsgSearchFmt:       "Arama: /%s  (Esc ile temizle)",
	MsgDeleteCancel:    "Silme iptal edildi",

	DashSubtitle: "Neovim tarzı terminal görev yöneticisi",
	DashStatsFmt: "✓ %d aktif   ■ %d bitti   ● %d toplam",
	DashFoot:     "j/k ile seç · Enter aç · : palet · w tuşlar · q çıkış",
	DashOpen:     "Görevleri aç",
	DashAdd:      "Yeni görev ekle",
	DashPalette:  "Komut paleti",
	DashSearch:   "Ara",
	DashWhichKey: "Which-key kısayolları",
	DashHelp:     "Yardım",
	DashSettings: "Ayarlar",
	DashQuit:     "Çıkış",

	TasksTitle:      "Tasks",
	SectionFilter:   "FİLTRE",
	SectionProgress: "İLERLEME",
	SectionPriority: "ÖNCELİK",
	SectionStats:    "İSTATİSTİK",
	PrioHigh:        "yüksek",
	PrioMedium:      "orta",
	PrioLow:         "düşük",
	StatTotal:       "toplam",
	StatActive:      "aktif",
	StatDone:        "biten",
	SidebarFoot1:    ": palet · w tuşlar",
	SidebarFoot2:    "\\ panel · ? yardım",
	NewHint:         "+ yeni (i) ",
	EmptyNone:       "○  Henüz görev yok",
	EmptyFilter:     "∅  Bu filtrede görev yok",
	EmptyHintAdd:    "i / o ile ilk görevi ekle",
	EmptyHintTab:    "Tab ile filtreyi değiştir",
	CmdlineHint:     "j/k hareket · Space tamamla · i ekle · : palet · ? yardım",

	InputNewTitle:     "+ Yeni görev",
	InputEditTitle:    "✎ Görevi düzenle",
	InputHint:         "Enter kaydet · Esc iptal · Tab son tarih · Ctrl-U sil",
	SearchTitle:       "/ Ara",
	ConfirmTitle:      "⚠ Sil?",
	ConfirmText:       "Bu görev silinsin mi?",
	ConfirmRangeFmt:   "%d görev silinsin mi?",
	VisualSelectedFmt: "%d görev seçili",
	ConfirmYes:        "[y] Evet",
	ConfirmNo:         "[n] Hayır (Esc)",
	HelpTitle:         "? Kısayollar",
	HelpClose:         "Kapatmak için herhangi bir tuş",
	HelpLines: []string{
		"j / ↓ ,  k / ↑            aşağı / yukarı",
		"gg ,  G / $               en üst / en alt",
		"H  M  L                   üst / orta / alt",
		"Ctrl-D / Ctrl-U           yarım sayfa",
		"5j , 12k                  sayı ile tekrarla",
		"Space / x / l             tamamla / geri al",
		"i / o ,  O                altına / üstüne ekle",
		"e / Enter                 düzenle",
		"dd                        sil (onay popup'ı çıkar)",
		"u                         geri al",
		"p                         öncelik: yok ↓ * !",
		"J / K                     görevi aşağı / yukarı taşı",
		"Tab / h                   filtre değiştir",
		"/ , n / N , Esc           ara, sonraki/önceki, temizle",
		":  veya  Ctrl-P           komut paleti",
		"w                         which-key popup'ı",
		",                         ayarlar",
		"?                         bu yardım",
		"@bugün / @yarın / @2026-12-20   sona yaz: son tarih",
		"Tab (eklerken)              son tarih seçimi",
		"\\ sol paneli aç/kapat",
		"X                         sorun listesi (trouble)",
		"V                         görsel aralık seçimi",
		"q / Ctrl-C                çıkış",
	},
	WK1Title:         "Hareket",
	WK1:              []string{"j/k       aşağı/yukarı", "gg / G    baş/son", "H M L     üst/orta/alt", "5j , 12k  sayı ile"},
	WK2Title:         "Görev",
	WK2:              []string{"Space     tamamla", "i / o     ekle", "e         düzenle", "dd        sil…", "V         aralık seç"},
	WK3Title:         "Genel",
	WK3:              []string{":         palet", "w         bu ekran", ",         ayarlar", "X         sorun listesi", "?         yardım"},
	PaletteTitle:     ": Komutlar",
	PaletteNoRes:     "Sonuç yok",
	PaletteFoot:      "↑/↓ veya Ctrl-N/P · Enter çalıştır · Esc kapat",
	ClassicCountsFmt: " %d aktif · %d bitti ",
	ClassicEmpty:     "○  Henüz görev yok — i/o ile ekle",
	ClassicFoot:      "j/k · gg/G · Space ✓ · i ekle · : palet · ? yardım · q çıkış",
	TooSmall:         "Terminal çok küçük",

	PALAdd:       "Yeni görev ekle",
	PALEdit:      "Görevi düzenle",
	PALToggle:    "Tamamla / geri al",
	PALDelete:    "Görevi sil…",
	PALPriority:  "Önceliği değiştir",
	PALSetDue:    "Son tarih seç…",
	PALFilterPre: "Filtre: ",
	PALTop:       "En üste git",
	PALBottom:    "En alta git",
	PALSearch:    "Ara",
	PALHelp:      "Yardım",
	PALWhichKey:  "Which-key kısayolları",
	PALSettings:  "Ayarlar (dil / tema)",
	PALClear:     "Bitmişleri temizle",
	PALDashboard: "Başlangıç ekranı (dashboard)",
	PALQuit:      "Çıkış",

	SettingsTitle:   "Ayarlar",
	SettingLang:     "Dil",
	SettingTheme:    "Tema",
	SettingTerminal: "Terminal",
	TerminalAuto:    "Otomatik",
	SettingClose:    "Kapat",
	SettingsHint:    "Enter / ← / → değiştir · Esc kapat",
	ThemeNight:      "Tokyonight Night",
	ThemeDay:        "Tokyonight Day",
	SavedMsg:        "Ayarlar kaydedildi",
}

var enStrings = Strings{
	Modes:         [8]string{"All", "Active", "Done", "Today", "Tomorrow", "Overdue", "Selected day", "Calendar"},
	PriorityNames: [4]string{"none", "low", "medium", "high"},
	FilterMsgs:    [8]string{"All tasks", "Active only", "Completed only", "Today and overdue", "Due tomorrow", "Overdue only", "Selected day's tasks", "Calendar view"},
	Usage: `todo — Neovim-style terminal todo list

Usage:
  todo                          open the interface
  todo add [-p 0-3] [--due DATE] TEXT...  add task (p: 1 low · 2 medium · 3 high)
  todo list [all|active|done|today|tomorrow|overdue]  list tasks
  todo done NO...               mark task(s) done
  todo undone NO...             reopen task(s)
  todo edit NO [--due DATE|none] TEXT...  edit a task
  todo rm NO...                 delete task(s)
  todo clear-done               remove all completed tasks
  todo --help                   this help

Numbers refer to 'todo list' output order.
Data: ~/.local/share/todo-terminal/todos.json (override with TODO_FILE or --file)
`,
	NoTasks:                 "No tasks. Add one with:  todo add \"first task\"",
	ListEmptyFilter:         "No tasks in this filter.",
	AddedFmt:                "Added [%d]: %s",
	DoneVerb:                "Done",
	ReopenedVerb:            "Reopened",
	DeletedFmt:              "Deleted [%d]: %s",
	EditedFmt:               "Updated [%d]: %s",
	ClearedFmt:              "Cleared %d completed task(s).",
	UnknownFilterFmt:        "Unknown filter: %s (all|active|done)",
	UnknownCmdFmt:           "Unknown command: %s",
	NumRequired:             "Task number required (see todo list)",
	InvalidNumFmt:           "Invalid number: %s",
	InvalidRangeFmt:         "Error: invalid number: %s (must be 1-%d, see `todo list`)",
	UsageAdd:                "Usage: todo add \"task text\"",
	UsageEdit:               "Usage: todo edit NO \"new text\"",
	PriorityErr:             "Priority must be 0-3: -p 1|2|3",
	PriorityNeeded:          "Priority value required: -p 1|2|3",
	SaveFailedFmt:           "Could not save: %v",
	ErrLockedFmt:            "todo is locked by another terminal (%v). Close it first.",
	ErrNoTasks:              "No tasks yet; add one with 'todo add ...' first.",
	ErrFileEmpty:            "File path must not be empty (--file=...).",
	ErrFilterConflict:       "Filter specified multiple times: %s",
	ErrExternalChange:       "file was changed by another program (data reloaded)",
	SidebarShown:            "Sidebar shown",
	SidebarHidden:           "Sidebar hidden (\\ to open)",
	PALSidebar:              "Toggle sidebar",
	PALTrouble:              "Trouble list",
	TroubleTitle:            "Trouble List",
	TroubleOverdue:          "Overdue tasks",
	TroubleHigh:             "High priority",
	TroubleUndated:          "Undated tasks",
	TroubleEmpty:            "No problems",
	TroubleHint:             "j/k move · Enter jump · Esc close",
	DueToday:                "today",
	DueTomorrow:             "tomorrow",
	CountdownTodayFmt:       "Nearest due date: %s — today",
	CountdownTomorrowFmt:    "Nearest due date: %s — tomorrow",
	CountdownDaysFmt:        "Nearest due date: %s — %d days left",
	CountdownOverdueDayFmt:  "Nearest due date: %s — %d day overdue",
	CountdownOverdueDaysFmt: "Nearest due date: %s — %d days overdue",
	DueWeek:                 "In a week",
	DueNone:                 "None",
	DueLabel:                "Due: ",
	DueCustom:               "Custom date…",
	DueCustomPrompt:         "Date (2026-12-31): ",
	DueCustomHint:           "Enter: confirm · Esc: cancel",
	StatusLabel:             "Status",
	CreatedLabel:            "Created",
	Months:                  [12]string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"},
	Weekdays:                [7]string{"Mo", "Tu", "We", "Th", "Fr", "Sa", "Su"},
	CalendarTitle:           "Calendar",
	CalendarEmpty:           "No tasks this day",
	CalendarHint:            "←/→ day · h/l month · j/k week · Enter tasks · Esc close",
	PALCalendar:             "Open calendar",
	InvalidDueFmt:           "Invalid date: %s (today|tomorrow|YYYY-MM-DD expected)",

	MsgDone:            "Completed ✓",
	MsgReopened:        "Reopened",
	MsgDeletedFmt:      "Deleted: %s  (u = undo)",
	MsgDeletedRangeFmt: "%d tasks deleted",
	MsgUndo:            "Undone (u)",
	MsgNoUndo:          "Nothing to undo",
	MsgEmptyTask:       "Empty task not added",
	MsgAdded:           "Added",
	MsgUpdated:         "Updated",
	MsgPriorityFmt:     "Priority: %s",
	MsgSearchFmt:       "Search: /%s  (Esc to clear)",
	MsgDeleteCancel:    "Delete cancelled",

	DashSubtitle: "Neovim-style terminal task manager",
	DashStatsFmt: "✓ %d active   ■ %d done   ● %d total",
	DashFoot:     "j/k to select · Enter open · : palette · w which-key · q quit",
	DashOpen:     "Open tasks",
	DashAdd:      "Add new task",
	DashPalette:  "Command palette",
	DashSearch:   "Search",
	DashWhichKey: "Which-key shortcuts",
	DashHelp:     "Help",
	DashSettings: "Settings",
	DashQuit:     "Quit",

	TasksTitle:      "Tasks",
	SectionFilter:   "FILTER",
	SectionProgress: "PROGRESS",
	SectionPriority: "PRIORITY",
	SectionStats:    "STATS",
	PrioHigh:        "high",
	PrioMedium:      "medium",
	PrioLow:         "low",
	StatTotal:       "total",
	StatActive:      "active",
	StatDone:        "done",
	SidebarFoot1:    ": palette · w keys",
	SidebarFoot2:    "\\ panel · ? help",
	NewHint:         "+ new (i) ",
	EmptyNone:       "○  No tasks yet",
	EmptyFilter:     "∅  No tasks in this filter",
	EmptyHintAdd:    "press i / o to add your first task",
	EmptyHintTab:    "Tab to change filter",
	CmdlineHint:     "j/k move · Space done · i add · : palette · ? help",

	InputNewTitle:     "+ New task",
	InputEditTitle:    "✎ Edit task",
	InputHint:         "Enter save · Esc cancel · Tab due date · Ctrl-U clear",
	SearchTitle:       "/ Search",
	ConfirmTitle:      "⚠ Delete?",
	ConfirmText:       "Delete this task?",
	ConfirmRangeFmt:   "Delete %d tasks?",
	VisualSelectedFmt: "%d tasks selected",
	ConfirmYes:        "[y] Yes",
	ConfirmNo:         "[n] No (Esc)",
	HelpTitle:         "? Shortcuts",
	HelpClose:         "Press any key to close",
	HelpLines: []string{
		"j / ↓ ,  k / ↑            down / up",
		"gg ,  G / $               top / bottom",
		"H  M  L                   top / middle / bottom",
		"Ctrl-D / Ctrl-U           half page",
		"5j , 12k                  count prefix",
		"Space / x / l             toggle done",
		"i / o ,  O                add below / above",
		"e / Enter                 edit",
		"dd                        delete (confirm popup)",
		"u                         undo",
		"p                         priority: none ↓ * !",
		"J / K                     move task down / up",
		"Tab / h                   cycle filter",
		"/ , n / N , Esc           search, next/prev, clear",
		":  or  Ctrl-P             command palette",
		"w                         which-key popup",
		",                         settings",
		"?                         this help",
		"@today / @tomorrow / @2026-12-20  at end: due date",
		"Tab (while adding)          choose due date",
		"\\ toggle sidebar",
		"X                         trouble list",
		"V                         visual range selection",
		"q / Ctrl-C                quit",
	},
	WK1Title:         "Motion",
	WK1:              []string{"j/k       down/up", "gg / G    top/bottom", "H M L     top/mid/bottom", "5j , 12k  with count"},
	WK2Title:         "Task",
	WK2:              []string{"Space     toggle done", "i / o     add", "e         edit", "dd        delete…", "V         visual range"},
	WK3Title:         "General",
	WK3:              []string{":         palette", "w         this popup", ",         settings", "X         trouble list", "?         help"},
	PaletteTitle:     ": Commands",
	PaletteNoRes:     "No results",
	PaletteFoot:      "↑/↓ or Ctrl-N/P · Enter run · Esc close",
	ClassicCountsFmt: " %d active · %d done ",
	ClassicEmpty:     "○  No tasks yet — i/o to add",
	ClassicFoot:      "j/k · gg/G · Space ✓ · i add · : palette · ? help · q quit",
	TooSmall:         "Terminal too small",

	PALAdd:       "Add new task",
	PALEdit:      "Edit task",
	PALToggle:    "Toggle done",
	PALDelete:    "Delete task…",
	PALPriority:  "Cycle priority",
	PALSetDue:    "Set due date…",
	PALFilterPre: "Filter: ",
	PALTop:       "Go to top",
	PALBottom:    "Go to bottom",
	PALSearch:    "Search",
	PALHelp:      "Help",
	PALWhichKey:  "Which-key shortcuts",
	PALSettings:  "Settings (language / theme)",
	PALClear:     "Clear completed",
	PALDashboard: "Start screen (dashboard)",
	PALQuit:      "Quit",

	SettingsTitle:   "Settings",
	SettingLang:     "Language",
	SettingTheme:    "Theme",
	SettingTerminal: "Terminal",
	TerminalAuto:    "Auto",
	SettingClose:    "Close",
	SettingsHint:    "Enter / ← / → change · Esc close",
	ThemeNight:      "Tokyonight Night",
	ThemeDay:        "Tokyonight Day",
	SavedMsg:        "Settings saved",
}

// Aktif dil tablosu
var S = trStrings
var curLang = "tr"

func SetLang(code string) {
	if code == "en" {
		S = enStrings
		curLang = "en"
	} else {
		S = trStrings
		curLang = "tr"
	}
}

func LangCode() string { return curLang }

func UsageText() string { return S.Usage }

// Fold: dile duyarlı küçük harf çevirimi (aramalarda kullanılır).
// TR: I->ı, İ->i; EN: standart unicode küçük harf.
func Fold(s string) string {
	if curLang != "tr" {
		return strings.ToLower(s)
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch r {
		case 'I':
			b.WriteRune('ı')
		case 'İ':
			b.WriteRune('i')
		default:
			b.WriteRune(unicode.ToLower(r))
		}
	}
	return b.String()
}

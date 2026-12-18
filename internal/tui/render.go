package tui

import (
	"fmt"
	todoapp "github.com/akamusti/todo/internal/app"
	"github.com/akamusti/todo/internal/i18n"
	"github.com/akamusti/todo/internal/store"
	"github.com/akamusti/todo/internal/theme"
	"strings"
	"time"
	"unicode"
)

// --- Çizim yardımcıları ---

func repeat(s string, n int) string {
	if n <= 0 {
		return ""
	}
	return strings.Repeat(s, n)
}

// runeWidth: terminal hücresi genişliği (CJK/emoji 2, birleşik işaretler 0, diğerleri 1).
func runeWidth(r rune) int {
	if r == 0 || r < 0x20 || (r >= 0x7f && r < 0xa0) {
		return 0
	}
	if unicode.In(r, unicode.Mn, unicode.Me, unicode.Cf) {
		return 0
	}
	if isWideRune(r) {
		return 2
	}
	return 1
}

func isWideRune(r rune) bool {
	switch {
	case r >= 0x1100 && r <= 0x115F, // Hangul Jamo
		r >= 0x2E80 && r <= 0x303E,   // CJK Radicals, Kangxi
		r >= 0x3041 && r <= 0x33FF,   // Hiragana..CJK uyumluluk
		r >= 0x3400 && r <= 0x4DBF,   // Ext A
		r >= 0x4E00 && r <= 0x9FFF,   // Unified
		r >= 0xA000 && r <= 0xA4CF,   // Yi
		r >= 0xAC00 && r <= 0xD7A3,   // Hangul heceler
		r >= 0xF900 && r <= 0xFAFF,   // Uyumluluk ideografları
		r >= 0xFE30 && r <= 0xFE6F,   // CJK uyumluluk formları
		r >= 0xFF00 && r <= 0xFF60,   // Fullwidth
		r >= 0xFFE0 && r <= 0xFFE6,   // Fullwidth işaretler
		r >= 0x1F300 && r <= 0x1F64F, // Emoji: pictographs, emoticons
		r >= 0x1F900 && r <= 0x1F9FF, // Supplemental emoji
		r >= 0x1FA70 && r <= 0x1FAFF, // Extended-A semboller
		r >= 0x20000 && r <= 0x2FFFD, // Ext B+
		r >= 0x30000 && r <= 0x3FFFD: // Ext G+
		return true
	}
	return false
}

func dispLen(s string) int {
	w := 0
	for _, r := range s {
		w += runeWidth(r)
	}
	return w
}

func disp(s string, maxLen int) string {
	if maxLen <= 0 {
		return ""
	}
	var b strings.Builder
	w := 0
	for _, r := range s {
		rw := runeWidth(r)
		if w+rw > maxLen {
			break
		}
		b.WriteRune(r)
		w += rw
	}
	return b.String()
}
func padRight(s string, width int) string {
	n := width - dispLen(s)
	if n <= 0 {
		return disp(s, width)
	}
	return s + repeat(" ", n)
}

type canvas struct {
	b  strings.Builder
	w  int
	h  int
	bg string // sıradaki fg-only segmentlerin üstüne basılacak zemin (yoksa "")
}

func (c *canvas) put(y, x int, s string) {
	// Ekran dışı koordinatları yoksay: resize anında taşan satırlar
	// terminalde kaymaya/bozulmaya yol açmasın.
	if y < 0 || x < 0 || (c.w > 0 && x >= c.w) || (c.h > 0 && y >= c.h) {
		return
	}
	// Yalnızca foreground taşıyan segment, zemin rengini de taşımalı;
	// yoksa Reset sonrası terminal varsayılan zemini yamuk bloklar yapar.
	if c.bg != "" {
		if !strings.Contains(s, "[48") {
			s = c.bg + s
		}
		// Segment ortasındaki Reset zemini sıfırlar; hemen geri bas
		// (örn. " ! " + Reset + "yüksek" — ikincisi yamuk blok yapıyordu).
		s = strings.ReplaceAll(s, theme.Reset, theme.Reset+c.bg)
	}
	fmt.Fprintf(&c.b, "\033[%d;%dH", y+1, x+1)
	c.b.WriteString(s)
}

// pushBg geçerli zemini değiştirip eskisini döndürür (popBg ile geri yükle).
func (c *canvas) pushBg(bg string) string {
	prev := c.bg
	c.bg = bg
	return prev
}

func (c *canvas) popBg(prev string) { c.bg = prev }

func (c *canvas) fillRow(y int) {
	c.bg = theme.TH.BgDarkBg
	c.put(y, 0, theme.TH.BgDarkBg+repeat(" ", c.w)+theme.Reset)
}

// modeCounts: her filtre modundaki görev sayısı (Modes sırasına göre).
func modeCounts(app *todoapp.App) []int {
	out := make([]int, len(i18n.S.Modes))
	for m := range out {
		if m == 7 {
			for _, t := range app.Store.Tasks {
				if t.Due != "" {
					out[m]++
				}
			}
			continue
		}
		if m == 6 {
			if app.FilterDate != "" {
				for _, t := range app.Store.Tasks {
					if t.Due == app.FilterDate {
						out[m]++
					}
				}
			}
			continue
		}
		out[m] = len(store.VisibleTasks(app.Store.Tasks, m, ""))
	}
	return out
}

func dueCountsByDay(app *todoapp.App) map[string]int {
	m := map[string]int{}
	for _, t := range app.Store.Tasks {
		if !t.Done && t.Due != "" {
			m[t.Due]++
		}
	}
	return m
}

// drawMonthGrid: ay ızgarasını çizer (hafta başlığı + haftalar), kullanılan yüksekliği döndürür.
func drawMonthGrid(c *canvas, x, y, cellW int, first time.Time, selected *time.Time, app *todoapp.App) int {
	counts := dueCountsByDay(app)
	todayStr := time.Now().Format("2006-01-02")
	for d, label := range i18n.S.Weekdays {
		c.put(y, x+d*cellW, theme.TH.Muted+disp(padRight(label, cellW), cellW)+theme.Reset)
	}
	offset := (int(first.Weekday()) + 6) % 7
	days := first.AddDate(0, 1, -1).Day()
	rows := (offset + days + 6) / 7
	for cell := 0; cell < offset+days; cell++ {
		dayNum := cell - offset + 1
		if dayNum < 1 {
			continue
		}
		date := time.Date(first.Year(), first.Month(), dayNum, 0, 0, 0, 0, first.Location())
		ds := date.Format("2006-01-02")
		marker := " "
		if counts[ds] > 0 {
			marker = "•"
		}
		var cellText string
		if cellW <= 3 {
			cellText = fmt.Sprintf("%2d%s", dayNum, marker)
		} else {
			cellText = fmt.Sprintf(" %2d%s  ", dayNum, marker)
		}
		cx := x + (cell%7)*cellW
		cy := y + 1 + cell/7
		switch {
		case selected != nil && date.Equal(*selected):
			c.put(cy, cx, theme.TH.SelBg+theme.TH.Fg+theme.Bold+cellText+theme.Reset)
		case ds == todayStr:
			c.put(cy, cx, theme.TH.SelBg+theme.TH.Blue+theme.Bold+cellText+theme.Reset)
		case counts[ds] > 0 && ds < todayStr:
			c.put(cy, cx, theme.TH.Red+cellText+theme.Reset)
		case counts[ds] > 0:
			c.put(cy, cx, theme.TH.Cyan+cellText+theme.Reset)
		default:
			c.put(cy, cx, theme.TH.Fg+cellText+theme.Reset)
		}
	}
	return 1 + rows
}

// calendarGridOrigin: takvim ızgarasının sol-üst konumu (editör: ana pencere, klasik: tam ekran).
func calendarGridOrigin(app *todoapp.App, w, h int) (int, int) {
	if w < 72 || h < 18 {
		gx := (w - 42) / 2
		if gx < 1 {
			gx = 1
		}
		return gx, 3
	}
	mx := mainXFor(app)
	areaW := w - mx - 1
	gx := mx + (areaW-42)/2
	if gx < mx {
		gx = mx
	}
	return gx, 4
}

// drawCalendarInArea: Takvim sekmesinde ana pencerede ay ızgarası + seçili günün görevleri.
func drawCalendarInArea(c *canvas, app *todoapp.App, top, bottom int) {
	mx := mainXFor(app)
	areaW := c.w - mx - 1
	monthName := fmt.Sprintf("%s %d", i18n.S.Months[int(app.CalDate.Month())-1], app.CalDate.Year())
	c.put(top, mx+(areaW-dispLen(monthName))/2, theme.TH.Fg+theme.Bold+monthName+theme.Reset)
	gx, gy := calendarGridOrigin(app, c.w, bottom+2)
	first := time.Date(app.CalDate.Year(), app.CalDate.Month(), 1, 0, 0, 0, 0, app.CalDate.Location())
	sel := app.CalDate
	used := drawMonthGrid(c, gx, gy, 6, first, &sel, app)
	tasksY := gy + used + 1
	if tasksY >= bottom {
		return
	}
	c.put(tasksY, gx, theme.TH.Fg+theme.Bold+app.CalDate.Format("02.01.2006")+theme.Reset)
	ds := app.CalDate.Format("2006-01-02")
	yy := tasksY + 1
	shown := 0
	for _, t := range app.Store.Tasks {
		if t.Due != ds || yy >= bottom {
			continue
		}
		cb := "☐"
		if t.Done {
			cb = "☑"
		}
		line := cb + " " + t.Text
		if t.Done {
			c.put(yy, gx, theme.TH.Muted+theme.Strike+disp(line, c.w-gx-2)+theme.Reset)
		} else {
			c.put(yy, gx, theme.TH.Fg+disp(line, c.w-gx-2)+theme.Reset)
		}
		yy++
		shown++
	}
	if shown == 0 && yy < bottom {
		c.put(yy, gx, theme.TH.Muted+i18n.S.CalendarEmpty+theme.Reset)
	}
}

// drawCalendarView: tam ekran takvim (c tuşu) — ay ızgarası + seçili günün görevleri.
func drawCalendarView(c *canvas, app *todoapp.App, w, h int) {
	for yy := 0; yy < h-2; yy++ {
		c.fillRow(yy)
	}
	title := i18n.S.CalendarTitle
	c.put(0, (w-dispLen(title))/2, theme.TH.Cyan+theme.Bold+title+theme.Reset)
	monthName := fmt.Sprintf("%s %d", i18n.S.Months[int(app.CalDate.Month())-1], app.CalDate.Year())
	c.put(1, (w-dispLen(monthName))/2, theme.TH.Fg+theme.Bold+monthName+theme.Reset)
	gridW := 42
	gx := (w - gridW) / 2
	if gx < 1 {
		gx = 1
	}
	first := time.Date(app.CalDate.Year(), app.CalDate.Month(), 1, 0, 0, 0, 0, app.CalDate.Location())
	sel := app.CalDate
	used := drawMonthGrid(c, gx, 3, 6, first, &sel, app)
	tasksY := 3 + used + 1
	if tasksY < h-2 {
		c.put(tasksY, gx, theme.TH.Fg+theme.Bold+app.CalDate.Format("02.01.2006")+theme.Reset)
		ds := app.CalDate.Format("2006-01-02")
		yy := tasksY + 1
		shown := 0
		for _, t := range app.Store.Tasks {
			if t.Due != ds || yy >= h-2 {
				continue
			}
			cb := "☐"
			if t.Done {
				cb = "☑"
			}
			line := cb + " " + t.Text
			if t.Done {
				c.put(yy, gx, theme.TH.Muted+theme.Strike+disp(line, w-gx-2)+theme.Reset)
			} else {
				c.put(yy, gx, theme.TH.Fg+disp(line, w-gx-2)+theme.Reset)
			}
			yy++
			shown++
		}
		if shown == 0 && yy < h-2 {
			c.put(yy, gx, theme.TH.Muted+i18n.S.CalendarEmpty+theme.Reset)
		}
	}
}

func counts(app *todoapp.App) (total, active, done int) {
	total = len(app.Store.Tasks)
	for _, t := range app.Store.Tasks {
		if t.Done {
			done++
		}
	}
	return total, total - done, done
}

// render: dashboard / editör / küçük terminal ayrımı
func render(app *todoapp.App, w, h int) string {
	if w < 72 || h < 18 || (app.Dashboard && h < 24) {
		return renderClassic(app, w, h)
	}
	c := &canvas{w: w, h: h}
	app.TermHeight = h
	for y := 0; y < h; y++ {
		c.fillRow(y)
	}
	if app.Dashboard {
		drawDashboard(c, app, w, h)
	} else {
		drawEditor(c, app, w, h)
	}
	drawCmdline(c, app, w, h)
	drawStatusline(c, app, h-1, w, app.Visible())

	// Popup'lar en üstte
	if app.InputMode == "add" || app.InputMode == "edit" {
		drawInputFloat(c, app, w, h)
	} else if app.InputMode == "search" {
		drawSearchFloat(c, app, w, h)
	}
	if app.ConfirmDelete {
		drawConfirmFloat(c, app, w, h)
	}
	if app.ShowSettings {
		drawSettingsFloat(c, app, w, h)
	}
	if app.ShowTrouble {
		drawTroubleFloat(c, app, w, h)
	}
	if app.ShowWhichKey {
		drawWhichKey(c, w, h)
	}
	if app.PaletteOpen {
		drawPalette(c, app, w, h)
	}
	if app.ShowHelp {
		drawHelpFloat(c, w, h)
	}
	if app.MessageActive() && app.InputMode == "" && !app.PaletteOpen && !app.ConfirmDelete && !app.ShowHelp && !app.ShowWhichKey {
		drawToast(c, app, w, h)
	}
	return c.b.String()
}

// --- Editör görünümü: nvim açılmış gibi ---

const sideW = 27 // sidebar genişliği (ayraç dahil değil)

// mainXFor: ana pencerenin sol sütunu (panel gizliyken 1).
func mainXFor(app *todoapp.App) int {
	if app.ShowSidebar {
		return sideW + 1
	}
	return 1
}

func drawEditor(c *canvas, app *todoapp.App, w, h int) {
	vis := app.Visible()
	listTop := 2
	cmdY := h - 2
	page := cmdY - listTop
	if page < 1 {
		page = 1
	}
	app.ClampCursor()
	if app.Cursor < app.Offset {
		app.Offset = app.Cursor
	}
	if app.Cursor >= app.Offset+page {
		app.Offset = app.Cursor - page + 1
	}
	if app.Offset < 0 {
		app.Offset = 0
	}

	drawTabline(c, app, w)
	drawWinbar(c, app, w)
	if app.ShowSidebar {
		// Sidebar ayracı
		for y := 1; y < cmdY; y++ {
			c.put(y, sideW, theme.TH.Border+"│"+theme.Reset)
		}
		drawSidebar(c, app, cmdY)
	}
	if app.FilterMode == 7 {
		drawCalendarInArea(c, app, listTop, cmdY)
	} else {
		drawTaskList(c, app, w, listTop, cmdY, vis, page)
	}
}

func drawTabline(c *canvas, app *todoapp.App, w int) {
	cnt := modeCounts(app)
	icons := []string{"●", "○", "✓", "◉", "◐", "!", "◷", "▦"}
	x := 0
	for i, name := range i18n.S.Modes {
		label := fmt.Sprintf(" %s %s %d ×", icons[i], name, cnt[i])
		if i > 0 && x+dispLen(label)+2 > w {
			break // sığmayan sekmeler sidebar/paletten erişilir
		}
		if i == app.FilterMode {
			c.put(0, x, theme.TH.SelBg+theme.TH.Blue+theme.Bold+padRight(label, dispLen(label)+2)+theme.Reset)
		} else {
			c.put(0, x, theme.TH.BgDarkBg+theme.TH.Muted+padRight(label, dispLen(label)+2)+theme.Reset)
		}
		x += dispLen(label) + 2
	}
	// Sağ taraf: yeni buffer ipucu (sekmelerle çakışırsa çizme)
	hint := i18n.S.NewHint
	if x <= w-dispLen(hint)-2 {
		c.put(0, w-dispLen(hint)-1, theme.TH.Muted+hint+theme.Reset)
	}
}

func drawWinbar(c *canvas, app *todoapp.App, w int) {
	mx := mainXFor(app)
	if app.ShowSidebar {
		c.put(1, 1, theme.TH.Cyan+theme.Bold+i18n.S.TasksTitle+theme.Reset)
	}
	c.put(1, mx+1, theme.TH.Green+theme.Bold+"✓ "+i18n.S.TasksTitle+theme.Reset)
	file := "  todos.json"
	if app.Query != "" {
		file += "  /" + app.Query
	}
	c.put(1, mx+1+dispLen("✓ "+i18n.S.TasksTitle), theme.TH.Muted+disp(file, w-mx-12)+theme.Reset)
}

func drawSidebar(c *canvas, app *todoapp.App, cmdY int) {
	total, active, done := counts(app)
	cnt := modeCounts(app)
	icons := []string{"●", "○", "✓", "◉", "◐", "!", "◷", "▦"}
	row := 3
	section := func(s string) {
		c.put(row, 1, theme.TH.Muted+theme.Bold+s+theme.Reset)
		row++
	}
	section(i18n.S.SectionFilter)
	for i, name := range i18n.S.Modes {
		line := fmt.Sprintf(" %s %s", icons[i], name)
		cs := fmt.Sprintf("%d", cnt[i])
		full := padRight(line, sideW-1-dispLen(cs)) + cs
		if i == app.FilterMode {
			c.put(row, 0, theme.TH.BlueBg+theme.TH.Black+"●"+theme.Reset)
			c.put(row, 1, theme.TH.SelBg+theme.TH.Blue+theme.Bold+padRight(full, sideW-1)+theme.Reset)
		} else {
			c.put(row, 1, theme.TH.Fg+disp(full, sideW-1)+theme.Reset)
		}
		row++
	}
	// Küçük yükseklikte kompakt düzen: boşlukları ve öncelik lejantını atla,
	// ki İSTATİSTİK cmdline/statusline altına taşmasın.
	compact := cmdY < 22
	if !compact {
		row++
	}
	if cmdY >= 18 { // çok küçükte ilerlemeyi atla, istatistik sığsın
		section(i18n.S.SectionProgress)
		barMax := sideW - 8
		filled, pct := 0, 0
		if total > 0 {
			filled = barMax * done / total
			pct = 100 * done / total
		}
		c.put(row, 1, theme.TH.Green+repeat("▓", filled)+theme.TH.Border+repeat("░", barMax-filled)+theme.Reset+" "+theme.TH.Fg+fmt.Sprintf("%d%%", pct)+theme.Reset)
		row++
		if !compact {
			row++
			section(i18n.S.SectionPriority)
			c.put(row, 1, theme.TH.Red+theme.Bold+" ! "+theme.Reset+theme.TH.Fg+i18n.S.PrioHigh+theme.Reset)
			row++
			c.put(row, 1, theme.TH.Yellow+theme.Bold+" * "+theme.Reset+theme.TH.Fg+i18n.S.PrioMedium+theme.Reset)
			row++
			c.put(row, 1, theme.TH.Blue+theme.Bold+" ↓ "+theme.Reset+theme.TH.Fg+i18n.S.PrioLow+theme.Reset)
			row++
		}
	}
	section(i18n.S.SectionStats)
	c.put(row, 1, theme.TH.Muted+" "+i18n.S.StatTotal+"  "+theme.Reset+theme.TH.Fg+fmt.Sprintf("%d", total)+theme.Reset)
	row++
	c.put(row, 1, theme.TH.Muted+" "+i18n.S.StatActive+"   "+theme.Reset+theme.TH.Fg+fmt.Sprintf("%d", active)+theme.Reset)
	row++
	c.put(row, 1, theme.TH.Muted+" "+i18n.S.StatDone+"   "+theme.Reset+theme.TH.Fg+fmt.Sprintf("%d", done)+theme.Reset)
	row += 2
	if app.Query != "" {
		c.put(row, 1, theme.TH.Magenta+"/ "+disp(app.Query, sideW-4)+theme.Reset)
	}
	// Sidebar altı ipuçları
	footY := cmdY - 2
	if footY >= row && footY+1 < cmdY {
		c.put(footY, 1, theme.TH.Muted+i18n.S.SidebarFoot1+theme.Reset)
		c.put(footY+1, 1, theme.TH.Muted+i18n.S.SidebarFoot2+theme.Reset)
	}
}

func drawTaskList(c *canvas, app *todoapp.App, w, top, cmdY int, vis []store.VisibleItem, page int) {
	mainX := mainXFor(app)
	mainW := w - mainX
	if len(vis) == 0 {
		empty := i18n.S.EmptyNone
		hint := i18n.S.EmptyHintAdd
		if len(app.Store.Tasks) > 0 {
			empty = i18n.S.EmptyFilter
			hint = i18n.S.EmptyHintTab
		}
		cx := mainX + (mainW-dispLen(empty))/2
		c.put(top+2, cx, theme.TH.Muted+theme.Bold+empty+theme.Reset)
		cx2 := mainX + (mainW-dispLen(hint))/2
		c.put(top+3, cx2, theme.TH.Muted+hint+theme.Reset)
		// boş satırlara ~ işareti (nvim'deki boş satır dolgusu gibi)
		for y := top; y < cmdY; y++ {
			if y == top+2 || y == top+3 {
				continue
			}
			c.put(y, mainX+3, theme.TH.Border+"~"+theme.Reset)
		}
		return
	}
	for r := 0; r < page; r++ {
		pos := app.Offset + r
		if pos >= len(vis) {
			// sonrasındaki boş satırlar
			c.put(top+r, mainX+3, theme.TH.Border+"~"+theme.Reset)
			continue
		}
		t := vis[pos].Task
		y := top + r
		selected := pos == app.Cursor
		num := fmt.Sprintf("%3d ", pos+1)
		checkbox := "☐"
		if t.Done {
			checkbox = "☑"
		}
		prio := " "
		prioColor := theme.TH.Fg
		if t.Priority > 0 && t.Priority < 4 {
			prio = store.Priorities[t.Priority]
			switch t.Priority {
			case 3:
				prioColor = theme.TH.Red
			case 2:
				prioColor = theme.TH.Yellow
			case 1:
				prioColor = theme.TH.Blue
			}
		}
		suffix := store.DueSuffix(t.Due, t.Done, time.Now())
		inRange := false
		if app.Visual {
			lo, hi := app.VisualAnchor, app.Cursor
			if lo > hi {
				lo, hi = hi, lo
			}
			inRange = pos >= lo && pos <= hi
		}
		textW := mainW - 12 - dispLen(suffix)
		text := disp(t.Text, textW)
		sufColor := theme.TH.Muted
		if !t.Done && t.Due != "" {
			td := time.Now().Format("2006-01-02")
			tm := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
			switch {
			case t.Due < td:
				sufColor = theme.TH.Red
			case t.Due == td:
				sufColor = theme.TH.Yellow
			case t.Due == tm:
				sufColor = theme.TH.Cyan
			}
		}
		if selected {
			// LazyVim'deki gibi: solda parlak aksan çubuğu, satır genelinde seçim zemini.
			c.put(y, mainX, theme.TH.BlueBg+theme.TH.Black+"●"+theme.Reset)
			line := num + checkbox + " " + prio + " " + text + suffix
			c.put(y, mainX+1, theme.TH.SelBg+theme.TH.Fg+theme.Bold+padRight(line, mainW-1)+theme.Reset)
		} else if inRange {
			line := num + checkbox + " " + prio + " " + text + suffix
			c.put(y, mainX+1, theme.TH.SelBg+theme.TH.Fg+padRight(line, mainW-1)+theme.Reset)
		} else if t.Done {
			c.put(y, mainX+1, theme.TH.Muted+num+theme.Reset)
			c.put(y, mainX+5, theme.TH.Green+checkbox+" "+theme.Reset)
			c.put(y, mainX+7, prioColor+prio+" "+theme.Reset)
			c.put(y, mainX+9, theme.TH.Muted+theme.Strike+text+theme.Reset)
			if suffix != "" {
				c.put(y, mainX+9+dispLen(text), theme.TH.Muted+suffix+theme.Reset)
			}
		} else {
			c.put(y, mainX+1, theme.TH.Muted+num+theme.Reset)
			c.put(y, mainX+5, theme.TH.Blue+checkbox+" "+theme.Reset)
			style := ""
			if prioColor != theme.TH.Fg {
				style = prioColor + theme.Bold
			}
			c.put(y, mainX+7, style+prio+" "+theme.Reset)
			c.put(y, mainX+9, theme.TH.Fg+text+theme.Reset)
			if suffix != "" {
				c.put(y, mainX+9+dispLen(text), sufColor+suffix+theme.Reset)
			}
		}
	}
}

// --- Dashboard (LazyVim açılış ekranı) ---

var logoLines = []string{
	"████████╗ ██████╗ ██████╗  ██████╗ ",
	"╚══██╔══╝██╔══██╗██╔══██╗██╔═══╝ ",
	"   ██║   ██████╔╝██████╔╝██║      ",
	"   ██║   ██╔══██╗██╔══██╗██║      ",
	"   ██║   ██████╔╝██████╔╝╚██████╗ ",
	"   ╚═╝   ╚═════╝ ╚═════╝  ╚═════╝ ",
}

// dashboardLayout: içerik komut satırının (h-2) üstünde kalacak şekilde
// başlangıç satırı, boşluklar ve menü başlangıç satırını hesaplar.
func dashboardLayout(h int) (startY, gap, blank, menuY int) {
	nItems := len(todoapp.DashboardItems())
	gap, blank = 2, 1
	contentH := len(logoLines) + blank + nItems + 4*gap + 3
	if contentH > h-2 {
		gap, blank = 1, 1
		contentH = len(logoLines) + blank + nItems + 4*gap + 3
	}
	if contentH > h-2 {
		blank = 0
		contentH = len(logoLines) + blank + nItems + 4*gap + 3
	}
	startY = (h - 2 - contentH) / 2
	if startY < 0 {
		startY = 0
	}
	menuY = startY + len(logoLines) + blank + 1 + 3*gap
	return startY, gap, blank, menuY
}

// countdownLine: en yakın son tarih sayacı (önce gecikmişler, sonra yaklaşanlar).
func countdownLine(app *todoapp.App, w int) (string, string) {
	now := time.Now()
	todayUTC := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	type cand struct {
		idx  int
		date time.Time
		prio int
	}
	var best *cand
	consider := func(i int, t *store.Task, d time.Time) {
		if best == nil || d.Before(best.date) || (d.Equal(best.date) && t.Priority > best.prio) {
			c := cand{i, d, t.Priority}
			best = &c
		}
	}
	for pass := 0; pass < 2 && best == nil; pass++ {
		for i := range app.Store.Tasks {
			t := &app.Store.Tasks[i]
			if t.Done || t.Due == "" {
				continue
			}
			parsed, err := time.Parse("2006-01-02", t.Due)
			if err != nil {
				continue
			}
			du := time.Date(parsed.Year(), parsed.Month(), parsed.Day(), 0, 0, 0, 0, time.UTC)
			isOverdue := du.Before(todayUTC)
			if pass == 0 && !isOverdue {
				continue
			}
			if pass == 1 && isOverdue {
				continue
			}
			consider(i, t, du)
		}
	}
	if best == nil {
		return "", ""
	}
	t := &app.Store.Tasks[best.idx]
	days := int(best.date.Sub(todayUTC).Hours() / 24)
	maxText := w - 34
	if maxText < 8 {
		maxText = 8
	}
	text := disp(t.Text, maxText)
	switch {
	case days < 0:
		n := -days
		if n == 1 {
			return fmt.Sprintf(i18n.S.CountdownOverdueDayFmt, text), theme.TH.Red + theme.Bold
		}
		return fmt.Sprintf(i18n.S.CountdownOverdueDaysFmt, text, n), theme.TH.Red + theme.Bold
	case days == 0:
		return fmt.Sprintf(i18n.S.CountdownTodayFmt, text), theme.TH.Yellow + theme.Bold
	case days == 1:
		return fmt.Sprintf(i18n.S.CountdownTomorrowFmt, text), theme.TH.Cyan + theme.Bold
	default:
		return fmt.Sprintf(i18n.S.CountdownDaysFmt, text, days), theme.TH.Fg
	}
}

func drawDashboard(c *canvas, app *todoapp.App, w, h int) {
	total, active, done := counts(app)
	logoW := 36
	x := (w - logoW) / 2
	y, gap, blank, _ := dashboardLayout(h)
	// Logo: her satıra dönüşümlü mavi/cyan tonu (gradient hissi)
	grad := []string{theme.TH.Blue, theme.TH.Blue, theme.TH.Cyan, theme.TH.Cyan, theme.TH.Magenta, theme.TH.Magenta}
	for i, line := range logoLines {
		col := grad[i%len(grad)]
		c.put(y+i, x, col+theme.Bold+line+theme.Reset)
	}
	y += len(logoLines) + blank
	sub := i18n.S.DashSubtitle
	c.put(y, (w-dispLen(sub))/2, theme.TH.Muted+sub+theme.Reset)
	y += gap
	stats := fmt.Sprintf(i18n.S.DashStatsFmt, active, done, total)
	c.put(y, (w-dispLen(stats))/2, theme.TH.Fg+stats+theme.Reset)
	y++
	if line, style := countdownLine(app, w); line != "" {
		c.put(y, (w-dispLen(line))/2, style+line+theme.Reset)
	}
	y += gap
	// İlerleme çubuğu (merkezli)
	barMax := 36
	filled, pct := 0, 0
	if total > 0 {
		filled = barMax * done / total
		pct = 100 * done / total
	}
	bar := fmt.Sprintf("%s %d%%", repeat("▓", filled)+repeat("░", barMax-filled), pct)
	c.put(y, (w-dispLen(bar))/2, theme.TH.Green+bar+theme.Reset)
	y += gap
	// Menü
	items := todoapp.DashboardItems()
	menuW := 44
	mx := (w - menuW) / 2
	for i, it := range items {
		sel := i == app.DashIndex
		label := "  " + it.Label
		line := padRight(label, menuW-dispLen(it.Hint)-2) + it.Hint
		if sel {
			c.put(y+i, mx, theme.TH.SelBg+theme.TH.Blue+theme.Bold+padRight("› "+disp(line, menuW-1), menuW)+theme.Reset)
		} else {
			c.put(y+i, mx, theme.TH.Fg+"  "+disp(line, menuW-2)+theme.Reset)
		}
	}
	y += len(items) + gap
	foot := i18n.S.DashFoot
	c.put(y, (w-dispLen(foot))/2, theme.TH.Muted+foot+theme.Reset)
}

// --- Komut satırı + statusline ---

func drawCmdline(c *canvas, app *todoapp.App, w, h int) {
	y := h - 2
	text := ""
	if app.MessageActive() && app.InputMode == "" {
		text = app.Message
	} else if app.Count != "" || app.Pending != "" {
		text = app.Count + app.Pending
	} else if app.FilterMode == 7 {
		text = i18n.S.CalendarHint
	} else if app.Visual {
		text = fmt.Sprintf(i18n.S.VisualSelectedFmt, app.VisualRangeLen())
	} else if !app.Dashboard {
		text = i18n.S.CmdlineHint
	}
	if text != "" {
		c.put(y, 1, theme.TH.Fg+disp(text, w-10)+theme.Reset)
	}
	if mode := app.InputMode; mode != "" {
		// input popup içinde zaten yazılıyor; cmdline boş kalsın
	}
}

func drawStatusline(c *canvas, app *todoapp.App, y, w int, vis []store.VisibleItem) {
	c.put(y-1, 0, theme.TH.Border+repeat("─", w)+theme.Reset)
	mode, modeBg := "NORMAL", theme.TH.BlueBg
	if app.InputMode != "" {
		mode, modeBg = "INSERT", theme.TH.GreenBg
		if app.InputMode == "search" {
			mode, modeBg = "SEARCH", theme.TH.YellowBg
		}
	} else if app.PaletteOpen {
		mode, modeBg = "COMMAND", theme.TH.YellowBg
	}
	c.put(y, 0, modeBg+theme.TH.Black+theme.Bold+" "+mode+" "+theme.Reset)
	left := " ◈ todo "
	x := dispLen(" " + mode + " ")
	c.put(y, x, theme.TH.BgDarkBg+theme.TH.Fg+left+theme.Reset)
	x += dispLen(left)
	pct := 0
	if len(vis) > 0 {
		pct = 100 * (app.Cursor + 1) / len(vis)
	}
	right := fmt.Sprintf("%s  %d%%  Ln %d  %s  UTF-8 ", i18n.S.Modes[app.FilterMode], pct, app.Cursor+1, time.Now().Format("15:04"))
	rightW := dispLen(right)
	// Sol segmentler sağ segmente çarpmadan kırpılır.
	fileInfo := "todos.json"
	if app.Query != "" {
		fileInfo += "  /" + app.Query
	}
	avail := w - x - rightW - 3
	if avail < 0 {
		avail = 0
	}
	fileInfo = disp(fileInfo, avail)
	c.put(y, x, theme.TH.Muted+fileInfo+theme.Reset)
	x += dispLen(fileInfo) + 2
	if p := app.Count + app.Pending; p != "" && x+dispLen(p) < w-rightW-1 {
		c.put(y, x, theme.TH.Magenta+p+theme.Reset)
	}
	c.put(y, w-rightW-1, theme.TH.Muted+right+theme.Reset)
}

// renderClassic: küçük terminaller (tema renkleriyle sade düzen)
func renderClassic(app *todoapp.App, w, h int) string {
	c := &canvas{w: w, h: h}
	b := &c.b
	b.WriteString("\033[H\033[2J")
	if h < 8 || w < 24 {
		b.WriteString(theme.TH.Muted + i18n.S.TooSmall + theme.Reset)
		return b.String()
	}
	boxW := 80
	if w-2 < boxW {
		boxW = w - 2
	}
	boxX := (w - boxW) / 2
	boxY := 1
	boxH := h - 4
	if boxH < 5 {
		boxH = h - 2
	}
	innerW := boxW - 2
	put := func(y, x int, s string) {
		if y < 0 || y >= h || x < 0 || x >= w {
			return
		}
		fmt.Fprintf(b, "\033[%d;%dH", y+1, x+1)
		b.WriteString(s)
	}
	put(boxY, boxX, theme.TH.Border+"╭"+repeat("─", innerW)+"╮"+theme.Reset)
	for y := boxY + 1; y < boxY+boxH-1; y++ {
		put(y, boxX, theme.TH.Border+"│"+theme.Reset)
		put(y, boxX+boxW-1, theme.TH.Border+"│"+theme.Reset)
	}
	put(boxY+boxH-1, boxX, theme.TH.Border+"╰"+repeat("─", innerW)+"╯"+theme.Reset)
	total, active, done := counts(app)
	put(boxY+1, boxX+1, theme.TH.Blue+theme.Bold+" ◈ TODO"+theme.Reset)
	cs := fmt.Sprintf(i18n.S.ClassicCountsFmt, active, done)
	put(boxY+1, boxX+boxW-1-dispLen(cs), theme.TH.Muted+cs+theme.Reset)
	var tabs strings.Builder
	for i, name := range i18n.S.Modes {
		if i == app.FilterMode {
			tabs.WriteString(" [" + name + "] ")
		} else {
			tabs.WriteString("  " + name + "  ")
		}
	}
	// Küçük kutuda sekmeler+istatistik satırını atla, içerik öne gelsin.
	compact := boxH < 12
	if !compact {
		put(boxY+2, boxX+2, theme.TH.Muted+disp(tabs.String(), innerW-2)+theme.Reset)
	}
	listY0 := boxY + 4
	if compact {
		listY0 = boxY + 2
	}
	page := boxY + boxH - 3 - listY0
	if page < 1 {
		page = 1
	}
	app.TermHeight = h
	app.ClampCursor()
	if app.Cursor < app.Offset {
		app.Offset = app.Cursor
	}
	if app.Cursor >= app.Offset+page {
		app.Offset = app.Cursor - page + 1
	}
	vis := app.Visible()
	if app.Dashboard {
		// Küçük terminalde de dashboard menüsü görünür olsun
		// (Ctrl++ ile küçülen pencerede j/k görünmez menüyü kaydırmasın).
		// Sığmayan öğeler seçili öğeyi gösterecek pencerede kayar.
		menuY := listY0
		if !compact {
			put(listY0, boxX+3, theme.TH.Muted+fmt.Sprintf(i18n.S.DashStatsFmt, active, done, total)+theme.Reset)
			menuY = listY0 + 2
		}
		items := todoapp.DashboardItems()
		avail := (boxY + boxH - 2) - menuY
		if avail < 1 {
			avail = 1
		}
		if avail > len(items) {
			avail = len(items)
		}
		start := 0
		if app.DashIndex >= avail {
			start = app.DashIndex - avail + 1
		}
		if start+avail > len(items) {
			start = len(items) - avail
			if start < 0 {
				start = 0
			}
		}
		for vi := 0; vi < avail; vi++ {
			i := start + vi
			it := items[i]
			yy := menuY + vi
			if i == app.DashIndex {
				put(yy, boxX+1, theme.TH.SelBg+theme.TH.Fg+theme.Bold+padRight("› "+it.Label+"  "+it.Hint, innerW)+theme.Reset)
			} else {
				put(yy, boxX+3, theme.TH.Fg+disp(it.Label+"  "+it.Hint, innerW-2)+theme.Reset)
			}
		}
	} else if len(vis) == 0 {
		put(listY0+1, boxX+3, theme.TH.Muted+i18n.S.ClassicEmpty+theme.Reset)
	} else {
		for r := 0; r < page; r++ {
			pos := app.Offset + r
			if pos >= len(vis) {
				break
			}
			t := vis[pos].Task
			checkbox := "☐"
			if t.Done {
				checkbox = "☑"
			}
			prio := " "
			if t.Priority > 0 && t.Priority < 4 {
				prio = store.Priorities[t.Priority]
			}
			line := fmt.Sprintf(" %s %s %s%s", checkbox, prio, t.Text, store.DueSuffix(t.Due, t.Done, time.Now()))
			if pos == app.Cursor {
				put(listY0+r, boxX+1, theme.TH.SelBg+theme.TH.Fg+theme.Bold+padRight(line, innerW)+theme.Reset)
			} else if t.Done {
				put(listY0+r, boxX+1, theme.TH.Muted+theme.Strike+disp(line, innerW)+theme.Reset)
			} else {
				put(listY0+r, boxX+1, theme.TH.Fg+disp(line, innerW)+theme.Reset)
			}
		}
	}
	statusY := boxY + boxH - 2
	b.WriteString("\033[?25l")
	msg := ""
	if app.MessageActive() {
		msg = app.Message
	}
	put(statusY, boxX+2, theme.TH.Muted+disp(msg, innerW-6)+theme.Reset)
	put(boxY+boxH, boxX+1, theme.TH.Muted+disp(i18n.S.ClassicFoot, boxW)+theme.Reset)
	// Popup'lar her boyda çizilir (floatBox ekrana sığacak şekilde kısaltır);
	// aksi hâlde küçük terminalde basılan tuş görünmez popup'ı kapatırdı.
	if app.InputMode == "add" || app.InputMode == "edit" {
		drawInputFloat(c, app, w, h)
	} else if app.InputMode == "search" {
		drawSearchFloat(c, app, w, h)
	}
	if app.ConfirmDelete {
		drawConfirmFloat(c, app, w, h)
	}
	if app.ShowSettings {
		drawSettingsFloat(c, app, w, h)
	}
	if app.ShowTrouble {
		drawTroubleFloat(c, app, w, h)
	}
	if app.FilterMode == 7 {
		drawCalendarView(c, app, w, h)
	}
	if app.ShowWhichKey {
		drawWhichKey(c, w, h)
	}
	if app.PaletteOpen {
		drawPalette(c, app, w, h)
	}
	if app.ShowHelp {
		drawHelpFloat(c, w, h)
	}
	if app.MessageActive() && app.InputMode == "" && !app.PaletteOpen && !app.ConfirmDelete && !app.ShowHelp && !app.ShowWhichKey {
		drawToast(c, app, w, h)
	}
	return b.String()
}

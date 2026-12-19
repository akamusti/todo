package tui

import (
	"fmt"
	todoapp "github.com/akamusti/todo/internal/app"
	"github.com/akamusti/todo/internal/config"
	"github.com/akamusti/todo/internal/i18n"
	"github.com/akamusti/todo/internal/store"
	"github.com/akamusti/todo/internal/theme"
	"os"
	"strings"
	"time"
)

// inputWindow: imleç (pos) görünür kalacak şekilde metin penceresini kaydırır.
func inputWindow(text []rune, pos, avail int) (int, int) {
	if avail < 1 {
		return 0, 0
	}
	if pos < 0 {
		pos = 0
	}
	if pos > len(text) {
		pos = len(text)
	}
	start := 0
	if pos >= avail {
		start = pos - avail + 1
	}
	end := start + avail
	if end > len(text) {
		end = len(text)
	}
	if end == len(text) && start > 0 {
		start = end - avail
		if start < 0 {
			start = 0
		}
	}
	return start, end
}

func windowText(text []rune, pos, avail int) (string, int) {
	start, end := inputWindow(text, pos, avail)
	seg := text[start:end]
	cur := 0
	if pos > start && pos <= end {
		cur = dispLen(string(text[start:pos]))
	}
	return string(seg), cur
}

// --- Popup'lar (snacks tarzı yüzen pencereler) ---

func floatBox(c *canvas, w, h, fw, fh int, borderColor, title string) (ix, iy, iw, ih int) {
	if fw > w {
		fw = w
	}
	if fw < 4 {
		fw = 4
	}
	if fh > h {
		fh = h
	}
	if fh < 3 {
		fh = 3
	}
	x := (w - fw) / 2
	y := (h - fh) / 2
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	// Gölge (sağ-alt tarafa koyu blok)
	for yy := y; yy < y+fh && yy < h; yy++ {
		c.put(yy, x+1, theme.TH.BgDarkBg+repeat(" ", fw)+theme.Reset)
	}
	prevBg := c.pushBg(theme.TH.FloatBg)
	// Zemin
	for yy := y; yy < y+fh && yy < h; yy++ {
		c.put(yy, x, theme.TH.FloatBg+repeat(" ", fw)+theme.Reset)
	}
	bc := borderColor
	c.put(y, x, bc+"╭"+repeat("─", fw-2)+"╮"+theme.Reset)
	for yy := y + 1; yy < y+fh-1; yy++ {
		c.put(yy, x, bc+"│"+theme.Reset)
		c.put(yy, x+fw-1, bc+"│"+theme.Reset)
	}
	c.put(y+fh-1, x, bc+"╰"+repeat("─", fw-2)+"╯"+theme.Reset)
	if title != "" {
		c.put(y, x+2, bc+theme.Bold+" "+title+" "+theme.Reset)
	}
	c.popBg(prevBg)
	return x + 1, y + 1, fw - 2, fh - 2
}

func drawInputFloat(c *canvas, app *todoapp.App, w, h int) {
	prevBg := c.pushBg(theme.TH.FloatBg)
	defer c.popBg(prevBg)
	title := i18n.S.InputEditTitle
	if app.InputMode == "add" {
		title = i18n.S.InputNewTitle
	}
	fw := 62
	if w-8 < fw {
		fw = w - 8
	}
	ix, iy, iw, _ := floatBox(c, w, h, fw, 7, theme.TH.Blue, title)
	// Son tarih seçicisi (Tab ile değişir) — sözdizimi bilmeden de seçilebilir.
	if len(app.InputDueOptions) > 0 {
		x := ix + 1
		c.put(iy, x, theme.TH.Muted+theme.Bold+i18n.S.DueLabel+theme.Reset)
		x += dispLen(i18n.S.DueLabel)
		for i, o := range app.InputDueOptions {
			lbl := o.Label
			if o.Value == todoapp.DueCustomValue && app.InputDueValue != "" {
				lbl = app.InputDueValue
			}
			seg := " " + lbl + " "
			if x+dispLen(seg) > ix+iw-1 {
				break
			}
			if i == app.InputDueIdx {
				c.put(iy, x, theme.TH.SelBg+theme.TH.Fg+theme.Bold+seg+theme.Reset)
			} else {
				c.put(iy, x, theme.TH.Muted+seg+theme.Reset)
			}
			x += dispLen(seg)
		}
	}
	if app.InputDueCustom {
		prompt := i18n.S.DueCustomPrompt
		avail := iw - 4 - dispLen(prompt)
		if avail < 1 {
			avail = 1
		}
		seg, cur := windowText(app.InputText, app.InputPos, avail)
		c.put(iy+1, ix+1, theme.TH.Magenta+theme.Bold+prompt+theme.Reset)
		c.put(iy+1, ix+1+dispLen(prompt), theme.TH.Fg+seg+theme.Reset)
		if app.InputDueError != "" {
			c.put(iy+3, ix+1, theme.TH.Red+disp(app.InputDueError, iw-2)+theme.Reset)
		} else {
			c.put(iy+3, ix+1, theme.TH.Muted+i18n.S.DueCustomHint+theme.Reset)
		}
		c.b.WriteString(fmt.Sprintf("\033[%d;%dH", iy+2, ix+2+dispLen(prompt)+cur))
	} else {
		c.put(iy+1, ix+1, theme.TH.Blue+theme.Bold+"› "+theme.Reset)
		seg, cur := windowText(app.InputText, app.InputPos, iw-4)
		c.put(iy+1, ix+3, theme.TH.Fg+seg+theme.Reset)
		c.put(iy+3, ix+1, theme.TH.Muted+i18n.S.InputHint+theme.Reset)
		c.b.WriteString(fmt.Sprintf("\033[%d;%dH", iy+2, ix+4+cur))
	}
	c.b.WriteString("\033[?25h")
}

func drawSearchFloat(c *canvas, app *todoapp.App, w, h int) {
	prevBg := c.pushBg(theme.TH.FloatBg)
	defer c.popBg(prevBg)
	fw := 54
	if w-8 < fw {
		fw = w - 8
	}
	ix, iy, iw, _ := floatBox(c, w, h, fw, 5, theme.TH.Magenta, i18n.S.SearchTitle)
	c.put(iy+1, ix+1, theme.TH.Magenta+theme.Bold+"/ "+theme.Reset)
	seg, cur := windowText(app.InputText, app.InputPos, iw-4)
	c.put(iy+1, ix+3, theme.TH.Fg+seg+theme.Reset)
	c.b.WriteString(fmt.Sprintf("\033[%d;%dH", iy+2, ix+4+cur))
	c.b.WriteString("\033[?25h")
}

func drawConfirmFloat(c *canvas, app *todoapp.App, w, h int) {
	prevBg := c.pushBg(theme.TH.FloatBg)
	defer c.popBg(prevBg)
	fw := 46
	if w-8 < fw {
		fw = w - 8
	}
	ix, iy, iw, _ := floatBox(c, w, h, fw, 7, theme.TH.Red, i18n.S.ConfirmTitle)
	text := i18n.S.ConfirmText
	if app.PendingDeleteCount > 1 {
		text = fmt.Sprintf(i18n.S.ConfirmRangeFmt, app.PendingDeleteCount)
	} else if cur, ok := app.Current(); ok {
		text = disp(cur.Task.Text, iw-4)
	}
	c.put(iy+1, ix+1, theme.TH.Fg+text+theme.Reset)
	c.put(iy+3, ix+1, theme.TH.Green+theme.Bold+i18n.S.ConfirmYes+theme.Reset+"   "+theme.TH.Muted+i18n.S.ConfirmNo+theme.Reset)
}

func drawWhichKey(c *canvas, w, h int) {
	prevBg := c.pushBg(theme.TH.FloatBg)
	defer c.popBg(prevBg)
	fw := 68
	if w-8 < fw {
		fw = w - 8
	}
	ix, iy, iw, _ := floatBox(c, w, h, fw, 12, theme.TH.Magenta, "which-key")
	cols := [][2]string{
		{i18n.S.WK1Title, joinLines(i18n.S.WK1)},
		{i18n.S.WK2Title, joinLines(i18n.S.WK2)},
		{i18n.S.WK3Title, joinLines(i18n.S.WK3)},
	}
	colW := iw / 3
	for ci, col := range cols {
		x := ix + ci*colW + 1
		c.put(iy, x, theme.TH.Blue+theme.Bold+col[0]+theme.Reset)
		for li, line := range strings.Split(col[1], "\n") {
			c.put(iy+1+li, x, theme.TH.Fg+disp(line, colW-1)+theme.Reset)
		}
	}
	c.put(iy+7, ix+1, theme.TH.Muted+i18n.S.HelpClose+theme.Reset)
}

func wrapByWidth(s string, width int) []string {
	if width < 1 {
		return nil
	}
	var out []string
	var cur []rune
	w := 0
	for _, r := range s {
		rw := runeWidth(r)
		if w+rw > width && len(cur) > 0 {
			out = append(out, string(cur))
			cur, w = nil, 0
		}
		cur = append(cur, r)
		w += rw
	}
	if len(cur) > 0 {
		out = append(out, string(cur))
	}
	return out
}

func previewLines(app *todoapp.App, it todoapp.PaletteItem, width int) []string {
	if it.Kind == "task" {
		if it.TaskIdx < 0 || it.TaskIdx >= len(app.Store.Tasks) {
			return nil
		}
		t := &app.Store.Tasks[it.TaskIdx]
		cb := "☐"
		if t.Done {
			cb = "☑"
		}
		lines := wrapByWidth(cb+" "+t.Text, width)
		lines = append(lines, "")
		status := i18n.S.Modes[1]
		if t.Done {
			status = i18n.S.Modes[2]
		}
		pr := t.Priority
		if pr < 0 || pr > 3 {
			pr = 0
		}
		lines = append(lines, i18n.S.StatusLabel+": "+status)
		lines = append(lines, fmt.Sprintf(i18n.S.MsgPriorityFmt, i18n.S.PriorityNames[pr]))
		if t.Due != "" {
			lines = append(lines, i18n.S.DueLabel+t.Due+store.DueSuffix(t.Due, t.Done, time.Now()))
		}
		if t.Created != "" {
			lines = append(lines, i18n.S.CreatedLabel+": "+t.Created)
		}
		return lines
	}
	lines := []string{it.Title}
	if it.Hint != "" {
		lines = append(lines, it.Hint)
	}
	return lines
}

func drawPalette(c *canvas, app *todoapp.App, w, h int) {
	prevBg := c.pushBg(theme.TH.FloatBg)
	defer c.popBg(prevBg)
	fw := 78
	if w-8 < fw {
		fw = w - 8
	}
	items := app.PaletteItems()
	maxShow := 9
	if h < 17 {
		maxShow = h - 6
		if maxShow < 3 {
			maxShow = 3
		}
	}
	fh := 4 + maxShow + 1
	ix, iy, iw, _ := floatBox(c, w, h, fw, fh, theme.TH.Yellow, i18n.S.PaletteTitle)
	listW := iw - 2
	preview := false
	if iw >= 58 {
		listW = 42
		preview = true
	}
	listX := ix + 1
	c.put(iy, listX, theme.TH.Yellow+theme.Bold+"> "+theme.Reset)
	seg, cur := windowText(app.PaletteQuery, len(app.PaletteQuery), listW-4)
	c.put(iy, listX+2, theme.TH.Fg+seg+theme.Reset)
	c.put(iy+1, ix+1, theme.TH.Border+repeat("─", iw-2)+theme.Reset)
	start := 0
	if app.PaletteIndex >= maxShow {
		start = app.PaletteIndex - maxShow + 1
	}
	for i := 0; i < maxShow; i++ {
		idx := start + i
		if idx >= len(items) {
			break
		}
		it := items[idx]
		yy := iy + 2 + i
		hintW := dispLen(it.Hint)
		titleMax := listW - 3 - hintW
		if titleMax < 1 {
			titleMax = 1
		}
		title := disp(it.Title, titleMax)
		if idx == app.PaletteIndex {
			c.put(yy, listX, theme.TH.SelBg+theme.TH.Fg+theme.Bold+padRight("› "+title, listW-hintW)+theme.Reset)
			if it.Hint != "" {
				c.put(yy, listX+listW-hintW, theme.TH.SelBg+theme.TH.Cyan+it.Hint+theme.Reset)
			}
		} else {
			c.put(yy, listX, theme.TH.Fg+"  "+title+theme.Reset)
			if it.Hint != "" {
				c.put(yy, listX+listW-hintW, theme.TH.Muted+it.Hint+theme.Reset)
			}
		}
	}
	if len(items) == 0 {
		c.put(iy+2, listX, theme.TH.Muted+i18n.S.PaletteNoRes+theme.Reset)
	}
	c.put(iy+2+maxShow, listX, theme.TH.Muted+disp(i18n.S.PaletteFoot, listW)+theme.Reset)
	if preview && app.PaletteIndex >= 0 && app.PaletteIndex < len(items) {
		dividerX := listX + listW + 1
		previewX := dividerX + 2
		previewW := (ix + iw) - previewX - 1
		if previewW > 0 {
			for yy := iy; yy <= iy+2+maxShow; yy++ {
				c.put(yy, dividerX, theme.TH.Border+"│"+theme.Reset)
			}
			lines := previewLines(app, items[app.PaletteIndex], previewW)
			for li, ln := range lines {
				yy := iy + li
				if yy > iy+maxShow+1 {
					break
				}
				style := theme.TH.Muted
				if li == 0 {
					style = theme.TH.Fg + theme.Bold
				}
				c.put(yy, previewX, style+disp(ln, previewW)+theme.Reset)
			}
		}
	}
	c.b.WriteString(fmt.Sprintf("\033[%d;%dH", iy+1, ix+4+cur))
	c.b.WriteString("\033[?25h")
}

func drawHelpFloat(c *canvas, w, h int) {
	prevBg := c.pushBg(theme.TH.FloatBg)
	defer c.popBg(prevBg)
	fw := 62
	if w-8 < fw {
		fw = w - 8
	}
	lines := i18n.S.HelpLines
	twoCol := false
	fh := len(lines) + 5
	if fh > h-2 {
		// Sığmıyor: iki sütuna böl (son satırlar sessizce kesilmesin).
		twoCol = true
		fh = (len(lines)+1)/2 + 5
	}
	if fh > h-2 {
		fh = h - 2
	}
	ix, iy, iw, _ := floatBox(c, w, h, fw, fh, theme.TH.Blue, i18n.S.HelpTitle)
	if twoCol {
		colW := (iw - 4) / 2
		half := (len(lines) + 1) / 2
		for i, line := range lines {
			col, row := 0, i
			if i >= half {
				col, row = 1, i-half
			}
			y := iy + row
			if y >= iy+fh-3 {
				break
			}
			c.put(y, ix+2+col*(colW+2), theme.TH.Fg+disp(line, colW)+theme.Reset)
		}
	} else {
		y := iy
		for _, line := range lines {
			if y >= iy+fh-3 {
				break
			}
			c.put(y, ix+2, theme.TH.Fg+disp(line, fw-6)+theme.Reset)
			y++
		}
	}
	c.put(iy+fh-3, ix+2, theme.TH.Muted+i18n.S.HelpClose+theme.Reset)
}

func drawToast(c *canvas, app *todoapp.App, w, h int) {
	msg := disp(app.Message, w-10)
	tw := dispLen(msg) + 6
	if tw < 14 {
		tw = 14
	}
	if tw > w-4 {
		tw = w - 4
	}
	x := w - tw - 1
	y := h - 6
	if y < 0 {
		y = 0
	}
	bc := theme.TH.Green
	c.put(y, x, bc+"╭"+repeat("─", tw-2)+"╮"+theme.Reset)
	c.put(y+1, x, bc+"│"+theme.Reset)
	c.put(y+1, x+1, theme.TH.Green+"✓ "+msg+theme.Reset)
	c.put(y+1, x+tw-1, bc+"│"+theme.Reset)
	c.put(y+2, x, bc+"╰"+repeat("─", tw-2)+"╯"+theme.Reset)
}

func joinLines(lines []string) string { return strings.Join(lines, "\n") }

func drawSettingsFloat(c *canvas, app *todoapp.App, w, h int) {
	prevBg := c.pushBg(theme.TH.FloatBg)
	defer c.popBg(prevBg)
	fw := 52
	if w-8 < fw {
		fw = w - 8
	}
	ix, iy, iw, _ := floatBox(c, w, h, fw, 9, theme.TH.Blue, i18n.S.SettingsTitle)
	langName := "Türkçe"
	if i18n.LangCode() == "en" {
		langName = "English"
	}
	themeName := i18n.S.ThemeNight
	if config.Current.Theme == "day" {
		themeName = i18n.S.ThemeDay
	}
	if os.Getenv("NO_COLOR") != "" {
		themeName += " (NO_COLOR)" // renkler kapalıyken tema değişimi görünmez; açıkça belirt
	}
	termLabel := i18n.S.TerminalAuto
	if config.Current.Terminal != "" {
		termLabel = config.Current.Terminal
	}
	rows := [][2]string{
		{i18n.S.SettingLang, langName},
		{i18n.S.SettingTheme, themeName},
		{i18n.S.SettingTerminal, termLabel},
		{i18n.S.SettingClose, ""},
	}
	for i, r := range rows {
		yy := iy + 1 + i
		label := "  " + r[0]
		val := r[1]
		if i == app.SettingsIndex {
			line := padRight("› "+r[0], iw-dispLen(val)-4) + val
			c.put(yy, ix+1, theme.TH.SelBg+theme.TH.Fg+theme.Bold+padRight(line, iw-2)+theme.Reset)
		} else {
			c.put(yy, ix+1, theme.TH.Fg+label+theme.Reset)
			if val != "" {
				c.put(yy, ix+iw-2-dispLen(val), theme.TH.Cyan+val+theme.Reset)
			}
		}
	}
	c.put(iy+5, ix+1, theme.TH.Muted+i18n.S.SettingsHint+theme.Reset)
}

func drawTroubleFloat(c *canvas, app *todoapp.App, w, h int) {
	prevBg := c.pushBg(theme.TH.FloatBg)
	defer c.popBg(prevBg)
	fw := 64
	if w-8 < fw {
		fw = w - 8
	}
	type trow struct {
		text  string
		flat  int // -1 = grup başlığı
		group bool
	}
	var rows []trow
	flat := 0
	for _, g := range app.TroubleGroups() {
		if len(g.Items) == 0 {
			continue
		}
		rows = append(rows, trow{text: g.Label, flat: -1, group: true})
		for _, it := range g.Items {
			prio := " "
			if it.Task.Priority > 0 && it.Task.Priority < 4 {
				prio = store.Priorities[it.Task.Priority]
			}
			line := "☐ " + prio + " " + it.Task.Text + store.DueSuffix(it.Task.Due, it.Task.Done, time.Now())
			rows = append(rows, trow{text: line, flat: flat})
			flat++
		}
	}
	fh := len(rows) + 5
	if len(rows) == 0 {
		fh = 6
	}
	ix, iy, iw, ih := floatBox(c, w, h, fw, fh, theme.TH.Red, i18n.S.TroubleTitle)
	avail := ih - 1 // son iç satır ipucuna ayrılır
	if avail < 1 {
		avail = 1
	}
	if len(rows) == 0 {
		c.put(iy+1, ix+2, theme.TH.Muted+i18n.S.TroubleEmpty+theme.Reset)
	} else {
		selRow := 0
		for i, r := range rows {
			if r.flat == app.TroubleIndex {
				selRow = i
			}
		}
		start := 0
		if selRow >= avail {
			start = selRow - avail + 1
		}
		if start+avail > len(rows) {
			start = len(rows) - avail
			if start < 0 {
				start = 0
			}
		}
		for vi := 0; vi < avail && start+vi < len(rows); vi++ {
			r := rows[start+vi]
			yy := iy + vi
			if r.group {
				c.put(yy, ix+1, theme.TH.Red+theme.Bold+r.text+theme.Reset)
			} else if r.flat == app.TroubleIndex {
				c.put(yy, ix+1, theme.TH.SelBg+theme.TH.Fg+theme.Bold+padRight("› "+disp(r.text, iw-4), iw-1)+theme.Reset)
			} else {
				c.put(yy, ix+3, theme.TH.Fg+disp(r.text, iw-4)+theme.Reset)
			}
		}
	}
	c.put(iy+ih-1, ix+1, theme.TH.Muted+i18n.S.TroubleHint+theme.Reset)
}

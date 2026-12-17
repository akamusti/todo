package theme

import (
	"os"
	"strings"
)

// LazyVim varsayılan teması Tokyonight Night'tan renkler.
// Terminal truecolor destekliyorsa 24-bit renk, yoksa 256-renk yaklaşık değerler kullanılır.

type Theme struct {
	BgDark  string // editör arka planı (en koyu)
	Bg      string // panel arka planı
	BgFloat string // popup arka planı
	Tab     string // aktif sekme / imleç satırı arka planı
	Border  string // çerçeve rengi
	Fg      string
	Muted   string
	Blue    string
	Cyan    string
	Green   string
	Yellow  string
	Red     string
	Magenta string
	// arka plan olarak kullanılacaklar
	BgDarkBg string
	TabBg    string
	SelBg    string // seçili satır/öğe zemini (LazyVim cursorline/selection)
	FloatBg  string
	BlueBg   string
	GreenBg  string
	YellowBg string
	RedBg    string
	Black    string // renkli blokların üstünde okunaklı koyu yazı
}

func rgbEsc(code string, r, g, b uint8) string {
	return "\033[" + code + ";2;" + itoa(int(r)) + ";" + itoa(int(g)) + ";" + itoa(int(b)) + "m"
}
func c256Esc(code string, n int) string { return "\033[" + code + ";5;" + itoa(n) + "m" }
func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	neg := i < 0
	if neg {
		i = -i
	}
	var buf [8]byte
	pos := len(buf)
	for i > 0 {
		pos--
		buf[pos] = byte('0' + i%10)
		i /= 10
	}
	if neg {
		pos--
		buf[pos] = '-'
	}
	return string(buf[pos:])
}

func truecolorTheme() Theme {
	f := func(r, g, b uint8) string { return rgbEsc("38", r, g, b) }
	bg := func(r, g, b uint8) string { return rgbEsc("48", r, g, b) }
	return Theme{
		BgDark: f(0x16, 0x16, 0x1e), Bg: f(0x1a, 0x1b, 0x26), BgFloat: f(0x1f, 0x23, 0x35),
		Tab: f(0x29, 0x2e, 0x42), Border: f(0x3b, 0x42, 0x61),
		Fg: f(0xc0, 0xca, 0xf5), Muted: f(0x56, 0x5f, 0x89),
		Blue: f(0x7a, 0xa2, 0xf7), Cyan: f(0x7d, 0xcf, 0xff), Green: f(0x9e, 0xce, 0x6a),
		Yellow: f(0xe0, 0xaf, 0x68), Red: f(0xf7, 0x76, 0x8e), Magenta: f(0xbb, 0x9a, 0xf7),
		BgDarkBg: bg(0x16, 0x16, 0x1e), TabBg: bg(0x29, 0x2e, 0x42), FloatBg: bg(0x1f, 0x23, 0x35),
		BlueBg: bg(0x7a, 0xa2, 0xf7), GreenBg: bg(0x9e, 0xce, 0x6a), YellowBg: bg(0xe0, 0xaf, 0x68),
		RedBg: bg(0xf7, 0x76, 0x8e), Black: f(0x11, 0x11, 0x1b), SelBg: bg(0x36, 0x4a, 0x7a),
	}
}

func color256Theme() Theme {
	type c struct {
		fg int
		bg int
	}
	m := map[string]c{
		"bgdark": {234, 234}, "bg": {235, 235}, "float": {236, 236}, "tab": {238, 238},
		"border": {60, 60}, "fg": {189, 189}, "muted": {59, 59},
		"blue": {111, 111}, "cyan": {117, 117}, "green": {149, 149},
		"yellow": {179, 179}, "red": {204, 204}, "magenta": {139, 139}, "sel": {61, 61},
	}
	get := func(k string) (string, string) { return c256Esc("38", m[k].fg), c256Esc("48", m[k].bg) }
	fd, bd := get("bgdark")
	_, bf := get("float")
	_, bt := get("tab")
	fb, bb2 := get("border")
	ff, _ := get("fg")
	fm, _ := get("muted")
	fblue, bblue := get("blue")
	fcyan, _ := get("cyan")
	fgreen, bgreen := get("green")
	fyellow, byellow := get("yellow")
	fred, bred := get("red")
	fmagenta, _ := get("magenta")
	_ = bb2
	return Theme{
		BgDark: fd, Bg: ff[:0] + c256Esc("38", m["bg"].fg), BgFloat: c256Esc("38", m["float"].fg),
		Tab: c256Esc("38", m["tab"].fg), Border: fb,
		Fg: ff, Muted: fm, Blue: fblue, Cyan: fcyan, Green: fgreen,
		Yellow: fyellow, Red: fred, Magenta: fmagenta,
		BgDarkBg: bd, TabBg: bt, FloatBg: bf,
		BlueBg: bblue, GreenBg: bgreen, YellowBg: byellow, RedBg: bred, SelBg: c256Esc("48", 61),
		Black: c256Esc("38", 234),
	}
}

var TH Theme

var themeTruecolor bool

func applyNoColor() {
	if os.Getenv("NO_COLOR") != "" {
		TH = Theme{Fg: "\033[37m", Muted: "\033[90m", Border: "\033[90m", Black: "\033[30m"}
	}
}

func SetTheme(name string) {
	if name == "day" {
		if themeTruecolor {
			TH = dayTruecolorTheme()
		} else {
			TH = day256Theme()
		}
	} else if themeTruecolor {
		TH = truecolorTheme()
	} else {
		TH = color256Theme()
	}
	applyNoColor()
}

func init() {
	ct := strings.ToLower(os.Getenv("COLORTERM"))
	term := strings.ToLower(os.Getenv("TERM"))
	themeTruecolor = ct == "truecolor" || ct == "24bit" || strings.Contains(term, "kitty") ||
		strings.Contains(term, "ghostty") || strings.Contains(term, "wezterm")
	SetTheme("night")
}

func dayTruecolorTheme() Theme {
	f := func(r, g, b uint8) string { return rgbEsc("38", r, g, b) }
	bg := func(r, g, b uint8) string { return rgbEsc("48", r, g, b) }
	return Theme{
		BgDark: f(0xd6, 0xd8, 0xdf), Bg: f(0xe1, 0xe2, 0xe7), BgFloat: f(0xee, 0xef, 0xf4),
		Tab: f(0xc9, 0xce, 0xde), Border: f(0xa1, 0xa6, 0xbb),
		Fg: f(0x34, 0x3b, 0x58), Muted: f(0x79, 0x83, 0xa8),
		Blue: f(0x2e, 0x7d, 0xe9), Cyan: f(0x00, 0x71, 0x97), Green: f(0x58, 0x75, 0x39),
		Yellow: f(0x8c, 0x6c, 0x3e), Red: f(0xd0, 0x2e, 0x5e), Magenta: f(0x98, 0x54, 0xf1),
		BgDarkBg: bg(0xd6, 0xd8, 0xdf), TabBg: bg(0xc9, 0xce, 0xde), FloatBg: bg(0xee, 0xef, 0xf4),
		BlueBg: bg(0x2e, 0x7d, 0xe9), GreenBg: bg(0x58, 0x75, 0x39), YellowBg: bg(0xe0, 0xaf, 0x68),
		RedBg: bg(0xd0, 0x2e, 0x5e), Black: f(0xff, 0xff, 0xff), SelBg: bg(0xb9, 0xc6, 0xe8),
	}
}

func day256Theme() Theme {
	f := func(n int) string { return c256Esc("38", n) }
	b := func(n int) string { return c256Esc("48", n) }
	return Theme{
		BgDark: f(253), Bg: f(255), BgFloat: f(231), Tab: f(145),
		Border: f(247), Fg: f(238), Muted: f(103),
		Blue: f(33), Cyan: f(31), Green: f(64), Yellow: f(137), Red: f(161), Magenta: f(97),
		BgDarkBg: b(253), TabBg: b(145), FloatBg: b(231),
		BlueBg: b(33), GreenBg: b(64), YellowBg: b(179), RedBg: b(161), Black: f(231), SelBg: b(147),
	}
}

// Kısa stiller
const (
	Reset  = "\033[0m"
	Bold   = "\033[1m"
	Dim    = "\033[2m"
	Strike = "\033[9m"
)

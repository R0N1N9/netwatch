// Package banner prints NetWatch's startup banner: the favicon traced as
// terminal art (two pixel rows per text row), the wordmark, and a line or two
// about this run. It goes to stderr only when stderr is an interactive
// terminal, so it never lands in a pipe, a log file or machine output.
// NO_COLOR or TERM=dumb give the same art in plain text. Turn it off with
// NETWATCH_NO_BANNER=1 or RONINSEC_NO_BANNER=1. It follows the same rules as
// the banners in the RoninSec Python tools.
package banner

import (
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
)

const (
	Name    = "NetWatch"
	Kanji   = "網番"
	Reading = "あみばん"
	Tagline = "network and spatial sensing"
)

var inks = map[byte]string{
	'a': "#ff5449",
	'b': "#5ef6ff",
	'c': "#1dffa1",
	'k': "#ff766d",
}

var logo = []string{
	"   aaaaaaaaaaaaaaaaaa   ",
	"  aa                aa  ",
	" a                    a ",
	"aa                    aa",
	"a      cbbc  cbbc      a",
	"a    bbc  cbbc  cbb    a",
	"a   bb     cc     bb   a",
	"a   b      cc      b   a",
	"a  cb      cc      bc  a",
	"a  bb  bb  cc  bb  bb  a",
	"a bb     bccccb     bb a",
	"a bc     cccccc     cb a",
	"a bc      cccc      cb a",
	"a bb      cccc      bb a",
	"a  bc      cc      cb  a",
	"a   bb     cc     bb   a",
	"a    bc    cc    cb    a",
	"a     bbccbbbbccbb     a",
	"a       cc    cc       a",
	"a                      a",
	"aa                    aa",
	" a                    a ",
	"  aa                aa  ",
	"   aaaaaaaaaaaaaaaaaa   ",
}

// kanjiArt is the Japanese name drawn from Noto Sans JP at 24 px.
var kanjiArt = []string{
	"    kkk   kkkkkkkkkkkk                kkkkkkkk    ",
	"    kk    kkkkkkkkkkkk       kkkkkkkkkkkkkkkk     ",
	"    kk kk kk        kk        kkkkkkkkk    kk     ",
	"  kkk  kk kk k   kk kk         kkk   kk   kkk     ",
	"  kkk kk  kk kk  kk kk          kk   kk   kk      ",
	"  kkkkkk  kk kk  k  kk          kkk  kk  kkk      ",
	"   kkkk   kk kkkkkk kk      kkkkkkkkkkkkkkkkkkkk  ",
	"    kk kk kk kkkkkk kk      kkkkkkkkkkkkkkkkkkkk  ",
	"   kk  kk kk   kk   kk           kkkkkk kkk       ",
	"  kkkkkkkkkk   kk   kk          kkk  kk  kkkk     ",
	" kkkkkkkkkkk kkkkkk kk        kkkk   kk   kkkkk   ",
	"     kk kkkkkkkkkkk kk      kkkkk    kk    kkkkk  ",
	"     kk k kk kk     kk      kk kkkkkkkkkkkkkkkkk  ",
	"  kk kkkk kk kk     kk         kk    kk    kkk    ",
	"  kk kk kkkk kk     kk         kk    kk    kkk    ",
	"  kk kk kkkk kkkkkk kk         kkkkkkkkkkkkkkk    ",
	"  kk kk kkkk  kkkkk kk         kk    kk    kkk    ",
	" kk  kk   kk        kk         kk    kk    kkk    ",
	"     kk   kk       kkk         kkkkkkkkkkkkkkk    ",
	"     kk   kk      kkkk         kkkkkkkkkkkkkkk    ",
	"          k                    kk                 ",
	"                                                  ",
	"                                                  ",
	"                                                  ",
}

var wordmark = []string{
	"   _  __    __ _      __     __      __ ",
	"  / |/ /__ / /| | /| / /__ _/ /_____/ / ",
	" /    / -_) __/ |/ |/ / _ `/ __/ __/ _ \\",
	"/_/|_/\\__/\\__/|__/|__/\\_,_/\\__/\\__/_//_/",
}

var trailing = regexp.MustCompile(`(?:\s|\x1b\[[0-9;]*m)+$`)

func rgb(hex string) [3]int {
	var c [3]int
	for i := 0; i < 3; i++ {
		v, _ := strconv.ParseUint(hex[1+2*i:3+2*i], 16, 8)
		c[i] = int(v)
	}
	return c
}

func mix(a, b [3]int, t float64) [3]int {
	var c [3]int
	for i := range c {
		c[i] = a[i] + int(float64(b[i]-a[i])*t)
	}
	return c
}

func sgr(c [3]int, background bool) string {
	n := 38
	if background {
		n = 48
	}
	return fmt.Sprintf("\x1b[%d;2;%d;%d;%dm", n, c[0], c[1], c[2])
}

func pixelRows(grid []string, colour bool) []string {
	rows := append([]string(nil), grid...)
	if len(rows)%2 == 1 {
		rows = append(rows, strings.Repeat(" ", len(rows[0])))
	}
	var out []string
	for y := 0; y < len(rows); y += 2 {
		top, bottom := rows[y], rows[y+1]
		var b strings.Builder
		current := ""
		for x := 0; x < len(top); x++ {
			a, c := top[x], bottom[x]
			ch, style := " ", ""
			switch {
			case a == ' ' && c == ' ':
			case a != ' ' && c != ' ' && a != c:
				ch = "▀"
				style = sgr(rgb(inks[a]), false) + sgr(rgb(inks[c]), true)
				if !colour {
					ch = "█"
				}
			case a != ' ' && c != ' ':
				ch, style = "█", sgr(rgb(inks[a]), false)
			case a != ' ':
				ch, style = "▀", sgr(rgb(inks[a]), false)
			default:
				ch, style = "▄", sgr(rgb(inks[c]), false)
			}
			if colour && style != current {
				b.WriteString("\x1b[0m" + style)
				current = style
			}
			b.WriteString(ch)
		}
		if colour {
			b.WriteString("\x1b[0m")
		}
		out = append(out, b.String())
	}
	return out
}

// Render returns the whole banner; info lines go under the name.
func Render(info []string, colour bool) string {
	accent := rgb(inks['a'])
	bright := mix(accent, [3]int{255, 255, 255}, 0.55)
	dim, reset := "", ""
	if colour {
		dim, reset = "\x1b[2m", "\x1b[0m"
	}
	tidy := func(s string) string {
		s = trailing.ReplaceAllString(s, "")
		if strings.Contains(s, "\x1b") {
			s += "\x1b[0m"
		}
		return s
	}
	art, big := pixelRows(logo, colour), pixelRows(kanjiArt, colour)
	top := len(art)
	if len(big) > top {
		top = len(big)
	}
	blank := strings.Repeat(" ", len(logo[0]))
	lines := []string{""}
	for y := 0; y < top; y++ {
		left, right := blank, ""
		if y < len(art) {
			left = art[y]
		}
		if y < len(big) {
			right = big[y]
		}
		lines = append(lines, tidy("  "+left+"   "+right))
	}
	for len(lines) > 1 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	lines = append(lines, "")
	for i, row := range wordmark {
		t := 0.0
		if len(wordmark) > 1 {
			t = float64(i) / float64(len(wordmark)-1)
		}
		style := ""
		if colour {
			style = sgr(mix(bright, accent, t), false)
		}
		lines = append(lines, tidy("  "+style+row+reset))
	}
	lines = append(lines, "")
	title := strings.ToUpper(Name) + reset
	if colour {
		title = "\x1b[1m" + sgr(accent, false) + title + "  " + sgr(bright, false) + Kanji + reset
	} else {
		title += "  " + Kanji
	}
	title += " " + dim + Reading + reset
	lines = append(lines, tidy("  "+title+dim+"  \u00b7  "+Tagline+reset))
	for _, extra := range info {
		if extra != "" {
			lines = append(lines, tidy("  "+dim+extra+reset))
		}
	}
	return strings.Join(lines, "\n") + "\n\n"
}

// Line is a compact one-line form for logs that want a marker.
func Line(info string) string {
	parts := []string{strings.ToUpper(Name), Tagline}
	if info != "" {
		parts = append(parts, info)
	}
	return "-- " + strings.Join(parts, " :: ") + " --"
}

// Wanted reports whether f is an interactive terminal and the banner is not switched off.
func Wanted(f *os.File) bool {
	if os.Getenv("RONINSEC_NO_BANNER") != "" || os.Getenv("NETWATCH_NO_BANNER") != "" {
		return false
	}
	st, err := f.Stat()
	return err == nil && st.Mode()&os.ModeCharDevice != 0
}

// Show prints the banner to stderr when it is a terminal. It reports whether it printed.
func Show(info ...string) bool {
	if !Wanted(os.Stderr) {
		return false
	}
	return write(os.Stderr, info)
}

func write(w io.Writer, info []string) bool {
	colour := os.Getenv("NO_COLOR") == "" && os.Getenv("TERM") != "dumb"
	_, err := io.WriteString(w, Render(info, colour))
	return err == nil
}

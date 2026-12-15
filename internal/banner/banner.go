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
	Tagline = "network and spatial sensing"
)

var inks = map[byte]string{
	'a': "#ff5449",
	'b': "#5ef6ff",
	'c': "#1dffa1",
}

var logo = []string{
	"    aaaaaaaaaaaaaaaaaaaa    ",
	"  aaaaaaaaaaaaaaaaaaaaaaaa  ",
	" aa                      aa ",
	" a                        a ",
	"aa                        aa",
	"aa     cbbbbbccbbbbbc     aa",
	"aa    bbc   cbbc   cbb    aa",
	"aa   bb      cc      bb   aa",
	"aa  cb       cc       bc  aa",
	"aa  bb       cc       bb  aa",
	"aa  bb  c    cc    c  bb  aa",
	"aa bb   cbb  cc  bbc   bb aa",
	"aacb      cbccccbc      bcaa",
	"aabb       cccccc       bbaa",
	"aabb       cccccc       bbaa",
	"aacb        cccc        bcaa",
	"aa bb        cc        bb aa",
	"aa  bbc      cc      cbb  aa",
	"aa   bb      cc      bb   aa",
	"aa    bb     bb     bb    aa",
	"aa     bbbcbbbbbbcbbb     aa",
	"aa       ccc    ccc       aa",
	"aa                        aa",
	"aa                        aa",
	" a                        a ",
	" aa                      aa ",
	"  aaaaaaaaaaaaaaaaaaaaaaaa  ",
	"    aaaaaaaaaaaaaaaaaaaa    ",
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

func logoRows(colour bool) []string {
	rows := append([]string(nil), logo...)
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
	var text []string
	for i, row := range wordmark {
		t := 0.0
		if len(wordmark) > 1 {
			t = float64(i) / float64(len(wordmark)-1)
		}
		style := ""
		if colour {
			style = sgr(mix(bright, accent, t), false)
		}
		text = append(text, style+row+reset)
	}
	text = append(text, "")
	title := strings.ToUpper(Name)
	if colour {
		title = "\x1b[1m" + sgr(accent, false) + title
	}
	text = append(text, title+reset+dim+"  "+Tagline+reset)
	for _, extra := range info {
		if extra != "" {
			text = append(text, dim+extra+reset)
		}
	}
	art := logoRows(colour)
	if pad := (len(art) - len(text)) / 2; pad > 0 {
		text = append(make([]string, pad), text...)
	}
	height := len(art)
	if len(text) > height {
		height = len(text)
	}
	blank := strings.Repeat(" ", len(logo[0]))
	var lines []string
	for y := 0; y < height; y++ {
		left, right := blank, ""
		if y < len(art) {
			left = art[y]
		}
		if y < len(text) {
			right = text[y]
		}
		line := trailing.ReplaceAllString("  "+left+"   "+right, "")
		if strings.Contains(line, "\x1b") {
			line += "\x1b[0m"
		}
		lines = append(lines, line)
	}
	return "\n" + strings.Join(lines, "\n") + "\n"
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

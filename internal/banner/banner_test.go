package banner

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

var ansi = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func TestFitsEightyColumns(t *testing.T) {
	for _, line := range strings.Split(Render([]string{"127.0.0.1:65535 · demo (sample data)"}, false), "\n") {
		if n := width(line); n > 80 {
			t.Fatalf("%d columns: %q", n, line)
		}
	}
}

func TestPlainHasNoEscapes(t *testing.T) {
	plain := Render(nil, false)
	if strings.Contains(plain, "\x1b") {
		t.Fatal("plain banner has escape codes")
	}
	coloured := Render(nil, true)
	if !strings.Contains(coloured, "\x1b[") {
		t.Fatal("coloured banner has no colour")
	}
	if a, b := strings.Count(ansi.ReplaceAllString(coloured, ""), "\n"), strings.Count(plain, "\n"); a != b {
		t.Fatalf("line counts differ: %d vs %d", a, b)
	}
	if !strings.Contains(plain, "NETWATCH") {
		t.Fatal("name missing")
	}
}

func TestNotShownOffATerminal(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "log")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if Wanted(f) {
		t.Fatal("a regular file counted as a terminal")
	}
	t.Setenv("NETWATCH_NO_BANNER", "1")
	if Wanted(os.Stderr) {
		t.Fatal("switch ignored")
	}
}

func TestLine(t *testing.T) {
	if l := Line("x"); strings.Contains(l, "\n") || len(l) > 80 {
		t.Fatalf("bad line %q", l)
	}
}

// width counts the kanji and kana as two columns, as a terminal does.
func width(s string) int {
	n := 0
	for _, r := range s {
		if (r >= 0x3000 && r <= 0x9fff) || (r >= 0xff00 && r <= 0xffef) {
			n += 2
		} else {
			n++
		}
	}
	return n
}

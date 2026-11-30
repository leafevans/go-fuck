//go:build windows

package instant

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/rivo/uniseg"

	"github.com/leafevans/go-fuck/v4/internal/consts"
)

// ASCII shortcuts must agree with the library even next to combining text,
// prepend characters, regional indicators, and synthetic command markers.
func TestCellWidthLibraryAgreement(t *testing.T) {
	parts := []string{"", "ASCII output", "a", " ", "中文", "é", "́", "🇨🇳", "🇺", "👨‍👩‍👧‍👦", "👍🏽", "❤️", "1️⃣", "⸻", "\u0600", "\u200b", consts.UserCommandMark}
	for _, left := range parts {
		for _, middle := range parts {
			for _, right := range parts {
				text := left + middle + right
				want := uniseg.StringWidth(text) + strings.Count(text, "\u200b")
				if got := cellWidth(text); got != want {
					t.Fatalf("cellWidth(%q) = %d, library = %d", text, got, want)
				}
			}
		}
	}
}

func TestLogLinesGraphemes(t *testing.T) {
	for _, tc := range []struct {
		name, text string
		width      int
	}{
		{"combining ASCII", "é", 1},
		{"combining CJK", "中́", 2},
		{"flag", "🇨🇳", 2},
		{"adjacent flags", "🇨🇳🇺🇸", 4},
		{"odd regional indicators", "🇨🇳🇺", 4},
		{"family", "👨‍👩‍👧‍👦", 2},
		{"skin tone", "👍🏽", 2},
		{"variation selector", "❤️", 2},
		{"keycap ASCII base", "1️⃣", 1},
		{"three column dash", "⸺", 3},
		{"four column dash", "⸻", 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := cellWidth(tc.text); got != tc.width {
				t.Fatalf("cellWidth(%q) = %d, want %d", tc.text, got, tc.width)
			}
			// An explicit cursor move verifies column ownership, not merely
			// that the original bytes survived a no-op roundtrip.
			data := tc.text + fmt.Sprintf("\x1b[%dG!", tc.width+1)
			if got := renderedNonEmptyLines(data); !slices.Equal(got, []string{tc.text + "!"}) {
				t.Fatalf("rendered = %q, want %q", got, tc.text+"!")
			}
		})
	}
}

func TestLogLinesGraphemeInvalidUTF8(t *testing.T) {
	for _, text := range []string{"a\xffX", "e\xff́X", "e\xff\xféX", "❤\xff️X", "🇨\xff🇳X", "👨\xff\u200d👩\u200d👧\u200d👦X", "\u0600\xffX", "\u0600\xff́X", "\u0600�X", "é\xff👍🏽"} {
		t.Run(fmt.Sprintf("%q", text), func(t *testing.T) {
			want := renderedNonEmptyLines(strings.ToValidUTF8(text, ""))
			if got := renderedNonEmptyLines(text); !slices.Equal(got, want) {
				t.Fatalf("rendered malformed text = %q, want %q", got, want)
			}
		})
	}
}

func TestLogLinesGraphemeSGRBoundaries(t *testing.T) {
	for _, text := range []string{"é", "👍🏽", "👨‍👩‍👧‍👦", "🇨🇳", "❤️", "1️⃣"} {
		t.Run(text, func(t *testing.T) {
			var styled strings.Builder
			for _, character := range text {
				styled.WriteRune(character)
				styled.WriteString("\x1b[38:2:1:2:3m\x1b[0m")
			}
			data := styled.String() + fmt.Sprintf("\x1b[%dG!", cellWidth(text)+1)
			if got := renderedNonEmptyLines(data); !slices.Equal(got, []string{text + "!"}) {
				t.Fatalf("styled rendering = %q, want %q", got, text+"!")
			}
		})
	}
}

func TestLogLinesGraphemeControlBoundaries(t *testing.T) {
	// Unlike SGR, layout controls and OSC end a text run. Standalone
	// zero-width text at the next boundary has no base and is ignored.
	for _, boundary := range []string{"\r\n", "\x1b[2G", "\x1b]0;title\x07", sizeRecord(80, 30)} {
		t.Run(fmt.Sprintf("%q", boundary), func(t *testing.T) {
			got := renderedNonEmptyLines("e" + boundary + "́X")
			want := []string{"eX"}
			if boundary == "\r\n" {
				want = []string{"e", "X"}
			}
			if !slices.Equal(got, want) {
				t.Fatalf("rendered = %q, want %q", got, want)
			}
		})
	}
}

func TestTerminalGraphemeOwnership(t *testing.T) {
	for _, cluster := range []string{"é", "🇨🇳", "👨‍👩‍👧‍👦", "👍🏽", "⸺", "⸻"} {
		width := cellWidth(cluster)
		for column := 0; column < width; column++ {
			for _, operation := range []string{"overwrite", "erase", "truncate", "blank", "delete", "insert"} {
				t.Run(fmt.Sprintf("%s/%d/%s", cluster, column, operation), func(t *testing.T) {
					terminal := newTerminal(40, 2)
					terminal.putText("a" + cluster + "z")
					terminal.cursorX = 1 + column
					want := ""
					switch operation {
					case "overwrite":
						terminal.putText("X")
						want = "a" + strings.Repeat(" ", column) + "X" + strings.Repeat(" ", width-column-1) + "z"
					case "erase":
						terminal.eraseCharacters(1)
						want = "a" + strings.Repeat(" ", width) + "z"
					case "truncate":
						terminal.truncateLine(0, 1+column)
						want = "a"
					case "blank":
						terminal.blankLine(0, 1+column)
						want = strings.Repeat(" ", 1+width) + "z"
					case "delete":
						terminal.deleteCharacters(1)
						want = "a" + strings.Repeat(" ", width-1) + "z"
					case "insert":
						terminal.insertCharacters(1)
						if column == 0 {
							want = "a " + cluster + "z"
						} else {
							want = "a" + strings.Repeat(" ", width+1) + "z"
						}
					}
					if got := lineText(terminal.screen[0]); got != want {
						t.Fatalf("line = %q, want %q; cells = %#v", got, want, terminal.screen[0])
					}
					assertGraphemeCells(t, terminal.screen[0])
				})
			}
		}
	}
}

func assertGraphemeCells(t *testing.T, line screenLine) {
	t.Helper()
	for column := 0; column < len(line); {
		if line[column] == continuationCell {
			t.Fatalf("orphan continuation at %d: %#v", column, line)
		}
		width := cellWidth(line[column])
		if width < 1 || column+width > len(line) {
			t.Fatalf("incomplete cluster at %d: %#v", column, line)
		}
		for offset := 1; offset < width; offset++ {
			if line[column+offset] != continuationCell {
				t.Fatalf("missing continuation at %d: %#v", column+offset, line)
			}
		}
		column += width
	}
}

func TestTerminalGraphemeWrapAndResize(t *testing.T) {
	for _, cluster := range []string{"🇨🇳", "👨‍👩‍👧‍👦", "⸺", "⸻"} {
		width := cellWidth(cluster)
		for columns := 1; columns <= width+2; columns++ {
			t.Run(fmt.Sprintf("%s/%d", cluster, columns), func(t *testing.T) {
				terminal := newTerminal(columns, 4)
				terminal.putText("a" + cluster + "z")
				if got := terminal.lines(); !slices.Equal(got, []string{"a" + cluster + "z"}) {
					t.Fatalf("wrapped = %q", got)
				}
				for _, line := range terminal.screen {
					assertGraphemeCells(t, line)
				}
				// Existing resize semantics retain rows without reflow. A
				// shrink into a cluster must not truncate its stored text.
				terminal = newTerminal(20, 2)
				terminal.putText("a" + cluster + "z")
				terminal.resize(2, 2)
				if got := lineText(terminal.screen[0]); got != "a"+cluster+"z" {
					t.Fatalf("resize retained = %q", got)
				}
				terminal.putText("X")
				if got := lineText(terminal.screen[0]); got != "aX"+strings.Repeat(" ", width-1)+"z" {
					t.Fatalf("resized overwrite = %q", got)
				}
				assertGraphemeCells(t, terminal.screen[0])
			})
		}
	}
}

func TestLogLinesGraphemeMarkerAndLastOutput(t *testing.T) {
	marker := consts.UserCommandMark
	if got := cellWidth(marker); got != len([]rune(marker)) {
		t.Fatalf("marker width = %d", got)
	}
	terminal := newTerminal(80, 2)
	terminal.putText(marker + "é")
	if terminal.cursorX != len([]rune(marker))+1 || lineText(terminal.screen[0]) != marker+"é" {
		t.Fatalf("marker rendering = %q at %d", lineText(terminal.screen[0]), terminal.cursorX)
	}
	command := "echo 👨‍👩‍👧‍👦🇨🇳é👍🏽"
	data := sizeRecord(24, 30) + marker + "PS> " + command + "\r\n" + "👨‍👩‍👧‍👦 done\r\n" + marker + "PS> "
	if got, ok := LastOutput(writeRenderedLog(t, data), command); !ok || got != "👨‍👩‍👧‍👦 done" {
		t.Fatalf("LastOutput = (%q, %t)", got, ok)
	}
}

func BenchmarkConPTYGraphemes(b *testing.B) {
	for _, text := range []string{"ASCII output", "中文", "é", "🇨🇳", "👨‍👩‍👧‍👦", "👍🏽", "⸻"} {
		b.Run(text, func(b *testing.B) {
			data := strings.Repeat(text+"\x1b[31m!\x1b[0m\r\n", 512)
			b.SetBytes(int64(len(data)))
			b.ReportAllocs()
			for b.Loop() {
				logLines(data)
			}
		})
	}
}

func TestTerminalNarrowTab(t *testing.T) {
	for columns := 1; columns <= 9; columns++ {
		t.Run(fmt.Sprint(columns), func(t *testing.T) {
			terminal := newTerminal(columns, 10)
			terminal.putText("a")
			terminal.tab()
			// Eight occupied columns, with delayed wrapping at the margin.
			if terminal.cursorX != 7%columns+1 || terminal.cursorY != 7/columns {
				t.Fatalf("tab cursor = %d,%d", terminal.cursorX, terminal.cursorY)
			}
		})
	}
}

func TestTerminalGraphemeOversizeScroll(t *testing.T) {
	terminal := newTerminal(4, 1)
	text := strings.Repeat("\u0600", 128) + "X"
	terminal.putText(text)
	terminal.cursorX = 0
	terminal.lineFeed()
	if cap(terminal.screen[0]) != 0 {
		t.Fatalf("oversized row retained capacity %d", cap(terminal.screen[0]))
	}
	for range 16 {
		terminal.putText("ok")
		terminal.cursorX = 0
		terminal.lineFeed()
		if cap(terminal.screen[0])/2 > terminal.columns {
			t.Fatalf("short row retained oversized capacity %d", cap(terminal.screen[0]))
		}
	}
	if len(terminal.history) != 17 || terminal.history[0] != text {
		t.Fatalf("oversized scroll history = %q", terminal.history)
	}
	for _, row := range terminal.history[1:] {
		if row != "ok" {
			t.Fatalf("short history row = %q", row)
		}
	}
}

func TestTerminalGraphemeScrollReuse(t *testing.T) {
	terminal := newTerminal(40, 3)
	want := []string{}
	for index := 0; index < 12; index++ {
		text := fmt.Sprintf("%d🇨🇳👨‍👩‍👧‍👦é", index)
		want = append(want, text)
		terminal.putText(text)
		terminal.cursorX = 0
		terminal.lineFeed()
	}
	if got := terminal.lines(); !slices.Equal(got, want) {
		t.Fatalf("scrolled lines = %q, want %q", got, want)
	}
	for range 2 {
		terminal.enterAlternateScreen()
		for range 6 {
			terminal.putText("👍🏽 alternate")
			terminal.cursorX = 0
			terminal.lineFeed()
		}
		terminal.resize(40, 4)
		terminal.leaveAlternateScreen()
		if got := terminal.lines(); !slices.Equal(got, want) {
			t.Fatalf("restored lines = %q, want %q", got, want)
		}
	}
	for _, line := range terminal.screen {
		assertGraphemeCells(t, line)
	}
}

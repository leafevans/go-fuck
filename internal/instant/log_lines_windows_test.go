//go:build windows

package instant

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leafevans/go-fuck/v4/internal/consts"
)

// writeRenderedLog writes a ConPTY terminal log fixture to a temporary file.
func writeRenderedLog(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "rendered.log")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write log: %v", err)
	}
	return path
}

// sizeRecord returns the size record the Windows shell logger writes.
func sizeRecord(columns, rows int) string {
	return conPTYSizeRecord + " " + itoa(columns) + " " + itoa(rows) + "\n"
}

func itoa(value int) string {
	if value <= 0 {
		return "0"
	}
	var digits []byte
	for value > 0 {
		digits = append([]byte{byte('0' + value%10)}, digits...)
		value /= 10
	}
	return string(digits)
}

// TestLogLinesRendersCursorPositioning checks that ConPTY output which encodes
// line breaks as absolute cursor positions is rendered into separate lines.
func TestLogLinesRendersCursorPositioning(t *testing.T) {
	data := sizeRecord(120, 30) +
		consts.UserCommandMark + "PS> git brnch\r\n" +
		"git: 'brnch' is not a git command. See 'git --help'." +
		"\x1b[?25l\x1b[4;1HThe most similar command is\x1b[5;9Hbranch\r\n" +
		consts.UserCommandMark + "PS> "

	path := writeRenderedLog(t, data)
	output, ok := LastOutput(path, "git brnch")
	if !ok {
		t.Fatal("LastOutput() did not find the command")
	}
	for _, want := range []string{"git: 'brnch' is not a git command.", "The most similar command is", "branch"} {
		if !strings.Contains(output, want) {
			t.Fatalf("LastOutput() = %q, want it to contain %q", output, want)
		}
	}
}

// TestLogLinesScrollsIntoTheScrollback checks that content which leaves the
// viewport is kept in the rendered output.
func TestLogLinesScrollsIntoTheScrollback(t *testing.T) {
	data := sizeRecord(40, 4) + "one\r\ntwo\r\nthree\r\nfour\r\nfive\r\n"
	lines := logLines(data)
	// The initial viewport is taller than the size record, so the empty rows
	// end up at the beginning of the scrollback.
	start := 0
	for start < len(lines) && lines[start] == "" {
		start++
	}
	want := []string{"one", "two", "three", "four", "five"}
	if len(lines)-start < len(want) {
		t.Fatalf("logLines() = %q, want at least %d non empty lines after %d empty lines", lines, len(want), start)
	}
	for index, expected := range want {
		if lines[start+index] != expected {
			t.Fatalf("logLines()[%d] = %q, want %q (all: %q)", start+index, lines[start+index], expected, lines)
		}
	}
}

// TestLogLinesCarriageReturnOverwrite checks the classic progress bar pattern.
func TestLogLinesCarriageReturnOverwrite(t *testing.T) {
	data := sizeRecord(80, 30) + "progress 1\rprogress 100\r\n"
	lines := logLines(data)
	if len(lines) == 0 || lines[0] != "progress 100" {
		t.Fatalf("logLines() = %q, want the overwritten line", lines)
	}
}

// TestLogLinesErasesTheLine checks EL sequences, which PSReadLine uses while
// it redraws the command line.
func TestLogLinesErasesTheLine(t *testing.T) {
	data := sizeRecord(80, 30) + "old text\rnew\x1b[K\r\n"
	lines := logLines(data)
	if len(lines) == 0 || lines[0] != "new" {
		t.Fatalf("logLines() = %q, want the erased line", lines)
	}
}

// TestLogLinesKeepsTheMarkerAcrossPromptRedraws checks that the instant mode
// prompt marker survives the erase and redraw sequences that PSReadLine writes
// while it edits the command line.
func TestLogLinesKeepsTheMarkerAcrossPromptRedraws(t *testing.T) {
	data := sizeRecord(80, 30) +
		consts.UserCommandMark + "PS> git brnch" + "\x1b[K" + "\r\x1b[K" +
		consts.UserCommandMark + "PS> git brnch\r\n" +
		"git: 'brnch' is not a git command. See 'git --help'.\r\n" +
		consts.UserCommandMark + "PS> "

	output, ok := LastOutput(writeRenderedLog(t, data), "git brnch")
	if !ok {
		t.Fatal("LastOutput() did not find the command")
	}
	if want := "git: 'brnch' is not a git command. See 'git --help'."; output != want {
		t.Fatalf("LastOutput() = %q, want %q", output, want)
	}
}

// TestLogLinesHandlesResize checks that a resize record updates the viewport.
func TestLogLinesHandlesResize(t *testing.T) {
	data := sizeRecord(40, 4) + "one\r\ntwo\r\nthree\r\nfour\r\n" +
		sizeRecord(40, 2) + "five\r\nsix\r\n"
	lines := logLines(data)
	joined := strings.Join(lines, "\n")
	for _, want := range []string{"one", "two", "three", "four", "five", "six"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("logLines() = %q, want it to contain %q", lines, want)
		}
	}
}

// renderedNonEmptyLines returns the non empty lines of a terminal log.
func renderedNonEmptyLines(data string) []string {
	nonEmpty := []string{}
	for _, line := range logLines(data) {
		if line != "" {
			nonEmpty = append(nonEmpty, line)
		}
	}
	return nonEmpty
}

// TestLogLinesRendersWideCharacters checks that CJK text is not mangled.
func TestLogLinesRendersWideCharacters(t *testing.T) {
	data := sizeRecord(80, 30) + "错误: 未找到命令\r\n"
	lines := renderedNonEmptyLines(data)
	if len(lines) == 0 || lines[0] != "错误: 未找到命令" {
		t.Fatalf("logLines() = %q, want the CJK line", lines)
	}
}

// TestLogLinesWideCharacterCursorPositioning checks that cursor positions after
// wide characters match the columns the terminal actually used.
func TestLogLinesWideCharacterCursorPositioning(t *testing.T) {
	data := sizeRecord(80, 30) + "中文\x1b[5GOK\r\n"
	lines := renderedNonEmptyLines(data)
	if len(lines) == 0 || lines[0] != "中文OK" {
		t.Fatalf("logLines() = %q, want the wide character line with the positioned text", lines)
	}
}

// TestLogLinesJoinsWrappedWideCharacters checks that a wide character which
// does not fit into the remaining columns starts the next row and that the
// wrapped rows are joined again into one logical line.
func TestLogLinesJoinsWrappedWideCharacters(t *testing.T) {
	data := sizeRecord(5, 3) + "中文中文"
	lines := renderedNonEmptyLines(data)
	want := []string{"中文中文"}
	if len(lines) != len(want) {
		t.Fatalf("logLines() = %q, want %q", lines, want)
	}
	for index, expected := range want {
		if lines[index] != expected {
			t.Fatalf("logLines()[%d] = %q, want %q (all: %q)", index, lines[index], expected, lines)
		}
	}
}

// TestLogLinesJoinsWrappedOutputRows checks that ConPTY rows which continue on
// the next row are joined again. ConPTY emits the wrapped text of the child
// console with an explicit line break and leaves the last column empty, so the
// rules see the logical line of an error message instead of terminal rows.
func TestLogLinesJoinsWrappedOutputRows(t *testing.T) {
	data := sizeRecord(20, 30) + "0123456789012345678\r\ncontinues\r\n"
	lines := renderedNonEmptyLines(data)
	want := "0123456789012345678continues"
	if len(lines) != 1 || lines[0] != want {
		t.Fatalf("logLines() = %q, want %q", lines, want)
	}
}

// TestLogLinesOverwritesHalfOfAWideCharacter checks that a cursor inside a
// wide character clears the whole character before writing.
func TestLogLinesOverwritesHalfOfAWideCharacter(t *testing.T) {
	data := sizeRecord(80, 30) + "中文\x1b[2GX\r\n"
	lines := renderedNonEmptyLines(data)
	if len(lines) == 0 || lines[0] != " X文" {
		t.Fatalf("logLines() = %q, want the repaired wide character line", lines)
	}
}

// TestLogLinesRendersEmoji checks that emoji occupy two columns as well.
func TestLogLinesRendersEmoji(t *testing.T) {
	data := sizeRecord(80, 30) + "🎉ok\r\n"
	lines := renderedNonEmptyLines(data)
	if len(lines) == 0 || lines[0] != "🎉ok" {
		t.Fatalf("logLines() = %q, want the emoji line", lines)
	}
}

// TestLogLinesSkipsOSC checks that window title sequences are not rendered.
func TestLogLinesSkipsOSC(t *testing.T) {
	title := string([]byte{27}) + "]0;window title" + string([]byte{7})
	data := sizeRecord(80, 30) + title + "file one\r\n"
	lines := logLines(data)
	if len(lines) == 0 || lines[0] != "file one" {
		t.Fatalf("logLines() = %q, want file one", lines)
	}
}

// TestLogLinesWrappedCommand checks that a command that is wider than the
// terminal and therefore wrapped by the screen model is still found.
func TestLogLinesWrappedCommand(t *testing.T) {
	command := "Write-Output averylongargumentname"
	data := sizeRecord(20, 30) +
		consts.UserCommandMark + "PS> " + command + "\r\n" +
		"done\r\n" +
		consts.UserCommandMark + "PS> "

	output, ok := LastOutput(writeRenderedLog(t, data), command)
	if !ok {
		t.Fatal("LastOutput() did not find the wrapped command")
	}
	if want := "done"; output != want {
		t.Fatalf("LastOutput() = %q, want %q", output, want)
	}
}

// TestLogLinesIgnoresAlternateScreenContent checks that a full screen program
// (vim, tmux, ...) does not leak its screen into the log and that the previous
// screen is restored afterwards.
func TestLogLinesIgnoresAlternateScreenContent(t *testing.T) {
	data := sizeRecord(80, 30) +
		consts.UserCommandMark + "PS> vim file.txt\r\n" +
		"before\r\n" +
		"\x1b[?1049h" +
		"VIM: full screen content\r\n" +
		"\x1b[?1049l" +
		"after\r\n" +
		consts.UserCommandMark + "PS> "

	lines := logLines(data)
	joined := strings.Join(lines, "\n")
	if strings.Contains(joined, "VIM: full screen content") {
		t.Fatalf("logLines() kept the alternate screen content: %q", lines)
	}
	for _, want := range []string{"before", "after"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("logLines() = %q, want it to contain %q", lines, want)
		}
	}
}

// TestLogLinesHandlesTruncatedSizeRecord checks that a size record cut off at
// the end of the log does not corrupt the rendering.
func TestLogLinesHandlesTruncatedSizeRecord(t *testing.T) {
	lines := logLines(conPTYSizeRecord + " 100 40")
	if len(lines) != 0 {
		t.Fatalf("logLines() = %q, want no lines", lines)
	}
}

// TestLogLinesExpandsTabs checks that a tab advances to the next tab stop.
func TestLogLinesExpandsTabs(t *testing.T) {
	lines := logLines(sizeRecord(80, 30) + "a\tb\r\n")
	if len(lines) == 0 || lines[0] != "a       b" {
		t.Fatalf("logLines() = %q, want the tab expanded line", lines)
	}
}

// TestTerminalResizeIgnoresInvalidSizes checks that a size record with a zero
// dimension leaves the viewport unchanged.
func TestTerminalResizeIgnoresInvalidSizes(t *testing.T) {
	terminal := newTerminal(10, 3)
	terminal.resize(0, 3)
	terminal.resize(10, 0)
	if terminal.columns != 10 {
		t.Fatalf("columns = %d, want 10", terminal.columns)
	}
	if len(terminal.screen) != 3 {
		t.Fatalf("rows = %d, want 3", len(terminal.screen))
	}
}

// TestTerminalResizeGrowsRows checks that the viewport gains empty rows.
func TestTerminalResizeGrowsRows(t *testing.T) {
	terminal := newTerminal(10, 2)
	terminal.resize(10, 5)
	if len(terminal.screen) != 5 || len(terminal.wrapped) != 5 {
		t.Fatalf("rows = %d/%d, want 5", len(terminal.screen), len(terminal.wrapped))
	}
}

// TestTerminalResizeClampsCursor checks that the cursor stays inside the
// viewport after the viewport shrank.
func TestTerminalResizeClampsCursor(t *testing.T) {
	terminal := newTerminal(10, 3)
	terminal.cursorX = 9
	terminal.cursorY = 2
	terminal.resize(5, 2)
	if terminal.cursorX != 4 || terminal.cursorY != 1 {
		t.Fatalf("cursor = (%d,%d), want (4,1)", terminal.cursorX, terminal.cursorY)
	}
}

// TestTerminalPutSkipsZeroWidth checks that a zero width character occupies no
// cell.
func TestTerminalPutSkipsZeroWidth(t *testing.T) {
	terminal := newTerminal(4, 2)
	terminal.put('\u200d')
	if terminal.cursorX != 0 {
		t.Fatalf("cursorX = %d, want 0", terminal.cursorX)
	}
	if got := lineText(terminal.screen[0]); got != "" {
		t.Fatalf("lineText() = %q, want empty", got)
	}
}

// TestTerminalBlankCellIgnoresOutOfRange checks that columns outside the line
// are ignored instead of panicking.
func TestTerminalBlankCellIgnoresOutOfRange(t *testing.T) {
	line := screenLine{"a"}
	blankCell(line, -1)
	blankCell(line, 1)
	if got := lineText(line); got != "a" {
		t.Fatalf("line = %q, want unchanged", got)
	}
}

// TestTerminalBlankCellRepairsWideCharacter checks that blanking the first
// column of a wide character clears its continuation cell as well.
func TestTerminalBlankCellRepairsWideCharacter(t *testing.T) {
	line := screenLine{"中", continuationCell, "b"}
	blankCell(line, 0)
	if line[0] != " " || line[1] != " " || line[2] != "b" {
		t.Fatalf("line = %q, want the wide character cleared", lineText(line))
	}
}

// TestTerminalScrollOnEmptyScreen checks that a terminal without rows is not
// scrolled.
func TestTerminalScrollOnEmptyScreen(t *testing.T) {
	terminal := &terminal{columns: 4}
	terminal.scroll()
	if len(terminal.history) != 0 {
		t.Fatalf("history = %q, want empty", terminal.history)
	}
}

// TestTerminalEnterAlternateScreenIsIdempotent checks that a second activation
// keeps the saved main screen.
func TestTerminalEnterAlternateScreenIsIdempotent(t *testing.T) {
	terminal := newTerminal(6, 2)
	terminal.put('a')
	terminal.enterAlternateScreen()
	saved := terminal.alternate
	terminal.enterAlternateScreen()
	if terminal.alternate != saved {
		t.Fatal("enterAlternateScreen() replaced the saved screen")
	}
}

// TestTerminalLeaveAlternateScreenWithoutAlternate checks that a deactivation
// without an active alternate screen does nothing.
func TestTerminalLeaveAlternateScreenWithoutAlternate(t *testing.T) {
	terminal := newTerminal(6, 2)
	terminal.put('a')
	terminal.leaveAlternateScreen()
	if got := lineText(terminal.screen[0]); got != "a" {
		t.Fatalf("lineText() = %q, want a", got)
	}
}

// TestTerminalLeaveAlternateScreenDropsAlternateScrollback checks that lines
// which the full screen program scrolled into the scrollback are dropped again.
func TestTerminalLeaveAlternateScreenDropsAlternateScrollback(t *testing.T) {
	terminal := newTerminal(10, 2)
	terminal.enterAlternateScreen()
	terminal.scrollUp(1)
	terminal.leaveAlternateScreen()
	if len(terminal.history) != 0 || len(terminal.historyWrapped) != 0 {
		t.Fatalf("history = %q/%v, want empty", terminal.history, terminal.historyWrapped)
	}
}

// TestTerminalLeaveAlternateScreenResizesSavedScreen checks that the restored
// screen follows the current viewport size.
func TestTerminalLeaveAlternateScreenResizesSavedScreen(t *testing.T) {
	shrunk := newTerminal(10, 2)
	shrunk.enterAlternateScreen()
	shrunk.screen = shrunk.screen[:1]
	shrunk.wrapped = shrunk.wrapped[:1]
	shrunk.leaveAlternateScreen()
	if len(shrunk.screen) != 1 || len(shrunk.wrapped) != 1 {
		t.Fatalf("rows = %d/%d, want 1", len(shrunk.screen), len(shrunk.wrapped))
	}

	grown := newTerminal(10, 2)
	grown.enterAlternateScreen()
	grown.screen = make([]screenLine, 4)
	grown.wrapped = make([]bool, 4)
	grown.leaveAlternateScreen()
	if len(grown.screen) != 4 || len(grown.wrapped) != 4 {
		t.Fatalf("rows = %d/%d, want 4", len(grown.screen), len(grown.wrapped))
	}
}

// TestTerminalDeleteCharactersGuards checks the bounds checks of DCH.
func TestTerminalDeleteCharactersGuards(t *testing.T) {
	terminal := newTerminal(10, 2)
	terminal.screen[0] = screenLine{"a", "b"}
	terminal.cursorY = 5
	terminal.deleteCharacters(1)
	terminal.cursorY = 0
	terminal.cursorX = 2
	terminal.deleteCharacters(1)
	if got := lineText(terminal.screen[0]); got != "ab" {
		t.Fatalf("line = %q, want unchanged", got)
	}
}

// TestTerminalInsertCharactersGuards checks the bounds checks of ICH.
func TestTerminalInsertCharactersGuards(t *testing.T) {
	terminal := newTerminal(10, 2)
	terminal.screen[0] = screenLine{"a"}
	terminal.cursorY = -1
	terminal.insertCharacters(1)
	terminal.cursorY = 0
	terminal.cursorX = 1
	terminal.insertCharacters(1)
	terminal.cursorX = 0
	terminal.insertCharacters(0)
	if got := lineText(terminal.screen[0]); got != "a" {
		t.Fatalf("line = %q, want unchanged", got)
	}
}

// TestClampHandlesInvertedRange checks that clamp() falls back to the minimum
// when the maximum is below it.
func TestClampHandlesInvertedRange(t *testing.T) {
	if got := clamp(15, 10, 5); got != 10 {
		t.Fatalf("clamp(15, 10, 5) = %d, want 10", got)
	}
}

// TestTerminalPutASCIIAppends checks the common output path, which appends a
// run of printable ASCII at the end of the current row.
func TestTerminalPutASCIIAppends(t *testing.T) {
	terminal := newTerminal(5, 2)
	terminal.putASCII("ab")
	terminal.putASCII("cd")
	if got := lineText(terminal.screen[0]); got != "abcd" {
		t.Fatalf("line = %q, want abcd", got)
	}
	if terminal.cursorX != 4 {
		t.Fatalf("cursorX = %d, want 4", terminal.cursorX)
	}
}

// TestTerminalPutASCIIWraps checks that a run stops at the terminal width and
// wraps to the next row.
func TestTerminalPutASCIIWraps(t *testing.T) {
	terminal := newTerminal(3, 2)
	terminal.putASCII("abcd")
	if got := lineText(terminal.screen[0]); got != "abc" {
		t.Fatalf("first row = %q, want abc", got)
	}
	if !terminal.wrapped[0] {
		t.Fatal("first row was not marked as wrapped")
	}
	if got := lineText(terminal.screen[1]); got != "d" {
		t.Fatalf("second row = %q, want d", got)
	}
}

// TestTerminalPutASCIIOverwrites checks that writing left of the row end falls
// back to put and overwrites the existing cells.
func TestTerminalPutASCIIOverwrites(t *testing.T) {
	terminal := newTerminal(5, 2)
	terminal.putASCII("abcde")
	terminal.cursorX = 0
	terminal.putASCII("xy")
	if got := lineText(terminal.screen[0]); got != "xycde" {
		t.Fatalf("line = %q, want xycde", got)
	}
}

// TestTerminalPutASCIICursorGap checks that a gap left by cursor movement is
// padded with spaces.
func TestTerminalPutASCIICursorGap(t *testing.T) {
	terminal := newTerminal(5, 2)
	terminal.cursorX = 2
	terminal.putASCII("a")
	if got := lineText(terminal.screen[0]); got != "  a" {
		t.Fatalf("line = %q, want two spaces and a", got)
	}
}

// TestCellWidthFastPath checks the ASCII fast path and the wide and combining
// fallbacks of cellWidth.
func TestCellWidthFastPath(t *testing.T) {
	cases := map[string]int{
		"abc":       3,
		"a中😀":       5,
		"a\u0301bc": 3,
		"":          0,
	}
	for text, want := range cases {
		if got := cellWidth(text); got != want {
			t.Fatalf("cellWidth(%q) = %d, want %d", text, got, want)
		}
	}
}

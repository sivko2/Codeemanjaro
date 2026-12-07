package ide

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"unicode/utf8"

	"github.com/aymanbagabas/go-pty"
	"github.com/gdamore/tcell/v2"
	"github.com/hinshun/vt10x"
)

// Glyph attribute bit for underlined text, matching vt10x internals.
const vtAttrUnderline = 1 << 1

// Glyph attribute bit for bold text, matching vt10x internals.
const vtAttrBold = 1 << 2

// Glyph attribute bit for italic text, matching vt10x internals.
const vtAttrItalic = 1 << 4

// Glyph attribute bit for blinking text, matching vt10x internals.
const vtAttrBlink = 1 << 5

// Number of lines kept in the console scrollback history. Older lines are
// dropped in batches once the history grows a quarter beyond it.
const consoleHistoryLines = 5000

// Style of the message shown when the shell is not running.
var consoleInfoStyle = tcell.StyleDefault.Foreground(tcell.ColorYellow)

// ConsolePanel runs an interactive shell in a pseudo-terminal and shows its
// screen through a virtual terminal emulator.
type ConsolePanel struct {
	// Directory the shell starts in.
	workDir string

	// Function called from background goroutines when the panel needs a redraw.
	refresh func()

	// Guards pty, cmd, running and message.
	mu sync.Mutex

	// Pseudo-terminal connected to the shell.
	pty pty.Pty

	// Running shell process.
	cmd *pty.Cmd

	// True while the shell process runs.
	running bool

	// Command syntax of the running shell.
	shellKind ShellKind

	// Message shown when the shell is not running.
	message string

	// Virtual terminal holding the shell screen.
	term vt10x.Terminal

	// Current terminal width in cells.
	cols int

	// Current terminal height in cells.
	rows int

	// Guards history and scroll. Taken after the terminal lock, never before it.
	histMu sync.Mutex

	// Lines that scrolled off the top of the shell screen, the oldest first.
	history [][]vt10x.Glyph

	// Number of lines the view is scrolled back into the history, 0 shows
	// the live shell screen.
	scroll int
}

/* Creates a console panel. The shell is started by start.
   Parameters:
   - workDir: the directory the shell starts in
   - refresh: the function requesting a screen redraw, safe to call from any goroutine
   Returns:
   - *ConsolePanel: the new panel
 */
func newConsolePanel(workDir string, refresh func()) *ConsolePanel {

	return &ConsolePanel{workDir: workDir, refresh: refresh, cols: 80, rows: 24}
}

/* Returns the title of the console panel: the name of the shell.
   Returns:
   - string: the title
 */
func (p *ConsolePanel) Title() string {
	p.mu.Lock()
	defer p.mu.Unlock()

	title := "Console"

	if p.cmd != nil {
		title += ": " + filepath.Base(p.cmd.Path)
	}

	if scroll := p.scrollBack(); scroll > 0 {
		title += " [↑" + strconv.Itoa(scroll) + " lines]"
	}

	return title
}

/* Adds a line that scrolled off the shell screen to the history. Called by
   the virtual terminal with its state locked. A scrolled back view keeps
   showing the same lines.
   Parameters:
   - line: the line, owned by the panel from now on
 */
func (p *ConsolePanel) addHistory(line []vt10x.Glyph) {
	p.histMu.Lock()
	defer p.histMu.Unlock()

	p.history = append(p.history, line)

	if len(p.history) > consoleHistoryLines+consoleHistoryLines/4 {
		p.history = append([][]vt10x.Glyph(nil), p.history[len(p.history)-consoleHistoryLines:]...)
	}

	if p.scroll > 0 {
		p.scroll = min(p.scroll+1, len(p.history))
	}
}

/* Returns how many lines the view is scrolled back into the history.
   Returns:
   - int: the number of lines, 0 if the live shell screen is shown
 */
func (p *ConsolePanel) scrollBack() int {
	p.histMu.Lock()
	defer p.histMu.Unlock()

	return p.scroll
}

/* Scrolls the view through the history.
   Parameters:
   - delta: the number of lines to move, negative to scroll back to older lines
 */
func (p *ConsolePanel) scrollBy(delta int) {
	p.histMu.Lock()
	defer p.histMu.Unlock()

	p.scroll = clamp(p.scroll-delta, 0, len(p.history))
}

/* Handles the keys that scroll the history: Alt+Up/Down by one line,
   Alt+PgUp/PgDn by a page and Alt+Home/End to the oldest line or back
   to the live screen.
   Parameters:
   - ev: the key event
   Returns:
   - bool: true if the key scrolled the view
 */
func (p *ConsolePanel) handleScrollKey(ev *tcell.EventKey) bool {

	if ev.Modifiers()&(tcell.ModAlt|tcell.ModCtrl) != tcell.ModAlt {

		return false
	}

	page := max(1, p.rows-1)

	switch ev.Key() {

	case tcell.KeyUp:
		p.scrollBy(-1)

	case tcell.KeyDown:
		p.scrollBy(1)

	case tcell.KeyPgUp:
		p.scrollBy(-page)

	case tcell.KeyPgDn:
		p.scrollBy(page)

	case tcell.KeyHome:
		p.scrollBy(-consoleHistoryLines)

	case tcell.KeyEnd:
		p.scrollBy(consoleHistoryLines)

	default:

		return false
	}

	return true
}

/* Starts the shell in a new pseudo-terminal sized to the panel.
   Returns:
   - error: an error if the pseudo-terminal or the shell could not be started
 */
func (p *ConsolePanel) start() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	ptty, err := pty.New()

	if err != nil {
		p.message = fmt.Sprintf("Cannot create terminal: %v", err)

		return err
	}

	if err := ptty.Resize(p.cols, p.rows); err != nil {
		ptty.Close()
		p.message = fmt.Sprintf("Cannot size terminal: %v", err)

		return err
	}

	shell, args := findShell()
	cmd := ptty.Command(shell, args...)
	cmd.Dir = p.workDir
	cmd.Env = append(os.Environ(), "TERM=xterm-256color")

	if err := cmd.Start(); err != nil {
		ptty.Close()
		p.message = fmt.Sprintf("Cannot start %s: %v", shell, err)

		return err
	}

	p.pty = ptty
	p.cmd = cmd
	p.shellKind = shellKindOf(shell)
	p.running = true
	p.message = ""
	p.term = vt10x.New(vt10x.WithWriter(ptty), vt10x.WithSize(p.cols, p.rows), vt10x.WithScrollback(p.addHistory))
	go p.readOutput(ptty, p.term)
	go p.waitForExit(cmd, ptty)

	return nil
}

/* Copies shell output into the virtual terminal until the pseudo-terminal
   closes, passing only complete UTF-8 sequences to the emulator.
   Parameters:
   - ptty: the pseudo-terminal to read from
   - term: the virtual terminal to write to
 */
func (p *ConsolePanel) readOutput(ptty pty.Pty, term vt10x.Terminal) {
	buf := make([]byte, 32*1024)
	var pending []byte

	for {
		n, err := ptty.Read(buf)

		if n > 0 {
			pending = append(pending, buf[:n]...)
			complete := completeUTF8(pending)
			term.Write(pending[:complete])
			pending = append(pending[:0], pending[complete:]...)
			p.refresh()
		}

		if err != nil {

			return
		}
	}
}

/* Returns the length of the prefix of data that does not end with an
   incomplete UTF-8 sequence.
   Parameters:
   - data: the bytes to check
   Returns:
   - int: the number of bytes that can be decoded now
 */
func completeUTF8(data []byte) int {

	for i := len(data) - 1; i >= 0 && i >= len(data)-utf8.UTFMax; i-- {

		if utf8.RuneStart(data[i]) {

			if utf8.FullRune(data[i:]) {

				return len(data)
			}

			return i
		}
	}

	return len(data)
}

/* Waits for the shell to exit and marks the console as stopped.
   Parameters:
   - cmd: the shell process
   - ptty: the pseudo-terminal of the shell, closed after exit
 */
func (p *ConsolePanel) waitForExit(cmd *pty.Cmd, ptty pty.Pty) {
	err := cmd.Wait()
	ptty.Close()
	p.mu.Lock()

	if p.cmd == cmd {
		p.running = false
		p.message = "Shell exited. Press Enter to restart."

		if err != nil {
			p.message = fmt.Sprintf("Shell exited (%v). Press Enter to restart.", err)
		}
	}

	p.mu.Unlock()
	p.refresh()
}

/* Stops the shell and releases the pseudo-terminal.
 */
func (p *ConsolePanel) stop() {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.cmd != nil && p.running && p.cmd.Process != nil {
		p.cmd.Process.Kill()
	}

	if p.pty != nil {
		p.pty.Close()
	}

	p.running = false
}

/* Closes the console and opens it again: stops the shell, clears the
   screen and the history and starts a new shell.
 */
func (p *ConsolePanel) reset() {
	p.stop()
	p.histMu.Lock()
	p.history = nil
	p.scroll = 0
	p.histMu.Unlock()
	p.mu.Lock()
	p.term = nil
	p.cmd = nil
	p.pty = nil
	p.mu.Unlock()
	p.start()
}

/* Resizes the virtual terminal and the pseudo-terminal to the panel area.
   Parameters:
   - cols: the new width in cells
   - rows: the new height in cells
 */
func (p *ConsolePanel) resize(cols, rows int) {

	if cols < 1 || rows < 1 || (cols == p.cols && rows == p.rows) {

		return
	}

	p.cols = cols
	p.rows = rows
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.term != nil {
		p.term.Resize(cols, rows)
	}

	if p.pty != nil && p.running {
		p.pty.Resize(cols, rows)
	}
}

/* Draws the shell screen, or the part of the history it is scrolled back
   to, with a vertical scrollbar on the right, and places the cursor when
   the panel has focus.
   Parameters:
   - screen: the screen to draw on
   - area: the inner area of the panel
   - focused: true if the panel has focus
 */
func (p *ConsolePanel) Draw(screen tcell.Screen, area Rect, focused bool) {

	if area.W < 2 || area.H < 1 {

		return
	}

	area.W--
	p.resize(area.W, area.H)
	p.mu.Lock()
	term := p.term
	running := p.running
	message := p.message
	p.mu.Unlock()

	if term == nil {
		drawLine(screen, area.X, area.Y, area.W, message, consoleInfoStyle)

		return
	}

	term.Lock()
	cols, rows := term.Size()
	p.histMu.Lock()
	scroll := min(p.scroll, len(p.history))
	first := len(p.history) - scroll

	for y := 0; y < area.H; y++ {
		index := first + y

		if index < len(p.history) {
			drawGlyphs(screen, area.X, area.Y+y, area.W, p.history[index])

			continue
		}

		row := index - len(p.history)

		if row >= rows {
			break
		}

		for x := 0; x < cols && x < area.W; x++ {
			drawGlyph(screen, area.X+x, area.Y+y, term.Cell(x, row))
		}
	}

	drawVScrollbar(screen, area.X+area.W, area.Y, area.H, len(p.history)+rows, first)
	p.histMu.Unlock()
	cursor := term.Cursor()
	cursor.Y += scroll
	cursorVisible := term.CursorVisible()
	term.Unlock()

	if !running && area.H > 0 {
		drawLine(screen, area.X, area.Y+area.H-1, area.W, message, consoleInfoStyle)
	}

	if focused && running && cursorVisible && cursor.X < area.W && cursor.Y < area.H {
		screen.ShowCursor(area.X+cursor.X, area.Y+cursor.Y)
	}
}

/* Draws one terminal cell.
   Parameters:
   - screen: the screen to draw on
   - x: the column of the cell
   - y: the row of the cell
   - glyph: the terminal cell
 */
func drawGlyph(screen tcell.Screen, x, y int, glyph vt10x.Glyph) {
	char := glyph.Char

	if char == 0 {
		char = ' '
	}

	screen.SetContent(x, y, char, nil, glyphStyle(glyph))
}

/* Draws a line of terminal cells, cut to a width.
   Parameters:
   - screen: the screen to draw on
   - x: the column of the first cell
   - y: the row of the line
   - width: the maximum number of cells to draw
   - glyphs: the cells of the line
 */
func drawGlyphs(screen tcell.Screen, x, y, width int, glyphs []vt10x.Glyph) {

	for i := 0; i < width && i < len(glyphs); i++ {
		drawGlyph(screen, x+i, y, glyphs[i])
	}
}

/* Converts the colors and attributes of a terminal cell into a tcell style.
   Parameters:
   - glyph: the terminal cell
   Returns:
   - tcell.Style: the style used to draw the cell
 */
func glyphStyle(glyph vt10x.Glyph) tcell.Style {
	style := tcell.StyleDefault.Foreground(vtColor(glyph.FG)).Background(vtColor(glyph.BG))

	if glyph.Mode&vtAttrBold != 0 {
		style = style.Bold(true)
	}

	if glyph.Mode&vtAttrUnderline != 0 {
		style = style.Underline(true)
	}

	if glyph.Mode&vtAttrItalic != 0 {
		style = style.Italic(true)
	}

	if glyph.Mode&vtAttrBlink != 0 {
		style = style.Blink(true)
	}

	return style
}

/* Converts a vt10x color into a tcell color.
   Parameters:
   - c: the vt10x color: a palette index, an RGB value or a default color
   Returns:
   - tcell.Color: the matching tcell color
 */
func vtColor(c vt10x.Color) tcell.Color {

	if c >= vt10x.DefaultFG {

		return tcell.ColorDefault
	}

	if c < 256 {

		return tcell.PaletteColor(int(c))
	}

	return tcell.NewRGBColor(int32(c>>16&0xff), int32(c>>8&0xff), int32(c&0xff))
}

/* Scrolls the history with Alt+Up/Down/PgUp/PgDn/Home/End and resets the
   console with Ctrl+R. F9 sends Esc to the shell. Other keys return the
   view to the live screen and are sent to the shell, or restart the shell
   on Enter after it exited.
   Parameters:
   - ev: the key event
 */
func (p *ConsolePanel) HandleKey(ev *tcell.EventKey) {

	if p.handleScrollKey(ev) {

		return
	}

	if ctrlLetter(ev) == 'r' {
		p.reset()

		return
	}

	if ev.Key() == tcell.KeyF9 && ev.Modifiers() == tcell.ModNone {
		ev = tcell.NewEventKey(tcell.KeyEsc, 0, tcell.ModNone)
	}

	p.scrollBy(consoleHistoryLines)
	p.mu.Lock()
	running := p.running
	ptty := p.pty
	term := p.term
	p.mu.Unlock()

	if !running {

		if ev.Key() == tcell.KeyEnter {
			p.start()
		}

		return
	}

	appCursor := term.Mode()&vt10x.ModeAppCursor != 0
	data := encodeKey(ev, appCursor)

	if len(data) > 0 {
		ptty.Write(data)
	}
}

/* Types a project command into the shell and runs it. The shell is
   started if it is not running and the view returns to the live screen.
   Parameters:
   - cmd: the command to run
   Returns:
   - string: a message why the command was not sent, empty if it was
 */
func (p *ConsolePanel) RunCommand(cmd ProjectCommand) string {
	p.mu.Lock()
	running := p.running
	p.mu.Unlock()

	if !running {

		if err := p.start(); err != nil {

			return "Cannot start the console: " + err.Error()
		}
	}

	p.mu.Lock()
	ptty := p.pty
	kind := p.shellKind
	pid := 0

	if p.cmd != nil && p.cmd.Process != nil {
		pid = p.cmd.Process.Pid
	}

	p.mu.Unlock()

	if pid != 0 && shellBusy(ptty, pid) {

		return "Console is busy, finish the running program first"
	}

	p.scrollBy(consoleHistoryLines)

	if _, err := ptty.Write([]byte(shellCommandLine(kind, cmd))); err != nil {

		return "Cannot write to the console: " + err.Error()
	}

	return ""
}

/* Ignores mouse clicks; the shell receives only keyboard input.
   Parameters:
   - x: the column of the click
   - y: the row of the click
 */
func (p *ConsolePanel) HandleClick(x, y int) {}

/* Scrolls the history with the mouse wheel.
   Parameters:
   - delta: -1 for up, 1 for down
 */
func (p *ConsolePanel) HandleWheel(delta int) {
	p.scrollBy(delta * wheelLines)
}

/* Called when the console panel gains focus.
 */
func (p *ConsolePanel) Focus() {}

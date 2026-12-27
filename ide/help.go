package ide

import (
	"github.com/gdamore/tcell/v2"
	"github.com/mattn/go-runewidth"
)

// Width of the key column in the help text.
const helpKeyWidth = 29

// Hint shown at the bottom of the Help dialog.
const helpCloseHint = "[ OK ]  Press Enter to close"

// Style of the section headings in the help text.
var helpHeadingStyle = tcell.StyleDefault.Foreground(tcell.ColorYellow).Background(tcell.ColorNavy).Bold(true)

// Style of the key column in the help text.
var helpKeyStyle = tcell.StyleDefault.Foreground(tcell.ColorWhite).Background(tcell.ColorNavy)

// Style of the scrollbar track in the Help dialog.
var helpTrackStyle = tcell.StyleDefault.Foreground(tcell.ColorGray).Background(tcell.ColorNavy)

// Style of the scrollbar thumb in the Help dialog.
var helpThumbStyle = tcell.StyleDefault.Foreground(tcell.ColorSilver).Background(tcell.ColorNavy)

// HelpEntry is one line of the help text: a section heading, a key with
// its description, a paragraph line or an empty line.
type HelpEntry struct {
	// Section heading; when set, the other fields are empty.
	heading string

	// Key or key combination, empty for a paragraph line.
	key string

	// Description of the key, or the text of a paragraph line.
	text string
}

// Content of the Help dialog, in display order.
var helpEntries = []HelpEntry{
	{heading: "Global"},
	{key: "Shift+Tab", text: "Move focus: coding, file, console panel"},
	{key: "Alt+M", text: "Show / hide the coding panel"},
	{key: "Alt+F", text: "Show / hide the file panel"},
	{key: "Alt+C", text: "Show / hide the console panel"},
	{key: "Alt+Enter", text: "Show all three panels"},
	{key: "F9", text: "Show this help"},
	{key: "F12", text: "Show the About dialog"},
	{key: "F10", text: "Close the application (asks YES / NO; NO is preselected)"},
	{key: "Mouse click", text: "Give focus to the clicked panel"},
	{text: "The bottom border shows the keys for focus, help,"},
	{text: "about and quit, and the detected project language"},
	{text: "(Go, C, C++, Java, Rust, Python or JavaScript):"},
	{text: "project files (go.mod, Cargo.toml, pom.xml,"},
	{text: "build.gradle, package.json, pyproject.toml, ...),"},
	{text: "source file extensions or a Makefile in the working"},
	{text: "directory or its src subdirectory decide."},
	{},
	{heading: "File panel"},
	{key: "Up / Down", text: "Select the previous / next entry"},
	{key: "PgUp / PgDn", text: "Move the selection by one page"},
	{key: "Home / End", text: "Select the first / last entry"},
	{key: "Enter", text: "Open the file or enter the directory"},
	{key: "Ctrl+N", text: "Create a new empty file (asks for name)"},
	{key: "Delete", text: "Delete the selected file (asks first)"},
	{key: "Mouse click", text: "Select and open the clicked entry"},
	{key: "Mouse wheel", text: "Scroll"},
	{text: "Text files and empty files open in the editor;"},
	{text: "binary files are not opened. Messages such as"},
	{text: "\"<file> is a binary file\" show below the list."},
	{text: "Only files can be deleted, not directories."},
	{text: "The list refreshes itself every second, so files"},
	{text: "added or deleted elsewhere (for example by a build"},
	{text: "in the console) show up without a key press."},
	{},
	{heading: "Coding panel: moving the cursor"},
	{key: "Arrows", text: "Move the cursor"},
	{key: "Home / End", text: "Start / end of the line"},
	{key: "Alt+Home / Alt+End", text: "Start / end of the file"},
	{key: "PgUp / PgDn", text: "Move the cursor by one page"},
	{key: "Ctrl+G", text: "Go to a line (asks for its number)"},
	{key: "Mouse click", text: "Move the cursor to the clicked position"},
	{key: "Mouse wheel", text: "Scroll"},
	{text: "The bottom border shows the cursor position:"},
	{text: "line / number of lines and column."},
	{},
	{heading: "Coding panel: editing"},
	{key: "Tab", text: "Insert spaces to the next tab stop (4)"},
	{key: "Ctrl+K", text: "Delete the line (or marked lines)"},
	{key: "Ctrl+Z / Ctrl+Y", text: "Undo / redo"},
	{key: "} ) ]", text: "Align with the line of the matching { ( ["},
	{text: "Changes are saved automatically. A file opened"},
	{text: "again keeps its cursor and scroll position."},
	{text: "A file changed on disk by another program (for"},
	{text: "example go fmt in the console) is reloaded;"},
	{text: "Ctrl+Z undoes the reload."},
	{text: "Syntax coloring: Go (*.go), C (*.c, *.h), C++"},
	{text: "(*.cpp, *.hpp; *.h in a C++ project), go.mod,"},
	{text: "Makefile (also GNUmakefile, *.mk), shell scripts"},
	{text: "(*.sh, *.bash), Markdown (*.md), JavaScript"},
	{text: "(*.js, *.mjs, *.cjs, *.jsx), HTML5 (*.html,"},
	{text: "*.htm, with <script> and <style>), CSS (*.css),"},
	{text: "Python (*.py, *.pyw), Rust (*.rs) and Java"},
	{text: "(*.java)."},
	{},
	{heading: "Coding panel: marking and clipboard"},
	{key: "Alt+Arrows", text: "Mark character by character (Up/Down: by line)"},
	{key: "Mouse drag", text: "Mark text"},
	{key: "Ctrl+X / Ctrl+C", text: "Cut / copy the marked text"},
	{key: "Ctrl+V", text: "Paste, replacing the marked text"},
	{text: "Typing replaces the marked text; other cursor"},
	{text: "movement removes the marking."},
	{},
	{heading: "Coding panel: find"},
	{key: "F7", text: "Find"},
	{key: "F8", text: "Find & Replace"},
	{},
	{heading: "Build and run (from any panel)"},
	{key: "F5", text: "Build: make, or go build without a Makefile"},
	{key: "F6", text: "Run: go run ., or the binary built by make"},
	{text: "Without a Makefile or go.mod, F5 builds Rust (cargo"},
	{text: "build, or rustc main.rs) and Java (mvn package,"},
	{text: "gradle build, or javac into build/classes)."},
	{text: "F6 runs Rust (cargo run, or ./main), compiled Java"},
	{text: "(java with the class holding main), Python (main.py,"},
	{text: "app.py or the file with a __main__ guard) and"},
	{text: "Node.js (npm start, the package.json main file or"},
	{text: "index.js)."},
	{text: "The open file is saved first and the command runs"},
	{text: "in the console, which is shown if hidden. F6 moves"},
	{text: "focus to the console so the program can read input."},
	{},
	{heading: "Find and Find & Replace bar"},
	{key: "Typing / Backspace", text: "Edit the field; the search updates live"},
	{key: "Down", text: "Next match"},
	{key: "Up", text: "Previous match"},
	{key: "Tab or mouse click", text: "Switch between Find and Replace"},
	{key: "Enter in Replace", text: "Replace the match and go to the next"},
	{key: "Ctrl+A", text: "Replace all matches"},
	{key: "F7 / F8", text: "Switch to Find / Find & Replace"},
	{key: "Ctrl+Z / Ctrl+Y", text: "Undo / redo"},
	{key: "Esc", text: "Close the bar"},
	{text: "The search ignores case unless the text contains an"},
	{text: "upper case letter. Each replace is one undo step."},
	{},
	{heading: "Console panel"},
	{key: "Alt+Up / Alt+Down", text: "Scroll the history by one line"},
	{key: "Alt+PgUp / Alt+PgDn", text: "Scroll the history by one page"},
	{key: "Alt+Home / Alt+End", text: "Oldest line / back to the prompt"},
	{key: "Mouse wheel", text: "Scroll the history"},
	{key: "Ctrl+R", text: "Reset: close and reopen the console"},
	{key: "Other keys", text: "Go to the shell"},
	{},
	{heading: "Dialogs (quit, new file, delete, go to line)"},
	{key: "Tab, Shift+Tab, Left, Right", text: "Move between the field and buttons"},
	{key: "Enter", text: "Choose the button (OK in the field)"},
	{key: "Y / N", text: "YES / NO in the quit and delete dialogs"},
	{text: "In the quit and delete dialogs NO has focus, so"},
	{text: "Enter alone does not quit or delete."},
	{key: "Esc", text: "NO / CANCEL"},
	{key: "Mouse click", text: "Choose the clicked button"},
	{text: "The button with focus is shown in red."},
	{},
	{heading: "Help and About dialogs"},
	{key: "PgUp / PgDn", text: "Scroll the help by one page"},
	{key: "Up / Down", text: "Scroll the help by one line"},
	{key: "Home / End", text: "Top / bottom of the help"},
	{key: "Mouse wheel", text: "Scroll the help"},
	{key: "Enter or Esc", text: "Close"},
	{},
	{heading: "Terminals"},
	{text: "Some terminals keep keys such as F10, F11 or"},
	{text: "Alt+Enter for themselves; free them in the"},
	{text: "terminal settings if they do not reach codee."},
	{},
	{heading: "PuTTY"},
	{text: "Keep \"Full screen on Alt-Enter\" (Window > Behaviour)"},
	{text: "off for Alt+Enter."},
}

// HelpDialog is the scrollable Help dialog shown over the panels.
type HelpDialog struct {
	// True while the dialog is shown; it takes all key input.
	visible bool

	// Index of the first visible help line.
	top int

	// Number of help lines visible at the last draw, used for paging.
	pageRows int

	// Screen area of the dialog at the last draw, used for the mouse wheel.
	area Rect
}

/* Reports whether the event opens the Help dialog (F9).
   Parameters:
   - ev: the key event to check
   Returns:
   - bool: true if the Help dialog should open
 */
func isHelpKey(ev *tcell.EventKey) bool {

	return ev.Key() == tcell.KeyF9 && ev.Modifiers() == tcell.ModNone
}

/* Shows the dialog scrolled to the top.
 */
func (h *HelpDialog) open() {
	h.visible = true
	h.top = 0
}

/* Scrolls the help text.
   Parameters:
   - delta: the number of lines to move, negative to scroll up
 */
func (h *HelpDialog) scrollBy(delta int) {
	h.top = clamp(h.top+delta, 0, max(0, len(helpEntries)-h.pageRows))
}

/* Processes a key while the dialog is shown: Enter or Esc close it, and
   PgUp/PgDn, Up/Down and Home/End scroll the text.
   Parameters:
   - ev: the key event
 */
func (h *HelpDialog) HandleKey(ev *tcell.EventKey) {
	page := max(1, h.pageRows-1)

	switch ev.Key() {

	case tcell.KeyEnter, tcell.KeyEsc:
		h.visible = false

	case tcell.KeyUp:
		h.scrollBy(-1)

	case tcell.KeyDown:
		h.scrollBy(1)

	case tcell.KeyPgUp:
		h.scrollBy(-page)

	case tcell.KeyPgDn:
		h.scrollBy(page)

	case tcell.KeyHome:
		h.scrollBy(-len(helpEntries))

	case tcell.KeyEnd:
		h.scrollBy(len(helpEntries))
	}
}

/* Scrolls the help text with the mouse wheel.
   Parameters:
   - delta: -1 to scroll up, 1 to scroll down
 */
func (h *HelpDialog) HandleWheel(delta int) {
	h.scrollBy(delta * wheelLines)
}

/* Returns the width of the widest help line.
   Returns:
   - int: the width in cells
 */
func helpTextWidth() int {
	width := runewidth.StringWidth(helpCloseHint)

	for _, entry := range helpEntries {
		lineW := runewidth.StringWidth(entry.heading)

		if entry.key != "" {
			lineW = helpKeyWidth + runewidth.StringWidth(entry.text)
		} else if entry.text != "" {
			lineW = 2 + runewidth.StringWidth(entry.text)
		}

		width = max(width, lineW)
	}

	return width
}

/* Draws the dialog centered on the screen over the panels, with a
   scrollbar when the text does not fit.
   Parameters:
   - screen: the screen to draw on
   - width: the width of the screen
   - height: the height of the screen
 */
func (h *HelpDialog) Draw(screen tcell.Screen, width, height int) {
	box := Rect{W: min(helpTextWidth()+6, width-2), H: min(len(helpEntries)+5, height-2)}
	box.X = (width - box.W) / 2
	box.Y = (height - box.H) / 2
	h.area = box

	if box.W < 8 || box.H < 5 {

		return
	}

	for y := box.Y; y < box.Y+box.H; y++ {

		for x := box.X; x < box.X+box.W; x++ {
			screen.SetContent(x, y, ' ', nil, aboutBoxStyle)
		}
	}

	drawBox(screen, box, aboutBoxStyle)
	drawCentered(screen, box.X+1, box.Y, box.W-2, " Help ", aboutTitleStyle)
	inner := box.inner()
	text := Rect{X: inner.X + 1, Y: inner.Y, W: inner.W - 3, H: inner.H - 2}
	h.pageRows = max(1, text.H)
	h.scrollBy(0)

	for y := 0; y < text.H && h.top+y < len(helpEntries); y++ {
		drawHelpEntry(screen, text.X, text.Y+y, text.W, helpEntries[h.top+y])
	}

	if len(helpEntries) > text.H {
		drawHelpScrollbar(screen, text.X+text.W+1, text.Y, text.H, len(helpEntries), h.top)
	}

	drawCentered(screen, inner.X, inner.Y+inner.H-1, inner.W, helpCloseHint, aboutHintStyle)
}

/* Draws one line of the help text.
   Parameters:
   - screen: the screen to draw on
   - x: the left column of the text
   - y: the row of the line
   - width: the number of cells available
   - entry: the line to draw
 */
func drawHelpEntry(screen tcell.Screen, x, y, width int, entry HelpEntry) {

	if entry.heading != "" {
		drawLine(screen, x, y, width, entry.heading, helpHeadingStyle)

		return
	}

	if entry.key == "" {
		drawLine(screen, x, y, width, "  "+entry.text, aboutTextStyle)

		return
	}

	keyW := min(helpKeyWidth, width)
	drawLine(screen, x, y, keyW, "  "+entry.key, helpKeyStyle)
	drawLine(screen, x+keyW, y, width-keyW, entry.text, aboutTextStyle)
}

/* Draws the vertical scrollbar of the Help dialog in the dialog colors.
   Parameters:
   - screen: the screen to draw on
   - x: the column of the scrollbar
   - y: the top row of the scrollbar
   - height: the length of the scrollbar in cells
   - total: the number of help lines
   - offset: the first visible help line
 */
func drawHelpScrollbar(screen tcell.Screen, x, y, height, total, offset int) {
	start, size := thumb(height, total, offset)

	for i := 0; i < height; i++ {
		char, style := '░', helpTrackStyle

		if i >= start && i < start+size {
			char, style = '█', helpThumbStyle
		}

		screen.SetContent(x, y+i, char, nil, style)
	}
}

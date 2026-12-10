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
	{key: "Shift+Alt+M", text: "Show only the coding panel"},
	{key: "Shift+Alt+F", text: "Show only the file panel"},
	{key: "Shift+Alt+C", text: "Show only the console panel"},
	{key: "Shift+Alt+Enter", text: "Show all three panels"},
	{key: "Ctrl+F1", text: "Show this help"},
	{key: "F12", text: "Show the About dialog"},
	{key: "F10", text: "Close the application (asks YES / NO)"},
	{key: "Mouse click", text: "Give focus to the clicked panel"},
	{text: "The bottom border shows the detected project language"},
	{text: "(Go, C or C++): go.mod, source file extensions or a"},
	{text: "Makefile in the working directory or its src"},
	{text: "subdirectory decide."},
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
	{text: "binary files are not opened. Only files can be"},
	{text: "deleted, not directories."},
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
	{key: "Alt+Up / Alt+Down", text: "Move the line (or marked lines) up / down"},
	{key: "Ctrl+K", text: "Delete the line (or marked lines)"},
	{key: "Ctrl+Z / Ctrl+Y", text: "Undo / redo"},
	{key: "} ) ]", text: "Align with the line of the matching { ( ["},
	{text: "Changes are saved automatically. A file opened"},
	{text: "again keeps its cursor and scroll position."},
	{text: "A file changed on disk by another program (for"},
	{text: "example go fmt in the console) is reloaded;"},
	{text: "Ctrl+Z undoes the reload."},
	{},
	{heading: "Coding panel: marking and clipboard"},
	{key: "Shift+Arrows", text: "Mark character by character (Up/Down: by line)"},
	{key: "Alt+Shift+Left / Right", text: "Mark word by word"},
	{key: "Alt+Shift+Up / Down", text: "Mark word by word to the line above / below"},
	{key: "Mouse drag", text: "Mark text"},
	{key: "Ctrl+X / Ctrl+C", text: "Cut / copy the marked text"},
	{key: "Ctrl+V", text: "Paste, replacing the marked text"},
	{text: "Typing replaces the marked text; other cursor"},
	{text: "movement removes the marking."},
	{},
	{heading: "Coding panel: find, build and run"},
	{key: "F7", text: "Find"},
	{key: "F8", text: "Find & Replace"},
	{key: "F5", text: "Build: make, or go build without a Makefile"},
	{key: "F6", text: "Run: go run ., or the binary built by make"},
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
	{text: "With Caps Lock on, Alt+M, Alt+F and Alt+C act as"},
	{text: "Shift+Alt+M, Shift+Alt+F and Shift+Alt+C."},
	{text: "Most terminals do not report Shift with Enter; there"},
	{text: "Alt+Enter also shows all three panels."},
	{text: "Some terminals keep keys such as F10, F11 or"},
	{text: "Alt+Enter for themselves; free them in the"},
	{text: "terminal settings if they do not reach codee."},
	{},
	{heading: "PuTTY"},
	{text: "With PuTTY's default settings, Ctrl+F1, Shift+Arrows"},
	{text: "and Alt+Shift+Arrows arrive without their modifiers."},
	{text: "In Configuration > Terminal > Keyboard set:"},
	{key: "Function keys and keypad", text: "Xterm 216+ (for Ctrl+F1)"},
	{key: "Shift/Ctrl/Alt with arrows", text: "xterm-style bitmap (for marking)"},
	{text: "Without them, Alt+Shift+Up/Down move the line like"},
	{text: "Alt+Up/Down, because Shift is not reported. Keep"},
	{text: "\"Full screen on Alt-Enter\" (Window > Behaviour) off"},
	{text: "for Shift+Alt+Enter."},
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

/* Reports whether the event opens the Help dialog (Ctrl+F1). Some
   terminals report Ctrl+F1 as F25, so both forms are accepted.
   Parameters:
   - ev: the key event to check
   Returns:
   - bool: true if the Help dialog should open
 */
func isHelpKey(ev *tcell.EventKey) bool {

	if ev.Key() == tcell.KeyF1 && ev.Modifiers() == tcell.ModCtrl {

		return true
	}

	return ev.Key() == tcell.KeyF25 && ev.Modifiers() == tcell.ModNone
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

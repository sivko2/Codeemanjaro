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
	{key: "F1", text: "Show this help"},
	{key: "F8 or Ctrl+I", text: "Show the About dialog"},
	{key: "F10", text: "Close the application (asks YES / NO)"},
	{text: "The bottom border shows the detected project language:"},
	{text: "go.mod, source file extensions or a Makefile in the"},
	{text: "working directory or its src subdirectory decide."},
	{},
	{heading: "File panel"},
	{key: "Up / Down", text: "Select the previous / next entry"},
	{key: "Enter", text: "Open the file or enter the directory"},
	{text: "Text files and empty files open in the editor;"},
	{text: "binary files are not opened."},
	{key: "Ctrl+N", text: "Create a new empty file (asks for name)"},
	{key: "Delete", text: "Delete the selected file (asks first)"},
	{key: "Mouse click", text: "Select and open the clicked entry"},
	{},
	{heading: "Coding panel"},
	{text: "The bottom border shows the cursor position:"},
	{text: "line / number of lines and column."},
	{key: "Arrows", text: "Move the cursor"},
	{key: "PgUp / PgDn", text: "Move the cursor by one page"},
	{key: "Home / End", text: "Start / end of the line"},
	{key: "Ctrl+Home / Ctrl+End", text: "Start / end of the file"},
	{key: "Ctrl+G", text: "Go to a line (asks for its number)"},
	{key: "F5", text: "Build: make, or go build without a Makefile"},
	{key: "F6", text: "Run: go run ., or the binary built by make"},
	{key: "F7", text: "Format: go fmt ./... (Go projects)"},
	{key: "Alt+Up / Alt+Down", text: "Move the line (or marked lines) up / down"},
	{key: "Ctrl+K", text: "Delete the line (or marked lines)"},
	{key: "Tab", text: "Insert spaces to the next tab stop (4)"},
	{key: "} ) ]", text: "Align with the line of the matching { ( ["},
	{key: "Ctrl+Z / Ctrl+Y", text: "Undo / redo"},
	{key: "Ctrl+Arrows", text: "Mark text character by character"},
	{key: "Ctrl+Shift+Left / Right", text: "Mark text word by word"},
	{key: "Ctrl+Shift+Up / Down", text: "Mark word by word to the line above / below"},
	{key: "Mouse drag", text: "Mark text"},
	{key: "Ctrl+X / Ctrl+C", text: "Cut / copy the marked text"},
	{key: "Ctrl+V", text: "Paste, replacing the marked text"},
	{key: "F3", text: "Find"},
	{key: "F4", text: "Find & Replace"},
	{key: "Shift+F3", text: "Previous match of the last search"},
	{key: "Mouse click", text: "Move the cursor to the clicked position"},
	{key: "Mouse wheel", text: "Scroll"},
	{text: "Changes are saved automatically. A file opened again"},
	{text: "keeps its cursor and scroll position. A file changed"},
	{text: "on disk (for example by F7) is reloaded; Ctrl+Z undoes it."},
	{text: "Typing }, ) or ] at the start of a line (only"},
	{text: "spaces before it) aligns the line with the line"},
	{text: "of the matching {, ( or [."},
	{},
	{heading: "Find and Find & Replace bar"},
	{key: "Typing / Backspace", text: "Edit the field; the search updates live"},
	{key: "Enter, Down, F3", text: "Next match"},
	{key: "Shift+Enter, Up, Shift+F3", text: "Previous match"},
	{key: "Tab or mouse click", text: "Switch between Find and Replace"},
	{key: "Enter in Replace", text: "Replace the match and go to the next"},
	{key: "Ctrl+A", text: "Replace all matches"},
	{key: "F4", text: "Switch from Find to Find & Replace"},
	{key: "Esc", text: "Close the bar"},
	{text: "The search ignores case unless the text contains an"},
	{text: "upper case letter. Each replace is one undo step."},
	{},
	{heading: "Console panel"},
	{key: "Alt+Up / Alt+Down", text: "Scroll the history by one line"},
	{key: "Alt+PgUp / Alt+PgDn", text: "Scroll the history by one page"},
	{key: "Alt+Home / Alt+End", text: "Oldest line / back to the prompt"},
	{key: "Mouse wheel", text: "Scroll the history"},
	{key: "F9", text: "Send Esc to the shell"},
	{key: "Ctrl+R", text: "Reset: close and reopen the console"},
	{key: "Other keys", text: "Go to the shell"},
	{},
	{heading: "Dialogs (quit, new file, go to line)"},
	{key: "Tab / Left / Right", text: "Move between the field and buttons"},
	{key: "Enter", text: "Choose the button (OK in the field)"},
	{key: "Y / N", text: "YES / NO in the quit dialog"},
	{key: "Esc", text: "NO / CANCEL"},
	{text: "The button with focus is shown in red."},
	{},
	{heading: "Help dialog"},
	{key: "Alt+Up / Alt+Down", text: "Scroll by one line"},
	{key: "PgUp / PgDn", text: "Scroll by one page"},
	{key: "Mouse wheel", text: "Scroll"},
	{key: "Enter or Esc", text: "Close"},
	{},
	{heading: "Note"},
	{text: "Many terminals send Ctrl+I as Tab. Where they cannot"},
	{text: "be told apart, use F8 for the About dialog."},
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

/* Reports whether the event opens the Help dialog (F1).
   Parameters:
   - ev: the key event to check
   Returns:
   - bool: true if the Help dialog should open
 */
func isHelpKey(ev *tcell.EventKey) bool {

	if ev.Key() == tcell.KeyF1 && ev.Modifiers() == tcell.ModNone {

		return true
	}

	return false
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
   Alt+Up/Down, Up/Down, PgUp/PgDn and Home/End scroll the text.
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

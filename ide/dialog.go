package ide

import (
	"unicode"

	"github.com/gdamore/tcell/v2"
	"github.com/mattn/go-runewidth"
)

// Style of a dialog button that does not have focus.
var dialogButtonStyle = tcell.StyleDefault.Foreground(tcell.ColorBlack).Background(tcell.ColorDarkGray)

// Style of the dialog button that has focus.
var dialogFocusButtonStyle = tcell.StyleDefault.Foreground(tcell.ColorBlack).Background(tcell.ColorWhite).Bold(true)

// Style of the input field of a dialog.
var dialogFieldStyle = tcell.StyleDefault.Foreground(tcell.ColorWhite).Background(tcell.ColorBlack)

// Style of the error message of a dialog.
var dialogErrorStyle = tcell.StyleDefault.Foreground(tcell.ColorRed).Background(tcell.ColorNavy).Bold(true)

// Minimum width of the input field of a dialog in cells.
const dialogFieldWidth = 40

// Dialog is a modal popup with a message, an optional single line input
// field and a row of buttons, such as YES / NO or OK / CANCEL. While it is
// shown it takes all key input.
type Dialog struct {
	// True while the dialog is shown.
	visible bool

	// Text on the top border of the dialog.
	title string

	// Message or prompt shown above the input field and the buttons.
	message string

	// True if the dialog has an input field.
	input bool

	// Text of the input field.
	text []rune

	// Labels of the buttons from left to right; the last one cancels.
	buttons []string

	// Element with focus: -1 for the input field, otherwise a button index.
	focus int

	// Error message shown below the input field, empty if none.
	errMsg string

	// Function called when a button is chosen, with the button index and
	// the text of the input field. It returns an error message that keeps
	// the dialog open, or an empty string to close it.
	onButton func(button int, text string) string

	// Screen area of the input field at the last draw, used for mouse clicks.
	fieldArea Rect

	// Screen areas of the buttons at the last draw, used for mouse clicks.
	buttonAreas []Rect
}

/* Shows a dialog that asks a question and offers buttons.
   Parameters:
   - title: the text on the top border
   - message: the question
   - buttons: the button labels; the first one has focus, the last one cancels
   - onButton: the function called with the chosen button index
 */
func (d *Dialog) openConfirm(title, message string, buttons []string, onButton func(button int, text string) string) {
	*d = Dialog{visible: true, title: title, message: message, buttons: buttons, onButton: onButton}
}

/* Shows a dialog that asks for a line of text with OK and CANCEL buttons.
   Parameters:
   - title: the text on the top border
   - message: the prompt
   - text: the initial text of the input field
   - onOK: the function called with the entered text when OK is chosen; it returns an error message that keeps the dialog open, or an empty string to close it
 */
func (d *Dialog) openInput(title, message, text string, onOK func(text string) string) {
	*d = Dialog{
		visible: true,
		title:   title,
		message: message,
		input:   true,
		text:    []rune(text),
		buttons: []string{"OK", "CANCEL"},
		focus:   -1,
		onButton: func(button int, text string) string {

			if button != 0 {

				return ""
			}

			return onOK(text)
		},
	}
}

/* Chooses a button: calls the dialog function and closes the dialog unless
   the function returns an error message.
   Parameters:
   - button: the index of the chosen button
 */
func (d *Dialog) choose(button int) {
	errMsg := ""

	if d.onButton != nil {
		errMsg = d.onButton(button, string(d.text))
	}

	if errMsg != "" {
		d.errMsg = errMsg

		return
	}

	d.visible = false
}

/* Moves focus to the next or previous element: the input field and the
   buttons.
   Parameters:
   - step: 1 to move forward, -1 to move backward
 */
func (d *Dialog) moveFocus(step int) {
	first := 0

	if d.input {
		first = -1
	}

	count := len(d.buttons) - first
	d.focus = (d.focus-first+step+count)%count + first
}

/* Processes a key while the dialog is shown. Tab, Shift+Tab, Left and
   Right move focus, Enter chooses the button with focus (OK in the input
   field), Esc chooses the last button. Without an input field, the first
   letter of a button chooses it.
   Parameters:
   - ev: the key event
   - pasting: true while pasted text is received; Enter is then ignored
 */
func (d *Dialog) HandleKey(ev *tcell.EventKey, pasting bool) {
	d.errMsg = ""

	switch ev.Key() {

	case tcell.KeyEsc:
		d.choose(len(d.buttons) - 1)

	case tcell.KeyEnter:

		if pasting {

			return
		}

		d.choose(max(0, d.focus))

	case tcell.KeyTab, tcell.KeyRight:

		if ev.Key() == tcell.KeyTab && ev.Modifiers()&tcell.ModShift != 0 {
			d.moveFocus(-1)

			return
		}

		d.moveFocus(1)

	case tcell.KeyBacktab, tcell.KeyLeft:
		d.moveFocus(-1)

	case tcell.KeyBackspace, tcell.KeyBackspace2:

		if d.input && d.focus < 0 && len(d.text) > 0 {
			d.text = d.text[:len(d.text)-1]
		}

	case tcell.KeyRune:

		if ev.Modifiers()&(tcell.ModCtrl|tcell.ModAlt) != 0 {

			return
		}

		if d.input {
			d.focus = -1
			d.text = append(d.text, ev.Rune())

			return
		}

		d.chooseByLetter(ev.Rune())
	}
}

/* Chooses the button whose label starts with a letter, ignoring case.
   Parameters:
   - r: the typed letter
 */
func (d *Dialog) chooseByLetter(r rune) {
	letter := unicode.ToLower(r)

	for i, label := range d.buttons {

		if label != "" && unicode.ToLower([]rune(label)[0]) == letter {
			d.choose(i)

			return
		}
	}
}

/* Handles a left mouse click: a click on a button chooses it, a click on
   the input field gives it focus.
   Parameters:
   - x: the column of the click
   - y: the row of the click
 */
func (d *Dialog) HandleClick(x, y int) {

	if d.input && d.fieldArea.contains(x, y) {
		d.focus = -1

		return
	}

	for i, area := range d.buttonAreas {

		if area.contains(x, y) {
			d.focus = i
			d.choose(i)

			return
		}
	}
}

/* Draws the dialog centered on the screen over the panels.
   Parameters:
   - screen: the screen to draw on
   - width: the width of the screen
   - height: the height of the screen
 */
func (d *Dialog) Draw(screen tcell.Screen, width, height int) {
	buttonsW := 0

	for _, label := range d.buttons {
		buttonsW += runewidth.StringWidth(label) + 6
	}

	contentW := max(runewidth.StringWidth(d.message), buttonsW, runewidth.StringWidth(d.title)+4)
	rows := 3

	if d.input {
		contentW = max(contentW, dialogFieldWidth)
		rows += 3
	}

	box := Rect{W: min(contentW+6, width), H: min(rows+4, height)}
	box.X = (width - box.W) / 2
	box.Y = (height - box.H) / 2
	d.fieldArea = Rect{}
	d.buttonAreas = nil

	if box.W < 8 || box.H < 5 {

		return
	}

	for y := box.Y; y < box.Y+box.H; y++ {

		for x := box.X; x < box.X+box.W; x++ {
			screen.SetContent(x, y, ' ', nil, aboutBoxStyle)
		}
	}

	drawBox(screen, box, aboutBoxStyle)
	drawCentered(screen, box.X+1, box.Y, box.W-2, " "+d.title+" ", aboutTitleStyle)
	inner := box.inner()
	content := Rect{X: inner.X + 2, Y: inner.Y + 1, W: inner.W - 4, H: inner.H - 2}
	y := content.Y
	drawLine(screen, content.X, y, content.W, d.message, aboutTextStyle)
	y += 2

	if d.input {
		d.fieldArea = Rect{X: content.X, Y: y, W: content.W, H: 1}
		d.drawField(screen)
		drawLine(screen, content.X, y+1, content.W, d.errMsg, dialogErrorStyle)
		y += 3
	} else if d.errMsg != "" {
		drawLine(screen, content.X, y-1, content.W, d.errMsg, dialogErrorStyle)
	}

	d.drawButtons(screen, content.X+(content.W-buttonsW)/2, y)
}

/* Draws the input field and shows the cursor in it when it has focus.
 */
func (d *Dialog) drawField(screen tcell.Screen) {
	area := d.fieldArea
	shown := d.text

	for len(shown) > 0 && runewidth.StringWidth(string(shown)) > area.W-1 {
		shown = shown[1:]
	}

	drawLine(screen, area.X, area.Y, area.W, string(shown), dialogFieldStyle)

	if d.focus < 0 {
		screen.ShowCursor(area.X+runewidth.StringWidth(string(shown)), area.Y)
	}
}

/* Draws the buttons in one row and remembers their areas.
   Parameters:
   - screen: the screen to draw on
   - x: the column of the first button
   - y: the row of the buttons
 */
func (d *Dialog) drawButtons(screen tcell.Screen, x, y int) {

	for i, label := range d.buttons {
		text := "[ " + label + " ]"
		style := dialogButtonStyle

		if i == d.focus {
			style = dialogFocusButtonStyle
		}

		w := runewidth.StringWidth(text)
		drawText(screen, x+1, y, text, style)
		d.buttonAreas = append(d.buttonAreas, Rect{X: x + 1, Y: y, W: w, H: 1})
		x += w + 2
	}
}

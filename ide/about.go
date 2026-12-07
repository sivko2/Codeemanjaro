package ide

import (
	"github.com/gdamore/tcell/v2"
	"github.com/mattn/go-runewidth"
)

// Short description of the application shown in the About dialog.
const appDescription = "Terminal IDE"

// Copyright notice shown in the About dialog.
const appCopyright = "Copyright © Pronic Apps, Roman Verhovsek s.p."

// Label of the only button of the About dialog.
const aboutCloseButton = "[ CLOSE ]"

// Style of the About dialog frame and background.
var aboutBoxStyle = tcell.StyleDefault.Foreground(tcell.ColorYellow).Background(tcell.ColorNavy)

// Style of the title line of the About dialog.
var aboutTitleStyle = tcell.StyleDefault.Foreground(tcell.ColorWhite).Background(tcell.ColorNavy).Bold(true)

// Style of the text lines of the About dialog.
var aboutTextStyle = tcell.StyleDefault.Foreground(tcell.ColorSilver).Background(tcell.ColorNavy)

// Style of the close hint shown at the bottom of the Help dialog.
var aboutHintStyle = tcell.StyleDefault.Foreground(tcell.ColorBlack).Background(tcell.ColorSilver)

/* Reports whether the event opens the About dialog (Shift+F1 or Ctrl+I).
   Some terminals report Shift+F1 as F13. Most terminals send Ctrl+I as
   the same byte as Tab, so it can only be told apart where the terminal
   reports the Ctrl modifier (for example Windows Terminal or terminals
   with the kitty keyboard protocol).
   Parameters:
   - ev: the key event to check
   Returns:
   - bool: true if the About dialog should open
 */
func isAboutKey(ev *tcell.EventKey) bool {

	if ev.Key() == tcell.KeyF1 && ev.Modifiers() == tcell.ModShift {

		return true
	}

	if ev.Key() == tcell.KeyF13 && ev.Modifiers() == tcell.ModNone {

		return true
	}

	return ctrlLetter(ev) == 'i'
}

/* Reports whether the event closes the About dialog (Enter or Esc).
   Parameters:
   - ev: the key event to check
   Returns:
   - bool: true if the About dialog should close
 */
func isAboutCloseKey(ev *tcell.EventKey) bool {

	return ev.Key() == tcell.KeyEnter || ev.Key() == tcell.KeyEsc
}

/* Draws the About dialog centered on the screen over the panels.
   Parameters:
   - screen: the screen to draw on
   - width: the width of the screen
   - height: the height of the screen
   Returns:
   - Rect: the screen area of the CLOSE button, empty if it is not shown
 */
func drawAbout(screen tcell.Screen, width, height int) Rect {
	type aboutLine struct {
		text  string
		style tcell.Style
	}

	lines := []aboutLine{
		{appTitle(), aboutTitleStyle},
		{"", aboutTextStyle},
		{appDescription, aboutTextStyle},
		{"", aboutTextStyle},
		{appCopyright, aboutTextStyle},
		{"", aboutTextStyle},
		{aboutCloseButton, dialogFocusButtonStyle},
	}

	textW := 0

	for _, line := range lines {
		textW = max(textW, runewidth.StringWidth(line.text))
	}

	box := Rect{W: min(textW+6, width), H: min(len(lines)+4, height)}
	box.X = (width - box.W) / 2
	box.Y = (height - box.H) / 2

	if box.W < 3 || box.H < 3 {

		return Rect{}
	}

	for y := box.Y; y < box.Y+box.H; y++ {

		for x := box.X; x < box.X+box.W; x++ {
			screen.SetContent(x, y, ' ', nil, aboutBoxStyle)
		}
	}

	drawBox(screen, box, aboutBoxStyle)
	drawCentered(screen, box.X+1, box.Y, box.W-2, " About ", aboutTitleStyle)
	inner := box.inner()
	button := Rect{}

	for i, line := range lines {
		y := inner.Y + 1 + i

		if y >= inner.Y+inner.H {
			break
		}

		drawCentered(screen, inner.X, y, inner.W, line.text, line.style)

		if line.text == aboutCloseButton {
			w := min(runewidth.StringWidth(line.text), inner.W)
			button = Rect{X: inner.X + (inner.W-w)/2, Y: y, W: w, H: 1}
		}
	}

	return button
}

package ide

import (
	"github.com/gdamore/tcell/v2"
	"github.com/mattn/go-runewidth"
)

// Style of the border of a panel without focus.
var panelBorderStyle = tcell.StyleDefault.Foreground(tcell.ColorGray)

// Style of the border of the panel with focus.
var focusBorderStyle = tcell.StyleDefault.Foreground(tcell.ColorYellow).Bold(true)

// Style of the title of a panel without focus.
var panelTitleStyle = tcell.StyleDefault.Foreground(tcell.ColorSilver)

// Style of the title of the panel with focus.
var focusTitleStyle = tcell.StyleDefault.Foreground(tcell.ColorYellow).Bold(true)

// Rect is a rectangular area of the screen measured in cells.
type Rect struct {
	// Column of the left edge.
	X int

	// Row of the top edge.
	Y int

	// Width in cells.
	W int

	// Height in cells.
	H int
}

/* Returns the area inside a one cell wide border.
   Returns:
   - Rect: the inner area, with zero size if nothing fits
 */
func (r Rect) inner() Rect {
	in := Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: r.H - 2}

	if in.W < 0 {
		in.W = 0
	}

	if in.H < 0 {
		in.H = 0
	}

	return in
}

// Panel is one of the areas of the main screen.
type Panel interface {
	// Title returns the text shown on the top border of the panel.
	Title() string

	// Draw renders the panel content into the given inner area.
	Draw(screen tcell.Screen, area Rect, focused bool)

	// HandleKey processes a key event while the panel has focus.
	HandleKey(ev *tcell.EventKey)

	// Focus is called when the panel gains focus.
	Focus()

	// HandleClick processes a left mouse click at a screen position while the panel has focus.
	HandleClick(x, y int)

	// HandleWheel processes a mouse wheel step over the panel; -1 is up, 1 is down.
	HandleWheel(delta int)
}

// StatusPanel is a panel that shows a short status, such as the cursor
// position, on the right side of its bottom border.
type StatusPanel interface {
	// Status returns the text shown on the bottom border, empty for none.
	Status() string
}

/* Reports whether a screen position lies within the area.
   Parameters:
   - x: the column of the position
   - y: the row of the position
   Returns:
   - bool: true if the position is inside the area
 */
func (r Rect) contains(x, y int) bool {

	return x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H
}

/* Draws a panel with its border, title and content.
   Parameters:
   - screen: the screen to draw on
   - panel: the panel to draw
   - area: the outer area of the panel including the border
   - focused: true if the panel has focus
 */
func drawPanel(screen tcell.Screen, panel Panel, area Rect, focused bool) {

	if area.W < 2 || area.H < 2 {

		return
	}

	borderStyle := panelBorderStyle
	titleStyle := panelTitleStyle

	if focused {
		borderStyle = focusBorderStyle
		titleStyle = focusTitleStyle
	}

	drawBox(screen, area, borderStyle)
	title := runewidth.Truncate(" "+panel.Title()+" ", area.W-4, "…")
	drawText(screen, area.X+2, area.Y, title, titleStyle)

	if status, ok := panel.(StatusPanel); ok {
		drawStatus(screen, area, status.Status(), titleStyle)
	}

	panel.Draw(screen, area.inner(), focused)
}

/* Draws a status text right-aligned on the bottom border of a panel. It
   is left out if it does not fit.
   Parameters:
   - screen: the screen to draw on
   - area: the outer area of the panel including the border
   - status: the text to draw, empty for none
   - style: the style of the text
 */
func drawStatus(screen tcell.Screen, area Rect, status string, style tcell.Style) {

	if status == "" {

		return
	}

	text := " " + status + " "
	w := runewidth.StringWidth(text)

	if w > area.W-4 {

		return
	}

	drawText(screen, area.X+area.W-2-w, area.Y+area.H-1, text, style)
}

/* Draws a single line box along the edges of the area.
   Parameters:
   - screen: the screen to draw on
   - area: the area whose edges are drawn
   - style: the style of the box lines
 */
func drawBox(screen tcell.Screen, area Rect, style tcell.Style) {
	right := area.X + area.W - 1
	bottom := area.Y + area.H - 1

	for x := area.X + 1; x < right; x++ {
		screen.SetContent(x, area.Y, tcell.RuneHLine, nil, style)
		screen.SetContent(x, bottom, tcell.RuneHLine, nil, style)
	}

	for y := area.Y + 1; y < bottom; y++ {
		screen.SetContent(area.X, y, tcell.RuneVLine, nil, style)
		screen.SetContent(right, y, tcell.RuneVLine, nil, style)
	}

	screen.SetContent(area.X, area.Y, tcell.RuneULCorner, nil, style)
	screen.SetContent(right, area.Y, tcell.RuneURCorner, nil, style)
	screen.SetContent(area.X, bottom, tcell.RuneLLCorner, nil, style)
	screen.SetContent(right, bottom, tcell.RuneLRCorner, nil, style)
}

/* Draws text starting at the given position without any clipping.
   Parameters:
   - screen: the screen to draw on
   - x: the starting column
   - y: the row
   - text: the text to draw
   - style: the style of the text
   Returns:
   - int: the column after the last drawn cell
 */
func drawText(screen tcell.Screen, x, y int, text string, style tcell.Style) int {

	for _, r := range text {
		screen.SetContent(x, y, r, nil, style)
		x += runewidth.RuneWidth(r)
	}

	return x
}

/* Draws text clipped to the given width and fills the rest of the width
   with spaces in the same style.
   Parameters:
   - screen: the screen to draw on
   - x: the starting column
   - y: the row
   - width: the number of cells available
   - text: the text to draw
   - style: the style of the text and the fill
 */
func drawLine(screen tcell.Screen, x, y, width int, text string, style tcell.Style) {

	if width <= 0 {

		return
	}

	text = runewidth.Truncate(text, width, "…")
	end := drawText(screen, x, y, text, style)

	for ; end < x+width; end++ {
		screen.SetContent(end, y, ' ', nil, style)
	}
}

/* Draws text horizontally centered within the given width, truncating it
   if it does not fit.
   Parameters:
   - screen: the screen to draw on
   - x: the left column of the available space
   - y: the row
   - width: the number of cells available
   - text: the text to draw
   - style: the style of the text
 */
func drawCentered(screen tcell.Screen, x, y, width int, text string, style tcell.Style) {

	if width <= 0 {

		return
	}

	text = runewidth.Truncate(text, width, "…")
	drawText(screen, x+(width-runewidth.StringWidth(text))/2, y, text, style)
}

/* Draws a vertical scrollbar with a track and a thumb.
   Parameters:
   - screen: the screen to draw on
   - x: the column of the scrollbar
   - y: the top row of the scrollbar
   - height: the length of the scrollbar in cells
   - total: the length of the content
   - offset: the first visible position of the content
 */
func drawVScrollbar(screen tcell.Screen, x, y, height, total, offset int) {
	start, size := thumb(height, total, offset)

	for i := 0; i < height; i++ {
		char, style := '░', scrollTrackStyle

		if i >= start && i < start+size {
			char, style = '█', scrollThumbStyle
		}

		screen.SetContent(x, y+i, char, nil, style)
	}
}

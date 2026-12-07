package ide

import (
	"fmt"
	"unicode"

	"github.com/gdamore/tcell/v2"
	"github.com/mattn/go-runewidth"
)

// FindMode tells whether the find bar of the coding panel is shown and
// which fields it contains.
type FindMode int

// Modes of the find bar.
const (
	// The find bar is hidden.
	findClosed FindMode = iota

	// Only the search field is shown (Find).
	findOnly

	// The search and replacement fields are shown (Find & Replace).
	findReplace
)

// FindField identifies the input field of the find bar that receives typed text.
type FindField int

// Input fields of the find bar.
const (
	// The field with the searched text.
	fieldFind FindField = iota

	// The field with the replacement text.
	fieldReplace
)

// FindBar is the state of the Find and Find & Replace bar shown at the
// bottom of the coding panel.
type FindBar struct {
	// Current mode; findClosed if the bar is hidden.
	mode FindMode

	// Field that receives typed text.
	field FindField

	// Searched text.
	query []rune

	// Text that replaces the found text.
	replacement []rune

	// Line of the cursor when the bar was opened; typing searches from there.
	originRow int

	// Character index of the cursor when the bar was opened.
	originCol int

	// Result of the last replace action, shown instead of the match count; empty if none.
	message string

	// Screen row of the search field at the last draw, -1 if not drawn.
	findRow int

	// Screen row of the replacement field at the last draw, -1 if not drawn.
	replaceRow int
}

// Style of the labels of the find bar.
var findLabelStyle = tcell.StyleDefault.Foreground(tcell.ColorYellow)

// Style of an input field of the find bar that does not receive typed text.
var findFieldStyle = tcell.StyleDefault.Foreground(tcell.ColorWhite).Background(tcell.ColorDarkSlateGray)

// Style of the input field of the find bar that receives typed text.
var findActiveFieldStyle = tcell.StyleDefault.Foreground(tcell.ColorWhite).Background(tcell.ColorNavy)

// Style of the match count and hints of the find bar.
var findStatusStyle = tcell.StyleDefault.Foreground(tcell.ColorSilver)

// Style of the matches of the searched text in the editor.
var matchStyle = tcell.StyleDefault.Foreground(tcell.ColorBlack).Background(tcell.ColorOlive)

// Style of the match at the cursor in the editor.
var currentMatchStyle = tcell.StyleDefault.Foreground(tcell.ColorBlack).Background(tcell.ColorYellow)

// Label of the search field.
const findLabel = " Find:    "

// Label of the replacement field.
const replaceLabel = " Replace: "

// Hints shown right of the replacement field.
const replaceHints = "Enter Replace │ Ctrl+A All"

/* Reports whether a search ignores case. The search is case-insensitive
   unless the searched text contains an upper case letter (smart case).
   Parameters:
   - query: the searched text
   Returns:
   - bool: true if the case is ignored
 */
func ignoresCase(query []rune) bool {

	for _, r := range query {

		if unicode.IsUpper(r) {

			return false
		}
	}

	return true
}

/* Reports whether the searched text occurs in a line at a character index.
   Parameters:
   - line: the line to check
   - col: the character index where the match must start
   - query: the searched text, not empty
   - fold: true to ignore case
   Returns:
   - bool: true if the text matches at the index
 */
func matchAt(line []rune, col int, query []rune, fold bool) bool {

	if col < 0 || col+len(query) > len(line) {

		return false
	}

	for i, q := range query {
		r := line[col+i]

		if fold {
			r = unicode.ToLower(r)
			q = unicode.ToLower(q)
		}

		if r != q {

			return false
		}
	}

	return true
}

/* Returns the start indexes of the non-overlapping matches in a line.
   Parameters:
   - line: the line to search
   - query: the searched text, not empty
   - fold: true to ignore case
   Returns:
   - []int: the character indexes where matches start, in ascending order
 */
func lineMatches(line []rune, query []rune, fold bool) []int {
	var starts []int

	for col := 0; col+len(query) <= len(line); {

		if matchAt(line, col, query, fold) {
			starts = append(starts, col)
			col += len(query)

			continue
		}

		col++
	}

	return starts
}

/* Finds the nearest match of the searched text starting at a position and
   wrapping around the end or start of the file.
   Parameters:
   - row: the line where the search starts
   - col: the character index where the search starts; a match may start exactly there
   - forward: true to search towards the end of the file, false towards the start
   Returns:
   - int: the line of the match
   - int: the character index of the match
   - bool: false if the text does not occur in the file
 */
func (p *CodingPanel) search(row, col int, forward bool) (int, int, bool) {
	query := p.find.query
	fold := ignoresCase(query)
	count := len(p.lines)

	if len(query) == 0 {

		return 0, 0, false
	}

	for i := 0; i <= count; i++ {

		if forward {
			r := (row + i) % count
			line := p.lines[r]
			start, end := 0, len(line)-len(query)

			if i == 0 {
				start = col
			}

			if i == count {
				end = min(end, col-1)
			}

			for c := max(start, 0); c <= end; c++ {

				if matchAt(line, c, query, fold) {

					return r, c, true
				}
			}

			continue
		}

		r := ((row-i)%count + count) % count
		line := p.lines[r]
		start, low := len(line)-len(query), 0

		if i == 0 {
			start = min(start, col)
		}

		if i == count {
			low = col + 1
		}

		for c := start; c >= max(low, 0); c-- {

			if matchAt(line, c, query, fold) {

				return r, c, true
			}
		}
	}

	return 0, 0, false
}

/* Moves the cursor to the nearest match of the searched text.
   Parameters:
   - row: the line where the search starts
   - col: the character index where the search starts; a match may start exactly there
   - forward: true to search towards the end of the file, false towards the start
 */
func (p *CodingPanel) findFrom(row, col int, forward bool) {
	r, c, ok := p.search(row, col, forward)

	if !ok {

		return
	}

	p.row = r
	p.col = c
	p.wantCol = visualColumn(p.lines[r], c)
	p.lastEdit = editNone
}

/* Moves the cursor to the next match after the cursor.
 */
func (p *CodingPanel) findNext() {
	p.find.message = ""
	p.findFrom(p.row, p.col+1, true)
}

/* Moves the cursor to the previous match before the cursor.
 */
func (p *CodingPanel) findPrevious() {
	p.find.message = ""
	p.findFrom(p.row, p.col-1, false)
}

/* Opens the find bar or switches its mode. Typing then searches from the
   cursor position at the time the bar was opened.
   Parameters:
   - mode: findOnly for Find, findReplace for Find & Replace
 */
func (p *CodingPanel) openFind(mode FindMode) {

	if p.find.mode == findClosed {
		p.find.originRow = p.row
		p.find.originCol = p.col
	}

	p.find.mode = mode
	p.find.field = fieldFind
	p.find.message = ""
	p.lastEdit = editNone
	p.clearSelection()
}

/* Hides the find bar and returns typed keys to the editor.
 */
func (p *CodingPanel) closeFind() {
	p.find.mode = findClosed
	p.find.message = ""
}

/* Returns the number of screen rows the find bar takes.
   Returns:
   - int: 0 if closed, 1 for Find, 2 for Find & Replace
 */
func (p *CodingPanel) findBarRows() int {

	switch p.find.mode {

	case findOnly:

		return 1

	case findReplace:

		return 2
	}

	return 0
}

/* Processes a key while the find bar is open.
   Parameters:
   - ev: the key event
 */
func (p *CodingPanel) handleFindKey(ev *tcell.EventKey) {
	shift := ev.Modifiers()&tcell.ModShift != 0

	if isReplaceKey(ev) {
		p.openFind(findReplace)

		return
	}

	switch ctrlLetter(ev) {

	case 'a':

		if p.find.mode == findReplace {
			p.replaceAll()
		}

		return

	case 'z':
		p.undo()
		p.find.message = ""

		return

	case 'y':
		p.redo()
		p.find.message = ""

		return
	}

	switch ev.Key() {

	case tcell.KeyEsc:
		p.closeFind()

	case tcell.KeyTab, tcell.KeyBacktab:

		if p.find.mode == findReplace {
			p.find.field = 1 - p.find.field
		}

	case tcell.KeyEnter:

		if p.pasting {

			return
		}

		if p.find.field == fieldReplace {
			p.replaceCurrent()

			return
		}

		if shift {
			p.findPrevious()

			return
		}

		p.findNext()

	case tcell.KeyDown, tcell.KeyF3:

		if ev.Key() == tcell.KeyF3 && shift {
			p.findPrevious()

			return
		}

		p.findNext()

	case tcell.KeyUp, tcell.KeyF15:
		p.findPrevious()

	case tcell.KeyBackspace, tcell.KeyBackspace2:
		p.editFindField(func(text []rune) []rune {

			if len(text) == 0 {

				return text
			}

			return text[:len(text)-1]
		})

	case tcell.KeyRune:

		if ev.Modifiers()&(tcell.ModCtrl|tcell.ModAlt) == 0 {
			r := ev.Rune()
			p.editFindField(func(text []rune) []rune {

				return append(text, r)
			})
		}
	}
}

/* Changes the text of the field that receives typed text. A change of the
   searched text searches again from where the bar was opened.
   Parameters:
   - edit: the function returning the new text of the field from the old one
 */
func (p *CodingPanel) editFindField(edit func([]rune) []rune) {
	p.find.message = ""

	if p.find.field == fieldReplace {
		p.find.replacement = edit(p.find.replacement)

		return
	}

	p.find.query = edit(p.find.query)
	p.findFrom(p.find.originRow, p.find.originCol, true)
}

/* Replaces the match at the cursor and moves to the next match. If the
   cursor is not at a match, only moves to the next match.
 */
func (p *CodingPanel) replaceCurrent() {
	query := p.find.query
	p.find.message = ""

	if len(query) == 0 {

		return
	}

	line := p.lines[p.row]

	if !matchAt(line, p.col, query, ignoresCase(query)) {
		p.findFrom(p.row, p.col, true)

		return
	}

	p.beginEdit(editReplace)
	next := append([]rune{}, line[:p.col]...)
	next = append(next, p.find.replacement...)
	next = append(next, line[p.col+len(query):]...)
	p.lines[p.row] = next
	p.changed()
	p.lastEdit = editNone
	p.findFrom(p.row, p.col+len(p.find.replacement), true)
}

/* Replaces all matches in the file as a single undo step.
 */
func (p *CodingPanel) replaceAll() {
	query := p.find.query

	if len(query) == 0 {

		return
	}

	fold := ignoresCase(query)
	lines := make([][]rune, len(p.lines))
	count := 0

	for i, line := range p.lines {
		starts := lineMatches(line, query, fold)

		if len(starts) == 0 {
			lines[i] = line

			continue
		}

		var next []rune
		last := 0

		for _, start := range starts {
			next = append(next, line[last:start]...)
			next = append(next, p.find.replacement...)
			last = start + len(query)
		}

		lines[i] = append(next, line[last:]...)
		count += len(starts)
	}

	if count == 0 {
		p.find.message = "No matches"

		return
	}

	p.beginEdit(editReplace)
	p.lines = lines
	p.col = min(p.col, len(p.lines[p.row]))
	p.wantCol = visualColumn(p.lines[p.row], p.col)
	p.lineStates = nil
	p.changed()
	p.lastEdit = editNone
	p.find.message = fmt.Sprintf("Replaced %d", count)
}

/* Returns the text describing the search result: the position of the
   match at the cursor and the number of matches.
   Returns:
   - string: e.g. "2 of 5", "1 match", "5 matches" or "No matches"; empty if nothing is searched
 */
func (p *CodingPanel) matchStatus() string {

	if p.find.message != "" {

		return p.find.message
	}

	query := p.find.query

	if len(query) == 0 {

		return ""
	}

	fold := ignoresCase(query)
	total, current := 0, 0

	for row, line := range p.lines {

		for _, start := range lineMatches(line, query, fold) {
			total++

			if row == p.row && start == p.col {
				current = total
			}
		}
	}

	if total == 0 {

		return "No matches"
	}

	if current == 0 && total == 1 {

		return "1 match"
	}

	if current == 0 {

		return fmt.Sprintf("%d matches", total)
	}

	return fmt.Sprintf("%d of %d", current, total)
}

/* Returns the styles of a line with the matches of the searched text
   highlighted, if the find bar is open.
   Parameters:
   - row: the line
   - styles: the syntax styles of the line, or nil for plain text
   Returns:
   - []tcell.Style: the styles with the matches marked
 */
func (p *CodingPanel) highlightMatches(row int, styles []tcell.Style) []tcell.Style {
	query := p.find.query

	if p.find.mode == findClosed || len(query) == 0 {

		return styles
	}

	line := p.lines[row]
	starts := lineMatches(line, query, ignoresCase(query))

	if len(starts) == 0 {

		return styles
	}

	marked := make([]tcell.Style, len(line))

	for i := range marked {
		marked[i] = textStyle

		if i < len(styles) {
			marked[i] = styles[i]
		}
	}

	for _, start := range starts {
		style := matchStyle

		if row == p.row && start == p.col {
			style = currentMatchStyle
		}

		for i := start; i < start+len(query); i++ {
			marked[i] = style
		}
	}

	return marked
}

/* Draws the find bar in the given rows and shows the cursor in the field
   that receives typed text.
   Parameters:
   - screen: the screen to draw on
   - area: the area of the find bar
   - focused: true if the coding panel has focus
 */
func (p *CodingPanel) drawFindBar(screen tcell.Screen, area Rect, focused bool) {
	p.find.findRow = area.Y
	p.find.replaceRow = -1
	p.drawFindField(screen, area.X, area.Y, area.W, findLabel, p.find.query, p.matchStatus(), p.find.field == fieldFind, focused)

	if p.find.mode == findReplace && area.H > 1 {
		p.find.replaceRow = area.Y + 1
		p.drawFindField(screen, area.X, area.Y+1, area.W, replaceLabel, p.find.replacement, replaceHints, p.find.field == fieldReplace, focused)
	}
}

/* Draws one row of the find bar: a label, an input field and a status text.
   Parameters:
   - screen: the screen to draw on
   - x: the left column of the row
   - y: the screen row
   - width: the width of the row
   - label: the label left of the field
   - text: the content of the field
   - status: the text right of the field
   - active: true if the field receives typed text
   - focused: true if the coding panel has focus
 */
func (p *CodingPanel) drawFindField(screen tcell.Screen, x, y, width int, label string, text []rune, status string, active, focused bool) {
	drawLine(screen, x, y, width, label, findLabelStyle)
	fieldX := x + runewidth.StringWidth(label)
	statusW := runewidth.StringWidth(status) + 2
	fieldW := width - (fieldX - x) - statusW

	if fieldW < 2 {
		fieldW = width - (fieldX - x)
		status = ""
	}

	if fieldW < 1 {

		return
	}

	style := findFieldStyle

	if active {
		style = findActiveFieldStyle
	}

	shown := text

	for runewidth.StringWidth(string(shown)) > fieldW-1 {
		shown = shown[1:]
	}

	drawLine(screen, fieldX, y, fieldW, string(shown), style)

	if status != "" {
		drawText(screen, fieldX+fieldW+1, y, status, findStatusStyle)
	}

	if active && focused {
		screen.ShowCursor(fieldX+runewidth.StringWidth(string(shown)), y)
	}
}

/* Handles a click on the find bar by making the clicked field receive
   typed text.
   Parameters:
   - y: the row of the click
   Returns:
   - bool: true if the click was on the find bar
 */
func (p *CodingPanel) clickFindBar(y int) bool {

	if p.find.mode == findClosed {

		return false
	}

	if y == p.find.findRow {
		p.find.field = fieldFind

		return true
	}

	if y == p.find.replaceRow {
		p.find.field = fieldReplace

		return true
	}

	return false
}

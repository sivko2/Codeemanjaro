package ide

import (
	"strings"
	"unicode"

	"github.com/gdamore/tcell/v2"
)

// Style of the marked (selected) text in the editor.
var selectionStyle = tcell.StyleDefault.Foreground(tcell.ColorWhite).Background(tcell.NewRGBColor(38, 79, 120))

// Selection is the marked text of the coding panel: the text between an
// anchor and the cursor.
type Selection struct {
	// True while text is being marked; the anchor is valid.
	active bool

	// Line where marking started.
	row int

	// Character index within the line where marking started.
	col int
}

/* Reports whether the event marks text word by word: Alt+Shift with an
   arrow key.
   Parameters:
   - ev: the key event to check
   Returns:
   - bool: true if the key extends the marked text by a word
 */
func isWordMarkKey(ev *tcell.EventKey) bool {

	return isMarkKey(ev) && ev.Modifiers()&tcell.ModAlt != 0
}

/* Reports whether a character belongs to a word: a letter, a digit or an
   underscore.
   Parameters:
   - r: the character
   Returns:
   - bool: true for word characters
 */
func isWordRune(r rune) bool {

	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

/* Moves the cursor to the start of the word left of it, or to the end of
   the previous line at the start of a line.
 */
func (p *CodingPanel) moveWordLeft() {

	if p.col == 0 {
		p.moveLeft()

		return
	}

	line := p.lines[p.row]

	for p.col > 0 && !isWordRune(line[p.col-1]) {
		p.col--
	}

	for p.col > 0 && isWordRune(line[p.col-1]) {
		p.col--
	}
}

/* Moves the cursor to the end of the word right of it, or to the start of
   the next line at the end of a line.
 */
func (p *CodingPanel) moveWordRight() {
	line := p.lines[p.row]

	if p.col >= len(line) {
		p.moveRight()

		return
	}

	for p.col < len(line) && !isWordRune(line[p.col]) {
		p.col++
	}

	for p.col < len(line) && isWordRune(line[p.col]) {
		p.col++
	}
}

/* Moves the cursor one line up and then to the start of the word it lands
   in, so that the marking grows word by word from the previous cursor
   position. On the first line it moves to the start of the line.
 */
func (p *CodingPanel) moveWordUp() {

	if p.row == 0 {
		p.col = 0

		return
	}

	p.moveRows(-1)
	line := p.lines[p.row]

	for p.col > 0 && isWordRune(line[p.col-1]) {
		p.col--
	}
}

/* Moves the cursor one line down and then to the end of the word it lands
   in, so that the marking grows word by word from the previous cursor
   position. On the last line it moves to the end of the line.
 */
func (p *CodingPanel) moveWordDown() {

	if p.row+1 >= len(p.lines) {
		p.col = len(p.lines[p.row])

		return
	}

	p.moveRows(1)
	line := p.lines[p.row]

	for p.col < len(line) && isWordRune(line[p.col]) {
		p.col++
	}
}

/* Reports whether the event marks text: Shift or Alt+Shift with an arrow
   key, without Ctrl.
   Parameters:
   - ev: the key event to check
   Returns:
   - bool: true if the key extends the marked text
 */
func isMarkKey(ev *tcell.EventKey) bool {

	mods := ev.Modifiers()

	if mods&tcell.ModShift == 0 || mods&tcell.ModCtrl != 0 {

		return false
	}

	switch ev.Key() {

	case tcell.KeyUp, tcell.KeyDown, tcell.KeyLeft, tcell.KeyRight:

		return true
	}

	return false
}

/* Starts marking at the cursor unless marking is already in progress.
 */
func (p *CodingPanel) startSelection() {

	if p.selection.active {

		return
	}

	p.selection = Selection{active: true, row: p.row, col: p.col}
}

/* Removes the marking without changing the text.
 */
func (p *CodingPanel) clearSelection() {
	p.selection.active = false
}

/* Returns the marked range ordered from its start to its end.
   Returns:
   - int: the line of the start
   - int: the character index of the start
   - int: the line of the end
   - int: the character index of the end, exclusive
   - bool: false if nothing is marked or the marked range is empty
 */
func (p *CodingPanel) selectionRange() (int, int, int, int, bool) {

	if !p.selection.active {

		return 0, 0, 0, 0, false
	}

	r1, c1 := p.selection.row, p.selection.col
	r2, c2 := p.row, p.col

	if r1 > r2 || (r1 == r2 && c1 > c2) {
		r1, c1, r2, c2 = r2, c2, r1, c1
	}

	if r1 == r2 && c1 == c2 {

		return 0, 0, 0, 0, false
	}

	return r1, c1, r2, c2, true
}

/* Returns the marked text with lines separated by "\n".
   Returns:
   - string: the marked text, empty if nothing is marked
 */
func (p *CodingPanel) selectedText() string {
	r1, c1, r2, c2, ok := p.selectionRange()

	if !ok {

		return ""
	}

	if r1 == r2 {

		return string(p.lines[r1][c1:c2])
	}

	parts := []string{string(p.lines[r1][c1:])}

	for row := r1 + 1; row < r2; row++ {
		parts = append(parts, string(p.lines[row]))
	}

	parts = append(parts, string(p.lines[r2][:c2]))

	return strings.Join(parts, "\n")
}

/* Deletes the marked text, places the cursor at its start and removes the
   marking. Does not record an undo step.
 */
func (p *CodingPanel) deleteSelectionText() {
	r1, c1, r2, c2, ok := p.selectionRange()
	p.clearSelection()

	if !ok {

		return
	}

	joined := append(append([]rune{}, p.lines[r1][:c1]...), p.lines[r2][c2:]...)
	p.lines = append(p.lines[:r1+1], p.lines[r2+1:]...)
	p.lines[r1] = joined
	p.row = r1
	p.col = c1
	p.wantCol = visualColumn(p.lines[p.row], p.col)
	p.changed()
}

/* Starts an edit that replaces the marked text: records one undo step and
   deletes the marked text, so that the following edit of the same kind
   belongs to the same undo step.
   Parameters:
   - kind: the kind of the edit that follows
   Returns:
   - bool: true if marked text was deleted, false if nothing was marked
 */
func (p *CodingPanel) replaceSelection(kind EditKind) bool {

	if _, _, _, _, ok := p.selectionRange(); !ok {
		p.clearSelection()

		return false
	}

	p.pushUndo()
	p.lastEdit = kind
	p.redoStack = nil
	p.deleteSelectionText()

	return true
}

/* Inserts text that may span several lines at the cursor and moves the
   cursor after it. Does not record an undo step.
   Parameters:
   - text: the text to insert, with lines separated by "\n"
 */
func (p *CodingPanel) insertText(text string) {
	parts := strings.Split(text, "\n")
	line := p.lines[p.row]
	head := append([]rune{}, line[:p.col]...)
	tail := append([]rune{}, line[p.col:]...)

	if len(parts) == 1 {
		inserted := []rune(parts[0])
		p.lines[p.row] = append(append(head, inserted...), tail...)
		p.col += len(inserted)
		p.changed()

		return
	}

	added := make([][]rune, len(parts))
	added[0] = append(head, []rune(parts[0])...)

	for i := 1; i < len(parts)-1; i++ {
		added[i] = []rune(parts[i])
	}

	last := []rune(parts[len(parts)-1])
	added[len(parts)-1] = append(append([]rune{}, last...), tail...)
	rest := append([][]rune{}, p.lines[p.row+1:]...)
	p.lines = append(append(p.lines[:p.row], added...), rest...)
	firstChanged := p.row
	p.row += len(parts) - 1
	p.col = len(last)
	p.invalidateStates(firstChanged - 1)
	p.changed()
}

/* Copies the marked text to the clipboard and to the system clipboard.
   Returns:
   - bool: true if text was marked and copied
 */
func (p *CodingPanel) copySelection() bool {
	text := p.selectedText()

	if text == "" {

		return false
	}

	p.clipboard = text

	if p.copyToSystem != nil {
		p.copyToSystem(text)
	}

	return true
}

/* Copies the marked text to the clipboard and deletes it as one undo step.
 */
func (p *CodingPanel) cutSelection() {

	if !p.copySelection() {

		return
	}

	p.replaceSelection(editClipboard)
	p.lastEdit = editNone
}

/* Inserts the clipboard at the cursor, replacing the marked text, as one
   undo step.
 */
func (p *CodingPanel) paste() {

	if p.clipboard == "" {

		return
	}

	if !p.replaceSelection(editClipboard) {
		p.beginEdit(editClipboard)
	}

	p.insertText(p.clipboard)
	p.wantCol = visualColumn(p.lines[p.row], p.col)
	p.lastEdit = editNone
}

/* Marks the selected part of a line in its styles.
   Parameters:
   - row: the line
   - styles: the styles of the line's characters, or nil for plain text
   Returns:
   - []tcell.Style: the styles with the marked characters in the selection style
 */
func (p *CodingPanel) highlightSelection(row int, styles []tcell.Style) []tcell.Style {
	r1, c1, r2, c2, ok := p.selectionRange()

	if !ok || row < r1 || row > r2 {

		return styles
	}

	line := p.lines[row]
	start, end := 0, len(line)

	if row == r1 {
		start = c1
	}

	if row == r2 {
		end = c2
	}

	if styles == nil {
		styles = make([]tcell.Style, len(line))

		for i := range styles {
			styles[i] = textStyle
		}
	}

	for i := start; i < end && i < len(styles); i++ {
		styles[i] = selectionStyle
	}

	return styles
}

/* Reports whether the line break at the end of a line is marked.
   Parameters:
   - row: the line
   Returns:
   - bool: true if the marked text continues past the end of the line
 */
func (p *CodingPanel) selectionCoversLineEnd(row int) bool {
	r1, _, r2, _, ok := p.selectionRange()

	return ok && row >= r1 && row < r2
}

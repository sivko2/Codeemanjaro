package ide

import (
	"github.com/gdamore/tcell/v2"
)

/* Reports whether the event opens Find (F7).
   Parameters:
   - ev: the key event to check
   Returns:
   - bool: true if the event is F7
 */
func isFindKey(ev *tcell.EventKey) bool {

	return ev.Key() == tcell.KeyF7 && ev.Modifiers() == tcell.ModNone
}

/* Reports whether the event opens Find & Replace (F8).
   Parameters:
   - ev: the key event to check
   Returns:
   - bool: true if the event is F8
 */
func isReplaceKey(ev *tcell.EventKey) bool {

	return ev.Key() == tcell.KeyF8 && ev.Modifiers() == tcell.ModNone
}

/* Returns the lines affected by a line command: the lines covered by the
   marked text, or the cursor line if nothing is marked. A marking that
   ends at the start of a line does not include that line.
   Returns:
   - int: the first line
   - int: the last line, inclusive
 */
func (p *CodingPanel) lineRange() (int, int) {
	r1, _, r2, c2, ok := p.selectionRange()

	if !ok {

		return p.row, p.row
	}

	if c2 == 0 && r2 > r1 {
		r2--
	}

	return r1, r2
}

/* Deletes the cursor line, or all marked lines, as one undo step. The
   cursor keeps its visual column on the line that takes the place of the
   deleted ones.
 */
func (p *CodingPanel) deleteLines() {
	r1, r2 := p.lineRange()
	p.clearSelection()
	p.beginEdit(editDeleteLine)
	lines := make([][]rune, 0, len(p.lines))
	lines = append(lines, p.lines[:r1]...)
	lines = append(lines, p.lines[r2+1:]...)

	if len(lines) == 0 {
		lines = [][]rune{{}}
	}

	p.lines = lines
	p.row = min(r1, len(p.lines)-1)
	p.col = indexAtColumn(p.lines[p.row], p.wantCol)
	p.changed()
	p.invalidateStates(r1 - 1)
}

/* Moves the cursor to the start of a line and scrolls so that the line is
   in the middle of the editor.
   Parameters:
   - line: the line number, starting with 1; it is limited to the lines of the file
 */
func (p *CodingPanel) goToLine(line int) {
	p.clearSelection()
	p.lastEdit = editNone
	p.row = clamp(line-1, 0, len(p.lines)-1)
	p.col = 0
	p.wantCol = 0
	p.top = max(0, p.row-p.pageRows/2)
}

/* Returns the number of lines of the open file.
   Returns:
   - int: the number of lines, 0 if no file is open
 */
func (p *CodingPanel) lineCount() int {

	if p.path == "" {

		return 0
	}

	return len(p.lines)
}

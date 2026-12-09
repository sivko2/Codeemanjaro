package ide

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/gdamore/tcell/v2"
	"github.com/mattn/go-runewidth"
)

// Number of bytes at the start of a file inspected to decide whether it is text.
const textSniffSize = 8000

// Number of lines the editor moves per mouse wheel step.
const wheelLines = 3

// Number of columns a tab character advances to.
const tabWidth = 4

// Time without further changes after which a modified file is saved.
const autoSaveDelay = 500 * time.Millisecond

// Maximum number of undo steps kept per file.
const maxUndoSteps = 500

// EditKind classifies an edit so that consecutive edits of the same kind
// are undone together.
type EditKind int

// Kinds of edits used for grouping undo steps.
const (
	// No edit in progress; the next edit starts a new undo step.
	editNone EditKind = iota

	// Typing or pasting characters.
	editInsert

	// Deleting characters with Backspace or Delete.
	editDelete

	// Splitting a line with Enter; always a separate undo step.
	editNewLine

	// Replacing found text; always a separate undo step.
	editReplace

	// Cutting or pasting text; always a separate undo step.
	editClipboard

	// Moving lines up or down; consecutive moves are one undo step.
	editMoveLine

	// Deleting whole lines; always a separate undo step.
	editDeleteLine
)

// EditSnapshot is the content and cursor of the file before an undo step.
type EditSnapshot struct {
	// Lines of the file.
	lines [][]rune

	// Line of the cursor.
	row int

	// Character index of the cursor within its line.
	col int
}

// ViewState is the cursor and scroll position of a file, remembered so that
// the file looks the same when it is opened again.
type ViewState struct {
	// Line of the cursor.
	row int

	// Character index of the cursor within its line.
	col int

	// Visual column the cursor tries to keep when moving up and down.
	wantCol int

	// First visible line.
	top int

	// First visible visual column.
	left int
}

// Style of the hint shown in an empty coding panel.
var codingHintStyle = tcell.StyleDefault.Foreground(tcell.ColorGray)

// Style of the line numbers.
var lineNumberStyle = tcell.StyleDefault.Foreground(tcell.ColorGray)

// Style of the line number of the cursor line.
var currentLineNumberStyle = tcell.StyleDefault.Foreground(tcell.ColorYellow)

// Style of the edited text.
var textStyle = tcell.StyleDefault

// Style of the scrollbar track.
var scrollTrackStyle = tcell.StyleDefault.Foreground(tcell.ColorDimGray)

// Style of the scrollbar thumb.
var scrollThumbStyle = tcell.StyleDefault.Foreground(tcell.ColorSilver)

/* Reports whether a file can be opened in the coding panel: it is empty
   or a text file. A file is treated as binary if its first bytes contain
   a NUL byte or are not valid UTF-8.
   Parameters:
   - path: the path of the file
   Returns:
   - bool: true if the file is empty or a text file
   - error: an error if the file could not be read
 */
func isTextFile(path string) (bool, error) {
	file, err := os.Open(path)

	if err != nil {

		return false, err
	}

	defer file.Close()
	buf := make([]byte, textSniffSize)
	n, err := io.ReadFull(file, buf)

	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {

		return false, err
	}

	buf = buf[:n]

	if bytes.IndexByte(buf, 0) >= 0 {

		return false, nil
	}

	// A multi-byte character may be cut at the end of a full sample.
	if n == textSniffSize {
		buf = trimPartialRune(buf)
	}

	return utf8.Valid(buf), nil
}

/* Removes an incomplete UTF-8 character from the end of a byte slice.
   Parameters:
   - buf: the bytes to trim
   Returns:
   - []byte: the bytes without a trailing incomplete character
 */
func trimPartialRune(buf []byte) []byte {

	for i := 1; i < utf8.UTFMax && i <= len(buf); i++ {
		start := len(buf) - i

		if utf8.RuneStart(buf[start]) {

			if !utf8.FullRune(buf[start:]) {

				return buf[:start]
			}

			return buf
		}
	}

	return buf
}

// CodingPanel is the central panel: a text editor with scrollbars that
// saves the edited file automatically.
type CodingPanel struct {
	// Working directory, used to show the file path relative to it.
	root string

	// Path of the open file, empty if no file is open.
	path string

	// Lines of the file without line endings.
	lines [][]rune

	// Line ending of the file, "\n" or "\r\n".
	lineEnding string

	// Line of the cursor.
	row int

	// Character index of the cursor within its line.
	col int

	// Visual column the cursor tries to keep when moving up and down.
	wantCol int

	// First visible line.
	top int

	// First visible visual column.
	left int

	// Number of text rows visible at the last draw, used for paging.
	pageRows int

	// Screen area of the text at the last draw, used for mouse clicks.
	textArea Rect

	// True if there are changes not written to the file.
	dirty bool

	// Modification time of the file when it was last read or written.
	diskTime time.Time

	// Size of the file when it was last read or written.
	diskSize int64

	// Message about the last open or save problem, empty if none.
	err string

	// Short message shown in the title until the next key, empty if none.
	notice string

	// True while pasted text is being received; disables auto-indent.
	pasting bool

	// Timer that triggers the automatic save.
	saveTimer *time.Timer

	// Function called from the timer goroutine when a save is due.
	requestSave func()

	// Syntax coloring rules of the open file, nil if it is not colored.
	language *SyntaxLanguage

	// Detected language of the project, used to color *.h files.
	project ProjectLanguage

	// Cached lexer state at the start of each line, valid for the first
	// len(lineStates) lines.
	lineStates []LexState

	// States to return to with undo, the most recent last.
	undoStack []EditSnapshot

	// States to return to with redo, the most recent last.
	redoStack []EditSnapshot

	// Kind of the last edit, used to group consecutive edits.
	lastEdit EditKind

	// State of the Find and Find & Replace bar.
	find FindBar

	// Cursor and scroll positions of previously opened files, by path.
	views map[string]ViewState

	// Marked text, used by cut and copy.
	selection Selection

	// True while text is being marked by dragging the mouse.
	dragging bool

	// Text copied or cut last, shared by all files.
	clipboard string

	// Function that also puts copied text on the system clipboard, nil if
	// not available.
	copyToSystem func(text string)
}

/* Creates a new coding panel with no file open.
   Parameters:
   - root: the working directory of the application
   - requestSave: the function asking the event loop to save, safe to call from any goroutine
   Returns:
   - *CodingPanel: the new panel
 */
func newCodingPanel(root string, requestSave func()) *CodingPanel {

	return &CodingPanel{root: root, requestSave: requestSave, pageRows: 1, views: map[string]ViewState{}}
}

/* Returns the title of the coding panel: "Editor" when no file is open,
   otherwise the file name relative to the working directory and its save
   state.
   Returns:
   - string: the title
 */
func (p *CodingPanel) Title() string {

	if p.path == "" {

		if p.notice != "" {

			return "Editor [" + p.notice + "]"
		}

		return "Editor"
	}

	title := p.path
	rel, err := filepath.Rel(p.root, p.path)

	if err == nil {
		title = filepath.ToSlash(rel)
	}

	if p.dirty {
		title += " ●"
	}

	if p.err != "" {
		title += " [" + p.err + "]"
	}

	if p.notice != "" {
		title += " [" + p.notice + "]"
	}

	return title
}

/* Returns the cursor position shown on the bottom border: the line, the
   number of lines and the column on screen, all counted from 1.
   Returns:
   - string: the position such as "Ln 12/340, Col 5", empty if no file is open
 */
func (p *CodingPanel) Status() string {

	if p.path == "" || p.row >= len(p.lines) {

		return ""
	}

	column := visualColumn(p.lines[p.row], p.col) + 1

	return fmt.Sprintf("Ln %d/%d, Col %d", p.row+1, len(p.lines), column)
}

/* Remembers the cursor and scroll position of the open file.
 */
func (p *CodingPanel) rememberView() {

	if p.path == "" {

		return
	}

	p.views[p.path] = ViewState{row: p.row, col: p.col, wantCol: p.wantCol, top: p.top, left: p.left}
}

/* Restores the remembered cursor and scroll position of the open file, or
   moves to the start of the file if it was not opened before. Positions
   are clamped in case the file changed outside the editor.
 */
func (p *CodingPanel) restoreView() {
	view := p.views[p.path]
	p.row = clamp(view.row, 0, len(p.lines)-1)
	p.col = clamp(view.col, 0, len(p.lines[p.row]))
	p.wantCol = max(0, view.wantCol)
	p.top = clamp(view.top, 0, len(p.lines)-1)
	p.left = max(0, view.left)
}

/* Opens a file in the editor, saving the previously open file first and
   restoring the cursor and scroll position the file had when it was last
   open.
   Parameters:
   - path: the path of the file to open
   Returns:
   - error: an error if the file could not be read
 */
func (p *CodingPanel) open(path string) error {
	p.save()
	p.rememberView()
	path = filepath.Clean(path)
	data, err := os.ReadFile(path)

	if err != nil {
		p.err = err.Error()

		return err
	}

	p.lines, p.lineEnding = splitFileText(data)
	p.path = path
	p.language = languageForFile(path, p.project)
	p.lineStates = nil
	p.undoStack = nil
	p.redoStack = nil
	p.lastEdit = editNone
	p.clearSelection()
	p.restoreView()
	p.dirty = false
	p.err = ""
	p.closeFind()
	p.rememberDiskState()

	return nil
}

/* Splits the content of a file into lines and detects its line ending.
   Parameters:
   - data: the content of the file
   Returns:
   - [][]rune: the lines without line endings
   - string: the line ending, "\r\n" if the file uses it, otherwise "\n"
 */
func splitFileText(data []byte) ([][]rune, string) {
	text := string(data)
	lineEnding := "\n"

	if strings.Contains(text, "\r\n") {
		lineEnding = "\r\n"
		text = strings.ReplaceAll(text, "\r\n", "\n")
	}

	var lines [][]rune

	for _, line := range strings.Split(text, "\n") {
		lines = append(lines, []rune(line))
	}

	return lines, lineEnding
}

/* Records the modification time and size of the open file, so that
   changes made by other programs can be detected.
 */
func (p *CodingPanel) rememberDiskState() {
	info, err := os.Stat(p.path)

	if err != nil {
		p.diskTime, p.diskSize = time.Time{}, 0

		return
	}

	p.diskTime, p.diskSize = info.ModTime(), info.Size()
}

/* Reloads the open file when another program, for example go fmt, has
   changed it and the editor has no unsaved changes. The reload is one
   undo step; the cursor stays on the same line and column where possible.
 */
func (p *CodingPanel) reloadIfChanged() {

	if p.path == "" || p.dirty {

		return
	}

	info, err := os.Stat(p.path)

	if err != nil || !info.Mode().IsRegular() || (info.ModTime().Equal(p.diskTime) && info.Size() == p.diskSize) {

		return
	}

	data, err := os.ReadFile(p.path)

	if err != nil {

		return
	}

	p.diskTime, p.diskSize = info.ModTime(), info.Size()
	lines, lineEnding := splitFileText(data)

	if equalLines(lines, p.lines) {
		p.lineEnding = lineEnding

		return
	}

	p.pushUndo()
	p.redoStack = nil
	p.lastEdit = editNone
	p.lines = lines
	p.lineEnding = lineEnding
	p.lineStates = nil
	p.clearSelection()
	p.row = clamp(p.row, 0, len(p.lines)-1)
	p.col = clamp(p.col, 0, len(p.lines[p.row]))
	p.top = clamp(p.top, 0, len(p.lines)-1)
	p.notice = "Reloaded: the file was changed on disk"

	if p.find.mode != findClosed {
		p.closeFind()
	}
}

/* Reports whether two texts have the same lines.
   Parameters:
   - a: the first text
   - b: the second text
   Returns:
   - bool: true if both texts are equal
 */
func equalLines(a, b [][]rune) bool {

	if len(a) != len(b) {

		return false
	}

	for i := range a {

		if string(a[i]) != string(b[i]) {

			return false
		}
	}

	return true
}

/* Closes the open file without saving it and forgets its remembered
   position, used when the file was deleted. The panel then shows Editor.
 */
func (p *CodingPanel) closeFile() {

	if p.saveTimer != nil {
		p.saveTimer.Stop()
	}

	delete(p.views, p.path)
	p.closeFind()
	p.clearSelection()
	p.path = ""
	p.lines = nil
	p.row, p.col, p.wantCol, p.top, p.left = 0, 0, 0, 0, 0
	p.dirty = false
	p.err = ""
	p.language = nil
	p.lineStates = nil
	p.undoStack = nil
	p.redoStack = nil
	p.lastEdit = editNone
	p.dragging = false
}

/* Writes the open file if it has unsaved changes.
 */
func (p *CodingPanel) save() {

	if p.saveTimer != nil {
		p.saveTimer.Stop()
	}

	if p.path == "" || !p.dirty {

		return
	}

	parts := make([]string, len(p.lines))

	for i, line := range p.lines {
		parts[i] = string(line)
	}

	data := strings.Join(parts, p.lineEnding)

	if err := os.WriteFile(p.path, []byte(data), 0o644); err != nil {
		p.err = "save failed: " + err.Error()

		return
	}

	p.dirty = false
	p.err = ""
	p.rememberDiskState()
}

/* Marks the file as changed and restarts the auto-save timer.
 */
func (p *CodingPanel) changed() {
	p.dirty = true
	p.invalidateStates(p.row - 1)

	if p.saveTimer == nil {
		p.saveTimer = time.AfterFunc(autoSaveDelay, p.requestSave)

		return
	}

	p.saveTimer.Reset(autoSaveDelay)
}

/* Returns a deep copy of the file content and cursor.
   Returns:
   - EditSnapshot: the copy
 */
func (p *CodingPanel) snapshot() EditSnapshot {
	lines := make([][]rune, len(p.lines))

	for i, line := range p.lines {
		lines[i] = append([]rune{}, line...)
	}

	return EditSnapshot{lines: lines, row: p.row, col: p.col}
}

/* Records an undo step before an edit unless the edit continues a group
   of edits of the same kind. Any edit clears the redo history.
   Parameters:
   - kind: the kind of the edit about to be made
 */
func (p *CodingPanel) beginEdit(kind EditKind) {

	if kind != p.lastEdit || kind == editNewLine || kind == editReplace || kind == editClipboard || kind == editDeleteLine {
		p.pushUndo()
	}

	p.lastEdit = kind
	p.redoStack = nil
}

/* Records the current content and cursor as an undo step, dropping the
   oldest step if there are too many.
 */
func (p *CodingPanel) pushUndo() {
	p.undoStack = append(p.undoStack, p.snapshot())

	if len(p.undoStack) > maxUndoSteps {
		p.undoStack = p.undoStack[len(p.undoStack)-maxUndoSteps:]
	}
}

/* Replaces the file content and cursor with a snapshot and schedules a save.
   Parameters:
   - state: the snapshot to restore; the panel takes ownership of it
 */
func (p *CodingPanel) restore(state EditSnapshot) {
	p.lines = state.lines
	p.row = clamp(state.row, 0, len(p.lines)-1)
	p.col = clamp(state.col, 0, len(p.lines[p.row]))
	p.wantCol = visualColumn(p.lines[p.row], p.col)
	p.lastEdit = editNone
	p.lineStates = nil
	p.clearSelection()
	p.changed()
}

/* Reverts the most recent undo step.
 */
func (p *CodingPanel) undo() {

	if len(p.undoStack) == 0 {

		return
	}

	last := len(p.undoStack) - 1
	state := p.undoStack[last]
	p.undoStack = p.undoStack[:last]
	p.redoStack = append(p.redoStack, p.snapshot())
	p.restore(state)
}

/* Re-applies the most recently undone step.
 */
func (p *CodingPanel) redo() {

	if len(p.redoStack) == 0 {

		return
	}

	last := len(p.redoStack) - 1
	state := p.redoStack[last]
	p.redoStack = p.redoStack[:last]
	p.undoStack = append(p.undoStack, p.snapshot())
	p.restore(state)
}

/* Returns the visual column of a character index, expanding tabs.
   Parameters:
   - line: the line to measure
   - index: the character index
   Returns:
   - int: the visual column
 */
func visualColumn(line []rune, index int) int {
	column := 0

	for i := 0; i < index && i < len(line); i++ {
		column += runeCells(line[i], column)
	}

	return column
}

/* Returns the character index that covers a visual column.
   Parameters:
   - line: the line to search
   - column: the visual column
   Returns:
   - int: the character index, at most the line length
 */
func indexAtColumn(line []rune, column int) int {
	current := 0

	for i, r := range line {
		width := runeCells(r, current)

		if current+width > column {

			return i
		}

		current += width
	}

	return len(line)
}

/* Returns the number of cells a character occupies at a visual column.
   Parameters:
   - r: the character
   - column: the visual column the character starts at
   Returns:
   - int: the number of cells
 */
func runeCells(r rune, column int) int {

	if r == '\t' {

		return tabWidth - column%tabWidth
	}

	width := runewidth.RuneWidth(r)

	if width < 1 {
		width = 1
	}

	return width
}

/* Draws the editor with line numbers and scrollbars, or a hint if no file
   is open.
   Parameters:
   - screen: the screen to draw on
   - area: the inner area of the panel
   - focused: true if the panel has focus
 */
func (p *CodingPanel) Draw(screen tcell.Screen, area Rect, focused bool) {

	p.textArea = Rect{}

	if area.H < 1 || area.W < 1 {

		return
	}

	if p.path == "" {
		drawCentered(screen, area.X, area.Y+area.H/2-1, area.W, "Select a file in the file panel and press Enter", codingHintStyle)
		drawCentered(screen, area.X, area.Y+area.H/2+1, area.W, "Text files and empty files can be edited", codingHintStyle)

		return
	}

	barRows := p.findBarRows()
	gutter := len(strconv.Itoa(len(p.lines))) + 2
	text := Rect{X: area.X + gutter, Y: area.Y, W: area.W - gutter - 1, H: area.H - 1 - barRows}

	if text.W < 1 || text.H < 1 {

		return
	}

	p.pageRows = text.H
	p.textArea = text
	p.scrollToCursor(text)

	for y := 0; y < text.H; y++ {
		row := p.top + y

		if row >= len(p.lines) {
			break
		}

		numberStyle := lineNumberStyle

		if row == p.row {
			numberStyle = currentLineNumberStyle
		}

		number := strconv.Itoa(row + 1)
		drawText(screen, area.X+gutter-1-len(number), text.Y+y, number, numberStyle)
		styles := p.highlightSelection(row, p.highlightMatches(row, p.lineStyles(row)))
		p.drawLine(screen, text, y, p.lines[row], styles)

		if p.selectionCoversLineEnd(row) {
			endX := visualColumn(p.lines[row], len(p.lines[row])) - p.left

			if endX >= 0 && endX < text.W {
				screen.SetContent(text.X+endX, text.Y+y, ' ', nil, selectionStyle)
			}
		}
	}

	p.drawScrollbars(screen, text)

	if barRows > 0 {
		p.drawFindBar(screen, Rect{X: area.X, Y: area.Y + area.H - barRows, W: area.W, H: barRows}, focused)

		return
	}

	if focused {
		cursorX := visualColumn(p.lines[p.row], p.col) - p.left
		screen.ShowCursor(text.X+cursorX, text.Y+p.row-p.top)
	}
}

/* Draws the visible part of one line, expanding tabs.
   Parameters:
   - screen: the screen to draw on
   - text: the text area of the editor
   - y: the row within the text area
   - line: the line to draw
   - styles: the style of each character, or nil to use the plain text style
 */
func (p *CodingPanel) drawLine(screen tcell.Screen, text Rect, y int, line []rune, styles []tcell.Style) {
	column := 0

	for i, r := range line {
		width := runeCells(r, column)
		x := column - p.left

		if x >= text.W {
			break
		}

		if x >= 0 && x+width <= text.W {
			char := r

			if r == '\t' || !unicode.IsPrint(r) {
				char = ' '
			}

			style := textStyle

			if i < len(styles) {
				style = styles[i]
			}

			screen.SetContent(text.X+x, text.Y+y, char, nil, style)
		}

		column += width
	}
}

/* Drops cached lexer states that may be affected by an edit.
   Parameters:
   - row: the first line whose content may have changed
 */
func (p *CodingPanel) invalidateStates(row int) {
	row = max(0, row)

	if row < len(p.lineStates) {
		p.lineStates = p.lineStates[:row]
	}
}

/* Returns the syntax styles of a line, lexing and caching the states of
   all lines before it as needed.
   Parameters:
   - row: the line to color
   Returns:
   - []tcell.Style: the style of each character, or nil if the file is not colored
 */
func (p *CodingPanel) lineStyles(row int) []tcell.Style {

	if p.language == nil {

		return nil
	}

	if len(p.lineStates) == 0 {
		p.lineStates = append(p.lineStates, lexNormal)
	}

	for len(p.lineStates) <= row {
		last := len(p.lineStates) - 1
		_, state := highlightLine(p.language, p.lines[last], p.lineStates[last])
		p.lineStates = append(p.lineStates, state)
	}

	styles, _ := highlightLine(p.language, p.lines[row], p.lineStates[row])

	return styles
}

/* Adjusts the scroll offsets so that the cursor is inside the text area.
   Parameters:
   - text: the text area of the editor
 */
func (p *CodingPanel) scrollToCursor(text Rect) {

	if p.row < p.top {
		p.top = p.row
	}

	if p.row >= p.top+text.H {
		p.top = p.row - text.H + 1
	}

	column := visualColumn(p.lines[p.row], p.col)

	if column < p.left {
		p.left = column
	}

	if column >= p.left+text.W {
		p.left = column - text.W + 1
	}
}

/* Draws the vertical scrollbar right of the text area and the horizontal
   scrollbar below it.
   Parameters:
   - screen: the screen to draw on
   - text: the text area of the editor
 */
func (p *CodingPanel) drawScrollbars(screen tcell.Screen, text Rect) {
	widest := 0

	for _, line := range p.lines {
		widest = max(widest, visualColumn(line, len(line)))
	}

	drawVScrollbar(screen, text.X+text.W, text.Y, text.H, len(p.lines), p.top)
	start, size := thumb(text.W, widest+1, p.left)

	for x := 0; x < text.W; x++ {
		char, style := '░', scrollTrackStyle

		if x >= start && x < start+size {
			char, style = '█', scrollThumbStyle
		}

		screen.SetContent(text.X+x, text.Y+text.H, char, nil, style)
	}
}

/* Computes the position and size of a scrollbar thumb.
   Parameters:
   - track: the length of the scrollbar in cells
   - total: the length of the content
   - offset: the first visible position of the content
   Returns:
   - int: the start of the thumb within the track
   - int: the length of the thumb
 */
func thumb(track, total, offset int) (int, int) {

	if total <= track {

		return 0, track
	}

	size := max(1, track*track/total)
	start := offset * (track - size) / max(1, total-track)

	return min(start, track-size), size
}

/* Processes editing and cursor movement keys.
   Parameters:
   - ev: the key event
 */
func (p *CodingPanel) HandleKey(ev *tcell.EventKey) {
	p.notice = ""

	if p.path == "" {

		return
	}

	if p.find.mode != findClosed {
		p.handleFindKey(ev)

		return
	}

	if delta := moveLineDirection(ev); delta != 0 {
		p.moveLines(delta)

		return
	}

	if isReplaceKey(ev) {
		p.openFind(findReplace)

		return
	}

	switch ctrlLetter(ev) {

	case 'k':
		p.deleteLines()

		return

	case 'z':
		p.undo()

		return

	case 'y':
		p.redo()

		return

	case 'c':
		p.copySelection()

		return

	case 'x':
		p.cutSelection()

		return

	case 'v':
		p.paste()

		return
	}

	ctrl := ev.Modifiers()&tcell.ModCtrl != 0
	keepColumn := false

	if isMarkKey(ev) {
		p.startSelection()
	} else if !isEditKey(ev) {
		p.clearSelection()
	}

	switch ev.Key() {

	case tcell.KeyRune, tcell.KeyTab, tcell.KeyEnter, tcell.KeyBackspace, tcell.KeyBackspace2, tcell.KeyDelete:

	default:
		p.lastEdit = editNone
	}

	switch ev.Key() {

	case tcell.KeyRune:

		if ev.Modifiers()&(tcell.ModCtrl|tcell.ModAlt) == 0 {
			p.insert(ev.Rune())
		}

	case tcell.KeyTab:
		p.insertTab()

	case tcell.KeyF3:

		if ev.Modifiers()&tcell.ModShift != 0 {
			p.findPrevious()
		} else {
			p.openFind(findOnly)
		}

	case tcell.KeyF15:
		p.findPrevious()

	case tcell.KeyEnter:
		p.newLine()

	case tcell.KeyBackspace, tcell.KeyBackspace2:
		p.backspace()

	case tcell.KeyDelete:
		p.deleteForward()

	case tcell.KeyLeft:

		if isWordMarkKey(ev) {
			p.moveWordLeft()
		} else {
			p.moveLeft()
		}

	case tcell.KeyRight:

		if isWordMarkKey(ev) {
			p.moveWordRight()
		} else {
			p.moveRight()
		}

	case tcell.KeyUp:

		if isWordMarkKey(ev) {
			p.moveWordUp()
		} else {
			p.moveRows(-1)
			keepColumn = true
		}

	case tcell.KeyDown:

		if isWordMarkKey(ev) {
			p.moveWordDown()
		} else {
			p.moveRows(1)
			keepColumn = true
		}

	case tcell.KeyPgUp:
		p.moveRows(-p.pageRows)
		keepColumn = true

	case tcell.KeyPgDn:
		p.moveRows(p.pageRows)
		keepColumn = true

	case tcell.KeyHome:

		if ctrl {
			p.row = 0
		}

		p.col = 0

	case tcell.KeyEnd:

		if ctrl {
			p.row = len(p.lines) - 1
		}

		p.col = len(p.lines[p.row])
	}

	if !keepColumn {
		p.wantCol = visualColumn(p.lines[p.row], p.col)
	}
}

/* Reports whether the key edits the text, replacing any marked text.
   Parameters:
   - ev: the key event to check
   Returns:
   - bool: true for typed characters, Tab, Enter, Backspace and Delete
 */
func isEditKey(ev *tcell.EventKey) bool {

	switch ev.Key() {

	case tcell.KeyRune:

		return ev.Modifiers()&(tcell.ModCtrl|tcell.ModAlt) == 0

	case tcell.KeyTab, tcell.KeyEnter, tcell.KeyBackspace, tcell.KeyBackspace2, tcell.KeyDelete:

		return true
	}

	return false
}

/* Inserts a character at the cursor, replacing the marked text.
   Parameters:
   - r: the character to insert
 */
func (p *CodingPanel) insert(r rune) {

	if !p.replaceSelection(editInsert) {
		p.beginEdit(editInsert)
	}

	if !p.pasting {

		switch r {

		case '}':
			p.alignClosingBracket('{', '}')

		case ')':
			p.alignClosingBracket('(', ')')

		case ']':
			p.alignClosingBracket('[', ']')
		}
	}

	line := p.lines[p.row]
	line = append(line[:p.col], append([]rune{r}, line[p.col:]...)...)
	p.lines[p.row] = line
	p.col++
	p.changed()
}

/* Re-aligns the current line before a closing bracket is typed. If only
   whitespace is left of the cursor, the line's indentation is replaced by
   the indentation of the line holding the matching opening bracket.
   Parameters:
   - open: the opening bracket character
   - close: the closing bracket character
 */
func (p *CodingPanel) alignClosingBracket(open, close rune) {
	line := p.lines[p.row]

	for _, c := range line[:p.col] {

		if c != ' ' && c != '\t' {

			return
		}
	}

	openRow := p.matchingOpenRow(open, close)

	if openRow < 0 {

		return
	}

	var indent []rune

	for _, c := range p.lines[openRow] {

		if c != ' ' && c != '\t' {
			break
		}

		indent = append(indent, c)
	}

	p.lines[p.row] = append(indent, line[p.col:]...)
	p.col = len(indent)
}

/* Finds the line holding the opening bracket that is not yet closed before
   the cursor. Brackets inside strings, characters and comments are not
   recognized, so the result is a best guess.
   Parameters:
   - open: the opening bracket character
   - close: the closing bracket character
   Returns:
   - int: the line index of the opening bracket, -1 if there is none
 */
func (p *CodingPanel) matchingOpenRow(open, close rune) int {
	depth := 0

	for row := p.row; row >= 0; row-- {
		line := p.lines[row]
		end := len(line)

		if row == p.row {
			end = p.col
		}

		for i := end - 1; i >= 0; i-- {

			switch line[i] {

			case close:
				depth++

			case open:

				if depth == 0 {

					return row
				}

				depth--
			}
		}
	}

	return -1
}

/* Inserts spaces up to the next tab stop instead of a tab character.
 */
func (p *CodingPanel) insertTab() {
	count := tabWidth - visualColumn(p.lines[p.row], p.col)%tabWidth

	for i := 0; i < count; i++ {
		p.insert(' ')
	}
}

/* Splits the line at the cursor. The new line keeps the indentation of
   the current line unless text is being pasted.
 */
func (p *CodingPanel) newLine() {
	kind := editNewLine

	if p.pasting {
		kind = editInsert
	}

	if !p.replaceSelection(kind) {
		p.beginEdit(kind)
	}

	line := p.lines[p.row]
	head := append([]rune{}, line[:p.col]...)
	tail := line[p.col:]
	var indent []rune

	if !p.pasting {

		for _, r := range head {

			if r != ' ' && r != '\t' {
				break
			}

			indent = append(indent, r)
		}
	}

	next := append(append([]rune{}, indent...), tail...)
	p.lines[p.row] = head
	p.lines = append(p.lines[:p.row+1], append([][]rune{next}, p.lines[p.row+1:]...)...)
	p.row++
	p.col = len(indent)
	p.changed()
}

/* Deletes the character left of the cursor or joins the line with the
   previous one at the start of a line.
 */
func (p *CodingPanel) backspace() {

	if p.replaceSelection(editDelete) {

		return
	}

	if p.col == 0 && p.row == 0 {

		return
	}

	p.beginEdit(editDelete)

	if p.col > 0 {
		line := p.lines[p.row]
		p.lines[p.row] = append(line[:p.col-1], line[p.col:]...)
		p.col--
		p.changed()

		return
	}

	previous := p.lines[p.row-1]
	p.col = len(previous)
	p.lines[p.row-1] = append(previous, p.lines[p.row]...)
	p.lines = append(p.lines[:p.row], p.lines[p.row+1:]...)
	p.row--
	p.changed()
}

/* Deletes the character under the cursor or joins the next line at the
   end of a line.
 */
func (p *CodingPanel) deleteForward() {

	if p.replaceSelection(editDelete) {

		return
	}

	line := p.lines[p.row]

	if p.col >= len(line) && p.row+1 >= len(p.lines) {

		return
	}

	p.beginEdit(editDelete)

	if p.col < len(line) {
		p.lines[p.row] = append(line[:p.col], line[p.col+1:]...)
		p.changed()

		return
	}

	p.lines[p.row] = append(line, p.lines[p.row+1]...)
	p.lines = append(p.lines[:p.row+1], p.lines[p.row+2:]...)
	p.changed()
}

/* Moves the cursor one character left, wrapping to the previous line.
 */
func (p *CodingPanel) moveLeft() {

	if p.col > 0 {
		p.col--

		return
	}

	if p.row > 0 {
		p.row--
		p.col = len(p.lines[p.row])
	}
}

/* Moves the cursor one character right, wrapping to the next line.
 */
func (p *CodingPanel) moveRight() {

	if p.col < len(p.lines[p.row]) {
		p.col++

		return
	}

	if p.row+1 < len(p.lines) {
		p.row++
		p.col = 0
	}
}

/* Moves the cursor up or down by a number of lines, keeping the visual
   column where possible.
   Parameters:
   - delta: the number of lines to move, negative to move up
 */
func (p *CodingPanel) moveRows(delta int) {
	p.row = clamp(p.row+delta, 0, len(p.lines)-1)
	p.col = indexAtColumn(p.lines[p.row], p.wantCol)
}

/* Moves the editor cursor to the clicked text position and starts mouse
   marking there; dragging then marks text with HandleDrag.
   Parameters:
   - x: the column of the click
   - y: the row of the click
 */
func (p *CodingPanel) HandleClick(x, y int) {
	p.dragging = false

	if p.path == "" || p.clickFindBar(y) || !p.textArea.contains(x, y) {

		return
	}

	p.lastEdit = editNone
	p.clearSelection()
	p.moveToScreen(x, y)
	p.startSelection()
	p.dragging = true
}

/* Extends the mouse marking to the position the mouse was dragged to.
   Positions outside the text area are clamped to it, so dragging above or
   below it scrolls the text.
   Parameters:
   - x: the column of the mouse
   - y: the row of the mouse
 */
func (p *CodingPanel) HandleDrag(x, y int) {

	if !p.dragging || p.path == "" || p.textArea.W < 1 || p.textArea.H < 1 {

		return
	}

	p.moveToScreen(x, y)
}

/* Ends mouse marking when the mouse button is released.
 */
func (p *CodingPanel) HandleRelease() {
	p.dragging = false
}

/* Moves the cursor to the text at a screen position. Rows above or below
   the text area move one line beyond the visible lines.
   Parameters:
   - x: the column of the position
   - y: the row of the position
 */
func (p *CodingPanel) moveToScreen(x, y int) {
	y = clamp(y, p.textArea.Y-1, p.textArea.Y+p.textArea.H)
	x = clamp(x, p.textArea.X, p.textArea.X+p.textArea.W)
	p.row = clamp(p.top+y-p.textArea.Y, 0, len(p.lines)-1)
	p.col = indexAtColumn(p.lines[p.row], p.left+x-p.textArea.X)
	p.wantCol = visualColumn(p.lines[p.row], p.col)
}

/* Scrolls the editor with the mouse wheel by moving the cursor.
   Parameters:
   - delta: -1 to scroll up, 1 to scroll down
 */
func (p *CodingPanel) HandleWheel(delta int) {

	if p.path == "" {

		return
	}

	p.clearSelection()
	p.moveRows(delta * wheelLines)
}

/* Called when the coding panel gains focus.
 */
func (p *CodingPanel) Focus() {}

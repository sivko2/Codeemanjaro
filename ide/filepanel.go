package ide

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/gdamore/tcell/v2"
)

// Interval at which the file panel checks its directory for added or
// deleted files.
const fileRefreshInterval = time.Second

// Name of the entry that moves one directory level up.
const parentEntry = ".."

// Style of a directory entry.
var dirStyle = tcell.StyleDefault.Foreground(tcell.ColorAqua).Bold(true)

// Style of a file entry.
var fileStyle = tcell.StyleDefault

// Style of the selected entry while the panel has focus.
var selectedFocusStyle = tcell.StyleDefault.Background(tcell.ColorTeal).Foreground(tcell.ColorBlack)

// Style of the selected entry while the panel has no focus.
var selectedStyle = tcell.StyleDefault.Background(tcell.ColorDimGray).Foreground(tcell.ColorWhite)

// Style of error messages in the file panel.
var fileErrorStyle = tcell.StyleDefault.Foreground(tcell.ColorRed)

// FileEntry is one item listed in the file panel.
type FileEntry struct {
	// Name of the file or directory.
	name string

	// True if the entry is a directory or the parent entry.
	isDir bool
}

// FilePanel lists the files and directories of the current directory.
type FilePanel struct {
	// Working directory of the application; the panel never leaves it.
	root string

	// Directory whose content is listed.
	dir string

	// Listed entries, the parent entry first, then directories, then files.
	entries []FileEntry

	// Index of the selected entry.
	selected int

	// Index of the first visible entry.
	scroll int

	// Error from reading the directory, empty if none.
	err string

	// Short message about the last action, cleared by the next key.
	notice string

	// Function that opens a file in the coding panel.
	openFile func(path string)

	// Screen area of the entry list at the last draw, used for mouse clicks.
	listArea Rect
}

/* Creates a file panel listing the given working directory.
   Parameters:
   - root: the working directory of the application
   - openFile: the function that opens a file in the coding panel
   Returns:
   - *FilePanel: the new panel
 */
func newFilePanel(root string, openFile func(path string)) *FilePanel {
	p := &FilePanel{root: root, dir: root, openFile: openFile}
	p.reload("")

	return p
}

/* Returns the title of the file panel: the current directory relative to
   the working directory.
   Returns:
   - string: the title
 */
func (p *FilePanel) Title() string {
	rel, err := filepath.Rel(p.root, p.dir)

	if err != nil || rel == "." {

		return "Files: ."
	}

	return "Files: ./" + filepath.ToSlash(rel)
}

/* Reads the current directory and rebuilds the entry list.
   Parameters:
   - selectName: the name of the entry to select, empty to keep the index
 */
func (p *FilePanel) reload(selectName string) {
	p.entries = nil
	p.err = ""

	if p.dir != p.root {
		p.entries = append(p.entries, FileEntry{name: parentEntry, isDir: true})
	}

	items, err := os.ReadDir(p.dir)

	if err != nil {
		p.err = err.Error()
	}

	var dirs, files []FileEntry

	for _, item := range items {
		entry := FileEntry{name: item.Name(), isDir: p.isDirectory(item)}

		if entry.isDir {
			dirs = append(dirs, entry)
		} else {
			files = append(files, entry)
		}
	}

	sortEntries(dirs)
	sortEntries(files)
	p.entries = append(p.entries, dirs...)
	p.entries = append(p.entries, files...)

	if selectName != "" {
		p.selected = 0

		for i, entry := range p.entries {

			if entry.name == selectName {
				p.selected = i

				break
			}
		}
	}

	p.clampSelection()
}

/* Reloads the listing when files or directories were added to or deleted
   from the current directory, for example by a build in the console. The
   selected entry stays selected; if it was deleted, the selection keeps
   its position. If the current directory itself was deleted, the panel
   moves up to the nearest existing directory inside the working directory.
   Returns:
   - bool: true if the listing changed
 */
func (p *FilePanel) refreshIfChanged() bool {
	dir := p.dir

	for dir != p.root {
		info, err := os.Stat(dir)

		if err == nil && info.IsDir() {

			break
		}

		dir = filepath.Dir(dir)
	}

	if dir != p.dir {
		p.dir = dir
		p.selected = 0
		p.reload("")

		return true
	}

	old := p.entries
	selectedName := ""

	if p.selected < len(old) {
		selectedName = old[p.selected].name
	}

	index := p.selected
	p.reload("")

	if sameEntries(old, p.entries) {

		return false
	}

	p.selected = index

	for i, entry := range p.entries {

		if entry.name == selectedName {
			p.selected = i

			break
		}
	}

	p.clampSelection()

	return true
}

/* Reports whether two listings have the same entries in the same order.
   Parameters:
   - a: the first listing
   - b: the second listing
   Returns:
   - bool: true if both listings are equal
 */
func sameEntries(a, b []FileEntry) bool {

	if len(a) != len(b) {

		return false
	}

	for i := range a {

		if a[i] != b[i] {

			return false
		}
	}

	return true
}

/* Reports whether a directory item is a directory, following symbolic links.
   Parameters:
   - item: the directory item
   Returns:
   - bool: true if the item is or points to a directory
 */
func (p *FilePanel) isDirectory(item os.DirEntry) bool {

	if item.IsDir() {

		return true
	}

	if item.Type()&os.ModeSymlink == 0 {

		return false
	}

	info, err := os.Stat(filepath.Join(p.dir, item.Name()))

	return err == nil && info.IsDir()
}

/* Sorts entries by name, ignoring letter case.
   Parameters:
   - entries: the entries to sort in place
 */
func sortEntries(entries []FileEntry) {
	sort.Slice(entries, func(i, j int) bool {

		return strings.ToLower(entries[i].name) < strings.ToLower(entries[j].name)
	})
}

/* Keeps the selected index within the entry list.
 */
func (p *FilePanel) clampSelection() {

	if p.selected >= len(p.entries) {
		p.selected = len(p.entries) - 1
	}

	if p.selected < 0 {
		p.selected = 0
	}
}

/* Draws the entry list, scrolling so that the selected entry is visible,
   and messages such as "<file> is a binary file" below it.
   Parameters:
   - screen: the screen to draw on
   - area: the inner area of the panel
   - focused: true if the panel has focus
 */
func (p *FilePanel) Draw(screen tcell.Screen, area Rect, focused bool) {

	if area.H < 1 || area.W < 1 {

		return
	}

	rows := area.H
	y := area.Y
	p.listArea = Rect{}

	// Messages such as "<file> is a binary file" are shown at the bottom
	// of the panel, below the list.
	for _, message := range []string{p.notice, p.err} {

		if message != "" && rows > 0 {
			rows--
			drawLine(screen, area.X, y+rows, area.W, message, fileErrorStyle)
		}
	}

	if rows < 1 {

		return
	}

	p.listArea = Rect{X: area.X, Y: y, W: area.W, H: rows}

	if p.selected < p.scroll {
		p.scroll = p.selected
	}

	if p.selected >= p.scroll+rows {
		p.scroll = p.selected - rows + 1
	}

	for i := 0; i < rows && p.scroll+i < len(p.entries); i++ {
		index := p.scroll + i
		entry := p.entries[index]
		style := fileStyle
		text := " " + entry.name

		if entry.isDir {
			style = dirStyle

			if entry.name != parentEntry {
				text += "/"
			}
		}

		if index == p.selected {
			style = selectedStyle

			if focused {
				style = selectedFocusStyle
			}
		}

		drawLine(screen, area.X, y+i, area.W, text, style)
	}
}

/* Processes navigation keys while the file panel has focus.
   Parameters:
   - ev: the key event
 */
func (p *FilePanel) HandleKey(ev *tcell.EventKey) {
	p.notice = ""

	switch ev.Key() {

	case tcell.KeyUp:
		p.selected--

	case tcell.KeyDown:
		p.selected++

	case tcell.KeyPgUp:
		p.selected -= 10

	case tcell.KeyPgDn:
		p.selected += 10

	case tcell.KeyHome:
		p.selected = 0

	case tcell.KeyEnd:
		p.selected = len(p.entries) - 1

	case tcell.KeyEnter:
		p.open()
	}

	p.clampSelection()
}

/* Called when the file panel gains focus; refreshes the listing so that
   changes made in the console are visible.
 */
func (p *FilePanel) Focus() {

	if p.selected < len(p.entries) {
		p.reload(p.entries[p.selected].name)

		return
	}

	p.reload("")
}

/* Selects the clicked entry and opens it as if Enter was pressed.
   Parameters:
   - x: the column of the click
   - y: the row of the click
 */
func (p *FilePanel) HandleClick(x, y int) {

	if !p.listArea.contains(x, y) {

		return
	}

	index := p.scroll + y - p.listArea.Y

	if index >= len(p.entries) {

		return
	}

	p.notice = ""
	p.selected = index
	p.open()
}

/* Moves the selection with the mouse wheel.
   Parameters:
   - delta: -1 to move up, 1 to move down
 */
func (p *FilePanel) HandleWheel(delta int) {
	p.selected += delta
	p.clampSelection()
}

/* Opens the selected entry. Moves one level up for the parent entry, into
   the directory for a directory entry and opens supported source files in
   the coding panel.
 */
func (p *FilePanel) open() {

	if p.selected >= len(p.entries) {

		return
	}

	entry := p.entries[p.selected]

	if !entry.isDir {
		p.openSourceFile(filepath.Join(p.dir, entry.name))

		return
	}

	if entry.name == parentEntry {
		left := filepath.Base(p.dir)
		p.dir = filepath.Dir(p.dir)
		p.reload(left)

		return
	}

	target := filepath.Join(p.dir, entry.name)

	if !p.insideRoot(target) {
		p.notice = entry.name + " is outside the working directory"

		return
	}

	p.dir = target
	p.selected = 0
	p.scroll = 0
	p.reload("")
}

/* Opens a file in the coding panel if it is a text file or empty and it
   lies within the working directory. Binary files are not opened.
   Parameters:
   - path: the path of the file
 */
func (p *FilePanel) openSourceFile(path string) {

	if !p.insideRoot(path) {
		p.notice = filepath.Base(path) + " is outside the working directory"

		return
	}

	text, err := isTextFile(path)

	if err != nil {
		p.notice = err.Error()

		return
	}

	if !text {
		p.notice = filepath.Base(path) + " is a binary file"

		return
	}

	p.openFile(path)
}

/* Reports whether a path, with symbolic links resolved, lies within the
   working directory.
   Parameters:
   - path: the path to check
   Returns:
   - bool: true if the path is the working directory or below it
 */
func (p *FilePanel) insideRoot(path string) bool {
	root, err := filepath.EvalSymlinks(p.root)

	if err != nil {

		return false
	}

	resolved, err := filepath.EvalSymlinks(path)

	if err != nil {

		return false
	}

	rel, err := filepath.Rel(root, resolved)

	if err != nil {

		return false
	}

	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}

/* Creates a new empty file in the current directory and selects it. The
   name may contain subdirectories, which are created as needed, but the
   file must stay within the working directory.
   Parameters:
   - name: the name of the new file, relative to the current directory
   Returns:
   - string: the path of the created file
   - string: an error message, empty if the file was created
 */
func (p *FilePanel) createFile(name string) (string, string) {
	name = strings.TrimSpace(name)

	if name == "" {

		return "", "Enter a file name"
	}

	clean := filepath.Clean(filepath.FromSlash(name))

	if filepath.IsAbs(clean) || filepath.VolumeName(clean) != "" || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {

		return "", "The file must be inside the working directory"
	}

	if strings.HasSuffix(name, "/") || strings.HasSuffix(name, string(filepath.Separator)) || clean == "." {

		return "", "Enter a file name, not a directory"
	}

	path := filepath.Join(p.dir, clean)
	parent := filepath.Dir(path)

	if err := os.MkdirAll(parent, 0o755); err != nil {

		return "", err.Error()
	}

	if !p.insideRoot(parent) {

		return "", "The file must be inside the working directory"
	}

	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)

	if err != nil {

		if os.IsExist(err) {

			return "", filepath.Base(path) + " already exists"
		}

		return "", err.Error()
	}

	file.Close()
	first := strings.Split(filepath.ToSlash(clean), "/")[0]
	p.reload(first)
	p.notice = ""

	return path, ""
}

/* Returns the selected file. Directories and the parent entry are not
   files.
   Returns:
   - string: the path of the selected file, empty if no file is selected
   - string: a message why nothing can be deleted, empty if a file is selected
 */
func (p *FilePanel) selectedFile() (string, string) {

	if p.selected < 0 || p.selected >= len(p.entries) {

		return "", "No file selected"
	}

	entry := p.entries[p.selected]

	if entry.isDir {

		return "", "Only files can be deleted"
	}

	return filepath.Join(p.dir, entry.name), ""
}

/* Deletes a file and refreshes the listing; the selection stays at the
   same position, so it moves to the next entry.
   Parameters:
   - path: the path of the file to delete
   Returns:
   - string: an error message, empty if the file was deleted
 */
func (p *FilePanel) deleteFile(path string) string {

	if err := os.Remove(path); err != nil {

		return err.Error()
	}

	p.reload("")
	p.notice = filepath.Base(path) + " deleted"

	return ""
}

/* Returns the current directory relative to the working directory, for
   showing to the user.
   Returns:
   - string: e.g. "." or "./src"
 */
func (p *FilePanel) relativeDir() string {
	rel, err := filepath.Rel(p.root, p.dir)

	if err != nil || rel == "." {

		return "."
	}

	return "./" + filepath.ToSlash(rel)
}

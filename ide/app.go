package ide

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/mattn/go-runewidth"
)

// Style used for the outline border.
var borderStyle = tcell.StyleDefault.Foreground(tcell.ColorTeal)

// Style used for the title on the top border.
var titleStyle = tcell.StyleDefault.Foreground(tcell.ColorYellow).Bold(true)

// Style used for the key hints on the bottom border.
var statusStyle = tcell.StyleDefault.Foreground(tcell.ColorSilver)

// Style used for the detected project language on the bottom border.
var languageStyle = tcell.StyleDefault.Foreground(tcell.ColorAqua)

// Key hints shown on the bottom border.
const keyHints = " Shift+Tab Focus │ F9 Help │ F12 About │ F10 Quit "

// Text before the project root path in the title on the top border.
const mainTitlePrefix = "Codeemanjaro by kendoka Roman - "

// Preferred width of the file panel as a fraction (1/n) of the screen width.
const filePanelDivisor = 4

// Minimum width of the file panel in cells.
const filePanelMinWidth = 20

// Maximum width of the file panel in cells.
const filePanelMaxWidth = 40

// Preferred height of the console panel as a fraction (1/n) of the screen height.
const consolePanelDivisor = 3

// Minimum height of the console panel in cells.
const consolePanelMinHeight = 6

// SaveRequest is the data of the interrupt event that asks the event loop
// to auto-save the file open in the coding panel.
type SaveRequest struct{}

// RefreshRequest is the data of the interrupt event that asks the event
// loop to check the file panel's directory for added or deleted files.
type RefreshRequest struct{}

// Focus identifies one of the main screen panels.
type Focus int

// Panel identifiers in the order Shift+Tab cycles through them.
const (
	// The coding panel in the center.
	FocusCoding Focus = iota

	// The file panel on the left.
	FocusFiles

	// The console panel at the bottom.
	FocusConsole

	// Number of panels.
	focusCount
)

// App holds the state of the running Codeemanjaro application.
type App struct {
	// Directory the application works in; only it and its subdirectories are used.
	workDir string

	// Terminal screen the application draws on.
	screen tcell.Screen

	// Central panel for editing code.
	coding *CodingPanel

	// Left panel listing files.
	files *FilePanel

	// Bottom panel running a shell.
	console *ConsolePanel

	// True if the coding panel is shown.
	showCoding bool

	// True if the file panel is shown.
	showFiles bool

	// True if the console panel is shown.
	showConsole bool

	// Panel that receives key events.
	focus Focus

	// True while a redraw request is waiting in the event queue.
	redrawPending atomic.Bool

	// Mouse buttons held at the last mouse event, used to detect new presses.
	lastButtons tcell.ButtonMask

	// True while the About dialog is shown; it takes all key input.
	showAbout bool

	// Screen area of the CLOSE button of the About dialog.
	aboutButton Rect

	// Help dialog; while it is shown it takes all key input.
	help HelpDialog

	// Popup dialog for quitting, creating a file and going to a line;
	// while it is shown it takes all key input.
	dialog Dialog

	// True once the user confirmed closing the application.
	quit bool

	// Detected programming language of the project.
	language ProjectLanguage
}

/* Creates a new application bound to the given working directory with all
   panels shown and focus on the file panel.
   Parameters:
   - workDir: the directory the application works in
   Returns:
   - *App: the newly created application
 */
func newApp(workDir string) *App {
	a := &App{
		workDir:     workDir,
		showCoding:  true,
		showFiles:   true,
		showConsole: true,
		focus:       FocusFiles,
	}
	a.coding = newCodingPanel(workDir, a.requestSave)
	a.coding.copyToSystem = a.setSystemClipboard
	a.files = newFilePanel(workDir, a.openFile)
	a.console = newConsolePanel(workDir, a.requestRedraw)
	a.detectLanguage()

	return a
}

/* Detects the programming language of the project in the working
   directory and passes it to the coding panel.
 */
func (a *App) detectLanguage() {
	a.language = detectProjectLanguage(a.workDir)
	a.coding.setProject(a.language)
}

/* Runs the application. Switches the terminal to the alternate screen,
   processes events until the user quits and switches back to the original
   screen on exit.
   Returns:
   - error: an error if the terminal could not be initialized
 */
func (a *App) run() error {
	screen, err := tcell.NewScreen()

	if err != nil {

		return err
	}

	if err := screen.Init(); err != nil {

		return err
	}

	a.screen = screen

	// Fini restores the original terminal screen, also when a panic occurs.
	defer func() {
		r := recover()
		a.coding.save()
		a.console.stop()
		screen.Fini()

		if r != nil {
			panic(r)
		}
	}()

	screen.SetStyle(tcell.StyleDefault)
	screen.EnablePaste()
	screen.EnableMouse(tcell.MouseButtonEvents | tcell.MouseDragEvents)
	_, _, console := a.layout()
	a.console.resize(console.inner().W, console.inner().H)
	a.console.start()
	go a.requestFileRefreshes()
	a.draw()

	for {
		event := screen.PollEvent()

		switch ev := event.(type) {

		case *tcell.EventResize:
			screen.Sync()

		case *tcell.EventInterrupt:

			switch ev.Data().(type) {

			case SaveRequest:
				a.coding.save()

			case RefreshRequest:
				a.files.refreshIfChanged()

			default:
				a.redrawPending.Store(false)
			}

		case *tcell.EventMouse:
			a.handleMouse(ev)

		case *tcell.EventPaste:
			a.coding.pasting = ev.Start()

		case *tcell.EventKey:
			a.handleKey(ev)

			if a.quit {

				return nil
			}

		case nil:

			return nil
		}

		a.coding.reloadIfChanged()
		a.draw()
	}
}

/* Asks the event loop at a fixed interval to check the file panel's
   directory, so that files added or deleted by other programs show up.
   Runs in its own goroutine for the lifetime of the application; a request
   that does not fit into a full event queue is dropped.
 */
func (a *App) requestFileRefreshes() {
	ticker := time.NewTicker(fileRefreshInterval)
	defer ticker.Stop()

	for range ticker.C {
		_ = a.screen.PostEvent(tcell.NewEventInterrupt(RefreshRequest{}))
	}
}

/* Asks the event loop to redraw the screen. It is safe to call from any
   goroutine and sends at most one pending request.
 */
func (a *App) requestRedraw() {

	if a.screen == nil || !a.redrawPending.CompareAndSwap(false, true) {

		return
	}

	if err := a.screen.PostEvent(tcell.NewEventInterrupt(nil)); err != nil {
		a.redrawPending.Store(false)
	}
}

/* Puts text on the system clipboard through the terminal (OSC 52), where
   the terminal supports it.
   Parameters:
   - text: the text to copy
 */
func (a *App) setSystemClipboard(text string) {

	if a.screen != nil {
		a.screen.SetClipboard([]byte(text))
	}
}

/* Asks the event loop to save the file open in the coding panel. It is
   safe to call from any goroutine.
 */
func (a *App) requestSave() {

	if a.screen != nil {
		a.screen.PostEvent(tcell.NewEventInterrupt(SaveRequest{}))
	}
}

/* Opens a file in the coding panel, shows the panel if it was hidden and
   moves focus to it.
   Parameters:
   - path: the path of the file to open
 */
func (a *App) openFile(path string) {

	if err := a.coding.open(path); err == nil {
		a.showCoding = true
		a.setFocus(FocusCoding)
	}
}

/* Handles global keys and passes other keys to the panel with focus.
   While the About dialog is shown, only Enter and Esc are handled; they
   close it. While the Help dialog is shown, all keys go to it.
   Parameters:
   - ev: the key event
 */
func (a *App) handleKey(ev *tcell.EventKey) {

	if a.dialog.visible {
		a.dialog.HandleKey(ev, a.coding.pasting)

		return
	}

	if a.showAbout {

		if isAboutCloseKey(ev) {
			a.showAbout = false
		}

		return
	}

	if a.help.visible {
		a.help.HandleKey(ev)

		return
	}

	codingKeys := a.focus == FocusCoding && a.coding.path != ""

	switch {

	case isQuitKey(ev):
		a.askQuit()

	case isHelpKey(ev):
		a.help.open()

	case isAboutKey(ev):
		a.showAbout = true

	case isShowAllKey(ev):
		a.showCoding = true
		a.showFiles = true
		a.showConsole = true

	case isToggleCodingKey(ev):
		a.showCoding = !a.showCoding
		a.ensureFocusVisible()

	case isToggleFilesKey(ev):
		a.showFiles = !a.showFiles
		a.ensureFocusVisible()

	case isToggleConsoleKey(ev):
		a.showConsole = !a.showConsole
		a.ensureFocusVisible()

	case isNextFocusKey(ev):
		a.moveFocus(1)

	case isBuildKey(ev):
		a.runProjectCommand(false)

	case isRunKey(ev):
		a.runProjectCommand(true)

	case !a.isVisible(a.focus):

		return

	case a.focus == FocusFiles && ctrlLetter(ev) == 'n':
		a.askNewFile()

	case a.focus == FocusFiles && ev.Key() == tcell.KeyDelete && ev.Modifiers() == tcell.ModNone:
		a.askDeleteFile()

	case codingKeys && ctrlLetter(ev) == 'g' && a.coding.find.mode == findClosed:
		a.askGoToLine()

	default:
		a.focusedPanel().HandleKey(ev)
	}
}

/* Opens the dialog that asks whether to close the application. NO has
   focus, so that Enter alone does not close it.
 */
func (a *App) askQuit() {
	a.dialog.openConfirm("Quit", "Do you really want to close the application?", []string{"YES", "NO"}, func(button int, text string) string {
		a.quit = button == 0

		return ""
	})
	a.dialog.focus = 1
}

/* Asks whether to delete the file selected in the file panel and deletes
   it on YES. NO has focus, so that Enter alone does not delete anything.
   A deleted file that is open in the coding panel is closed there.
 */
func (a *App) askDeleteFile() {
	path, msg := a.files.selectedFile()

	if msg != "" {
		a.files.notice = msg

		return
	}

	rel, err := filepath.Rel(a.workDir, path)

	if err != nil {
		rel = path
	}

	message := "Do you really want to delete " + filepath.ToSlash(rel) + "?"
	a.dialog.openConfirm("Delete file", message, []string{"YES", "NO"}, func(button int, text string) string {

		if button != 0 {

			return ""
		}

		open := a.coding.path == filepath.Clean(path)

		if open {
			a.coding.save()
		}

		if errMsg := a.files.deleteFile(path); errMsg != "" {
			a.files.notice = errMsg

			return ""
		}

		if open {
			a.coding.closeFile()
		}

		a.detectLanguage()

		return ""
	})
	a.dialog.focus = 1
}

/* Opens the dialog that asks for the name of a new empty file in the
   current directory of the file panel. The created file, which is empty,
   is opened in the coding panel.
 */
func (a *App) askNewFile() {
	prompt := "Name of the new file in " + a.files.relativeDir() + ":"
	a.dialog.openInput("New file", prompt, "", func(text string) string {
		path, errMsg := a.files.createFile(text)

		if errMsg != "" {

			return errMsg
		}

		a.detectLanguage()
		a.openFile(path)

		return ""
	})
}

/* Opens the dialog that asks for a line number and moves the editor
   cursor to that line.
 */
func (a *App) askGoToLine() {
	count := a.coding.lineCount()
	prompt := fmt.Sprintf("Line number (1-%d):", count)
	a.dialog.openInput("Go to line", prompt, "", func(text string) string {
		line, err := strconv.Atoi(strings.TrimSpace(text))

		if err != nil || line < 1 {

			return fmt.Sprintf("Enter a number from 1 to %d", count)
		}

		a.coding.goToLine(line)

		return ""
	})
}

/* Handles mouse events. A left click on a panel without focus gives it
   focus, a left click on the panel with focus is passed to it, and the
   wheel is passed to the panel under the pointer. Moving the mouse with
   the left button held marks text in the coding panel. While the Help dialog
   is shown, the wheel scrolls it; while a dialog is shown, clicks are
   ignored.
   Parameters:
   - ev: the mouse event
 */
func (a *App) handleMouse(ev *tcell.EventMouse) {
	buttons := ev.Buttons()
	pressed := buttons&tcell.Button1 != 0 && a.lastButtons&tcell.Button1 == 0
	held := buttons&tcell.Button1 != 0 && a.lastButtons&tcell.Button1 != 0
	released := buttons&tcell.Button1 == 0 && a.lastButtons&tcell.Button1 != 0
	a.lastButtons = buttons

	if released {
		a.coding.HandleRelease()
	}

	if a.dialog.visible {

		if pressed {
			x, y := ev.Position()
			a.dialog.HandleClick(x, y)
		}

		return
	}

	if a.showAbout {

		if pressed {
			x, y := ev.Position()

			if a.aboutButton.contains(x, y) {
				a.showAbout = false
			}
		}

		return
	}

	if a.help.visible {

		if buttons&tcell.WheelUp != 0 {
			a.help.HandleWheel(-1)
		}

		if buttons&tcell.WheelDown != 0 {
			a.help.HandleWheel(1)
		}

		return
	}

	x, y := ev.Position()

	if held && a.focus == FocusCoding && a.showCoding {
		a.coding.HandleDrag(x, y)

		return
	}

	target, ok := a.panelAt(x, y)

	if !ok {

		return
	}

	if buttons&tcell.WheelUp != 0 {
		a.panel(target).HandleWheel(-1)
	}

	if buttons&tcell.WheelDown != 0 {
		a.panel(target).HandleWheel(1)
	}

	if !pressed {

		return
	}

	if target != a.focus {
		a.setFocus(target)

		return
	}

	a.panel(target).HandleClick(x, y)
}

/* Finds the visible panel at a screen position.
   Parameters:
   - x: the column of the position
   - y: the row of the position
   Returns:
   - Focus: the panel at the position
   - bool: false if no panel is at the position
 */
func (a *App) panelAt(x, y int) (Focus, bool) {
	coding, files, console := a.layout()

	if a.showFiles && files.contains(x, y) {

		return FocusFiles, true
	}

	if a.showConsole && console.contains(x, y) {

		return FocusConsole, true
	}

	if a.showCoding && coding.contains(x, y) {

		return FocusCoding, true
	}

	return FocusCoding, false
}

/* Moves focus to the next or previous visible panel.
   Parameters:
   - step: 1 to move forward, -1 to move backward
 */
func (a *App) moveFocus(step int) {
	next := a.focus

	for i := 0; i < int(focusCount); i++ {
		next = (next + Focus(step) + focusCount) % focusCount

		if a.isVisible(next) {
			a.setFocus(next)

			return
		}
	}
}

/* Moves focus to the first visible panel, in the order coding, file and
   console panel, if the panel with focus was hidden. Focus stays where it
   is if no panel is visible.
 */
func (a *App) ensureFocusVisible() {

	if a.isVisible(a.focus) {

		return
	}

	for _, focus := range []Focus{FocusCoding, FocusFiles, FocusConsole} {

		if a.isVisible(focus) {
			a.setFocus(focus)

			return
		}
	}
}

/* Gives focus to the given panel.
   Parameters:
   - focus: the panel to receive focus
 */
func (a *App) setFocus(focus Focus) {

	if focus == a.focus {

		return
	}

	a.focus = focus
	a.focusedPanel().Focus()

	if focus == FocusFiles {
		a.detectLanguage()
	}
}

/* Reports whether the given panel is shown.
   Parameters:
   - focus: the panel to check
   Returns:
   - bool: true if the panel is shown
 */
func (a *App) isVisible(focus Focus) bool {

	switch focus {

	case FocusFiles:

		return a.showFiles

	case FocusConsole:

		return a.showConsole
	}

	return a.showCoding
}

/* Returns the panel that has focus.
   Returns:
   - Panel: the focused panel
 */
func (a *App) focusedPanel() Panel {

	return a.panel(a.focus)
}

/* Returns the panel with the given identifier.
   Parameters:
   - focus: the panel identifier
   Returns:
   - Panel: the panel
 */
func (a *App) panel(focus Focus) Panel {

	switch focus {

	case FocusFiles:

		return a.files

	case FocusConsole:

		return a.console
	}

	return a.coding
}

/* Computes the outer areas of the panels for the current screen size. The
   file panel takes the full height on the left, the console panel lies
   below the coding panel on the right. Without the coding panel the
   console takes the full height; without both of them the file panel
   takes the full width.
   Returns:
   - Rect: the area of the coding panel, zero size if hidden
   - Rect: the area of the file panel, zero size if hidden
   - Rect: the area of the console panel, zero size if hidden
 */
func (a *App) layout() (Rect, Rect, Rect) {
	width, height := a.screen.Size()
	inner := Rect{X: 0, Y: 0, W: width, H: height}.inner()
	var files, console Rect

	if a.showFiles {
		fileW := clamp(inner.W/filePanelDivisor, filePanelMinWidth, filePanelMaxWidth)
		fileW = min(fileW, inner.W/2)

		if !a.showCoding && !a.showConsole {
			fileW = inner.W
		}

		files = Rect{X: inner.X, Y: inner.Y, W: fileW, H: inner.H}
	}

	right := Rect{X: inner.X + files.W, Y: inner.Y, W: inner.W - files.W, H: inner.H}

	if a.showConsole {
		consoleH := clamp(inner.H/consolePanelDivisor, consolePanelMinHeight, inner.H/2)

		if !a.showCoding {
			consoleH = right.H
		}

		console = Rect{X: right.X, Y: right.Y + right.H - consoleH, W: right.W, H: consoleH}
	}

	var coding Rect

	if a.showCoding {
		coding = Rect{X: right.X, Y: right.Y, W: right.W, H: right.H - console.H}
	}

	return coding, files, console
}

/* Limits a value to a range, preferring the upper limit if the range is empty.
   Parameters:
   - value: the value to limit
   - low: the lowest allowed value
   - high: the highest allowed value
   Returns:
   - int: the limited value
 */
func clamp(value, low, high int) int {

	if value < low {
		value = low
	}

	if value > high {
		value = high
	}

	return value
}

/* Redraws the whole screen to fit its current size.
 */
func (a *App) draw() {
	a.screen.Clear()
	a.screen.HideCursor()
	width, height := a.screen.Size()

	if width < 2 || height < 2 {
		a.screen.Show()

		return
	}

	drawBox(a.screen, Rect{X: 0, Y: 0, W: width, H: height}, borderStyle)
	drawCentered(a.screen, 1, 0, width-2, " "+mainTitlePrefix+a.workDir+" ", titleStyle)
	drawCentered(a.screen, 1, height-1, width-2, keyHints, statusStyle)
	language := " " + a.language.String() + " "

	if width-2 >= runewidth.StringWidth(keyHints)+2*runewidth.StringWidth(language)+4 {
		drawText(a.screen, 2, height-1, language, languageStyle)
	}
	coding, files, console := a.layout()

	if a.showCoding {
		drawPanel(a.screen, a.coding, coding, a.focus == FocusCoding)
	}

	if a.showFiles {
		drawPanel(a.screen, a.files, files, a.focus == FocusFiles)
	}

	if a.showConsole {
		drawPanel(a.screen, a.console, console, a.focus == FocusConsole)
	}

	if a.help.visible {
		a.screen.HideCursor()
		a.help.Draw(a.screen, width, height)
	}

	if a.showAbout {
		a.screen.HideCursor()
		a.aboutButton = drawAbout(a.screen, width, height)
	}

	if a.dialog.visible {
		a.screen.HideCursor()
		a.dialog.Draw(a.screen, width, height)
	}

	a.screen.Show()
}

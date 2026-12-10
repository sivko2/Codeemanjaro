package ide

import (
	"unicode"

	"github.com/gdamore/tcell/v2"
)

/* Returns the letter of a Ctrl+letter key event. Terminals and tcell report
   it in three forms: as a control key (KeyCtrlA..KeyCtrlZ), as a rune with
   the Ctrl modifier (kitty keyboard protocol), or as the upper case virtual
   key code with the Ctrl modifier (win32-input-mode in Windows Terminal,
   used for example by WSL).
   Parameters:
   - ev: the key event to check
   Returns:
   - rune: the lower case letter, or 0 if the event is not Ctrl+letter
 */
func ctrlLetter(ev *tcell.EventKey) rune {

	if ev.Modifiers()&tcell.ModCtrl == 0 {

		return 0
	}

	key := ev.Key()

	switch {

	case key >= tcell.KeyCtrlA && key <= tcell.KeyCtrlZ:

		return rune('a' + key - tcell.KeyCtrlA)

	case key >= 'A' && key <= 'Z':

		return rune('a' + key - 'A')

	case key == tcell.KeyRune:
		r := unicode.ToLower(ev.Rune())

		if r >= 'a' && r <= 'z' {

			return r
		}
	}

	return 0
}

/* Reports whether the event is Alt with the given letter.
   Parameters:
   - ev: the key event to check
   - letter: the lower case letter of the combination
   Returns:
   - bool: true if the event matches Alt+letter
 */
func isAltLetter(ev *tcell.EventKey, letter rune) bool {
	mods := ev.Modifiers()

	if mods&tcell.ModAlt == 0 || mods&tcell.ModCtrl != 0 || ev.Key() != tcell.KeyRune {

		return false
	}

	return unicode.ToLower(ev.Rune()) == letter
}

/* Reports whether the event is Shift+Alt with the given letter. Most
   terminals do not report Shift for letters, so an upper case letter with
   Alt counts as Shift+Alt as well.
   Parameters:
   - ev: the key event to check
   - letter: the lower case letter of the combination
   Returns:
   - bool: true if the event matches Shift+Alt+letter
 */
func isShiftAltLetter(ev *tcell.EventKey, letter rune) bool {

	if !isAltLetter(ev, letter) {

		return false
	}

	return ev.Modifiers()&tcell.ModShift != 0 || unicode.IsUpper(ev.Rune())
}

/* Reports whether the event is Alt with the given letter and without
   Shift.
   Parameters:
   - ev: the key event to check
   - letter: the lower case letter of the combination
   Returns:
   - bool: true if the event matches Alt+letter without Shift
 */
func isPlainAltLetter(ev *tcell.EventKey, letter rune) bool {

	return isAltLetter(ev, letter) && !isShiftAltLetter(ev, letter)
}

/* Reports whether the event shows only the coding panel (Shift+Alt+M).
   Parameters:
   - ev: the key event to check
   Returns:
   - bool: true if only the coding panel should be shown
 */
func isSoloCodingKey(ev *tcell.EventKey) bool {

	return isShiftAltLetter(ev, 'm')
}

/* Reports whether the event shows only the file panel (Shift+Alt+F).
   Parameters:
   - ev: the key event to check
   Returns:
   - bool: true if only the file panel should be shown
 */
func isSoloFilesKey(ev *tcell.EventKey) bool {

	return isShiftAltLetter(ev, 'f')
}

/* Reports whether the event shows only the console panel (Shift+Alt+C).
   Parameters:
   - ev: the key event to check
   Returns:
   - bool: true if only the console panel should be shown
 */
func isSoloConsoleKey(ev *tcell.EventKey) bool {

	return isShiftAltLetter(ev, 'c')
}

/* Reports whether the event shows all three panels (Shift+Alt+Enter).
   Terminals with an extended keyboard protocol report it as Enter with
   Shift and Alt. Most terminals send it, like Alt+Enter, as Esc followed
   by a carriage return without Shift, which tcell reports as Alt+Ctrl+M;
   that form is accepted as well.
   Parameters:
   - ev: the key event to check
   Returns:
   - bool: true if all panels should be shown
 */
func isShowAllKey(ev *tcell.EventKey) bool {
	mods := ev.Modifiers()

	if mods&tcell.ModAlt == 0 {

		return false
	}

	if ev.Key() == tcell.KeyEnter {

		return mods&tcell.ModCtrl == 0 && mods&tcell.ModShift != 0
	}

	return ctrlLetter(ev) == 'm'
}

/* Reports whether the event toggles the coding panel (Alt+M).
   Parameters:
   - ev: the key event to check
   Returns:
   - bool: true if the coding panel should be toggled
 */
func isToggleCodingKey(ev *tcell.EventKey) bool {

	return isPlainAltLetter(ev, 'm')
}

/* Reports whether the event toggles the file panel (Alt+F).
   Parameters:
   - ev: the key event to check
   Returns:
   - bool: true if the file panel should be toggled
 */
func isToggleFilesKey(ev *tcell.EventKey) bool {

	return isPlainAltLetter(ev, 'f')
}

/* Reports whether the event toggles the console panel (Alt+C).
   Parameters:
   - ev: the key event to check
   Returns:
   - bool: true if the console panel should be toggled
 */
func isToggleConsoleKey(ev *tcell.EventKey) bool {

	return isPlainAltLetter(ev, 'c')
}

/* Reports whether the event moves focus to the next panel (Shift+Tab).
   Terminals report it either as a back tab or as Tab with Shift.
   Parameters:
   - ev: the key event to check
   Returns:
   - bool: true if focus should move to the next panel
 */
func isNextFocusKey(ev *tcell.EventKey) bool {
	mods := ev.Modifiers()

	if mods&(tcell.ModCtrl|tcell.ModAlt) != 0 {

		return false
	}

	if ev.Key() == tcell.KeyBacktab {

		return true
	}

	return ev.Key() == tcell.KeyTab && mods&tcell.ModShift != 0
}

/* Reports whether the event asks to close the application (F10).
   Parameters:
   - ev: the key event to check
   Returns:
   - bool: true if the quit dialog should open
 */
func isQuitKey(ev *tcell.EventKey) bool {

	return ev.Key() == tcell.KeyF10 && ev.Modifiers() == tcell.ModNone
}

// Escape sequences sent to the shell for special keys, keyed by tcell key.
var keySequences = map[tcell.Key]string{
	tcell.KeyEnter:      "\r",
	tcell.KeyTab:        "\t",
	tcell.KeyBacktab:    "\x1b[Z",
	tcell.KeyBackspace:  "\x7f",
	tcell.KeyBackspace2: "\x7f",
	tcell.KeyEsc:        "\x1b",
	tcell.KeyHome:       "\x1b[H",
	tcell.KeyEnd:        "\x1b[F",
	tcell.KeyInsert:     "\x1b[2~",
	tcell.KeyDelete:     "\x1b[3~",
	tcell.KeyPgUp:       "\x1b[5~",
	tcell.KeyPgDn:       "\x1b[6~",
	tcell.KeyF1:         "\x1bOP",
	tcell.KeyF2:         "\x1bOQ",
	tcell.KeyF3:         "\x1bOR",
	tcell.KeyF4:         "\x1bOS",
	tcell.KeyF5:         "\x1b[15~",
	tcell.KeyF6:         "\x1b[17~",
	tcell.KeyF7:         "\x1b[18~",
	tcell.KeyF8:         "\x1b[19~",
	tcell.KeyF9:         "\x1b[20~",
	tcell.KeyF10:        "\x1b[21~",
	tcell.KeyF11:        "\x1b[23~",
	tcell.KeyF12:        "\x1b[24~",
}

// Final characters of the arrow key sequences, keyed by tcell key.
var arrowKeys = map[tcell.Key]byte{
	tcell.KeyUp:    'A',
	tcell.KeyDown:  'B',
	tcell.KeyRight: 'C',
	tcell.KeyLeft:  'D',
}

/* Encodes a key event into the bytes a terminal would send to the shell.
   Parameters:
   - ev: the key event to encode
   - appCursor: true if the shell enabled application cursor key mode
   Returns:
   - []byte: the bytes to write to the shell, nil if the key is not supported
 */
func encodeKey(ev *tcell.EventKey, appCursor bool) []byte {
	var out []byte

	if ev.Modifiers()&tcell.ModAlt != 0 {
		out = append(out, 0x1b)
	}

	if r := ctrlLetter(ev); r != 0 {

		return append(out, byte(r-'a'+1))
	}

	key := ev.Key()

	switch {

	case key == tcell.KeyRune:

		return append(out, string(ev.Rune())...)

	case arrowKeys[key] != 0:

		if appCursor {

			return append(out, 0x1b, 'O', arrowKeys[key])
		}

		return append(out, 0x1b, '[', arrowKeys[key])

	case keySequences[key] != "":

		return append(out, keySequences[key]...)

	case key < 0x20:

		return append(out, byte(key))
	}

	return nil
}

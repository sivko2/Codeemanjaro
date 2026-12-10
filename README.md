# Codeemanjaro (codee)

Codeemanjaro, also known as **codee**, is a terminal-based IDE for coding, building and
debugging applications written in **C**, **C++** and **Go**. It is written in Go and runs
on Linux, macOS and Windows.

Current version: **v1.1** (the About dialog shows `Codeemanjaro v1.1-b<BUILD>`, where `<BUILD>` is
the number in the `ide/BUILD_COUNTER` file). The title bar shows
`Codeemanjaro by kendoka Roman - <ROOT PATH OF PROJECT>`.

## Features

- Full-screen terminal UI on the alternate screen; the original screen is restored on exit.
- Resizes automatically with the terminal window.
- Works only within the directory it was started in and its subdirectories.
- **Project language detection**: the bottom border shows whether the project is C, C++ or Go.
- **File panel** (left): browse files and directories, open files in the editor, create and delete files.
- **Coding panel** (center): editor with line numbers, scrollbars, auto-save,
  undo/redo, marking text, cut/copy/paste, Find, Find & Replace, Go to line, moving and deleting
  lines and syntax coloring for Go (`*.go`), C (`*.c`, `*.h`) and C++ (`*.cpp`, `*.hpp`; `*.h` too
  in a C++ project).
- **Console panel** (bottom): a shell (bash) for build and run tasks, with a scrollable history
  and reset (Ctrl+R).
- Mouse support: click to focus a panel, open files and place the editor cursor; drag to mark text;
  click dialog buttons.
- **Help dialog** (Ctrl+F1): scrollable overview of all keys.
- **About dialog** (F12): application name, version, description, copyright and a CLOSE button.
- **Quit dialog** (F10): asks YES / NO before closing the application.

## Keys

### Global

| Key         | Action                                                 |
|-------------|--------------------------------------------------------|
| Shift+Tab   | Move focus between the coding, file and console panels |
| Alt+M       | Show/hide the coding panel                             |
| Alt+F       | Show/hide the file panel                               |
| Alt+C       | Show/hide the console panel                            |
| Shift+Alt+M | Show only the coding panel                             |
| Shift+Alt+F | Show only the file panel                               |
| Shift+Alt+C | Show only the console panel                            |
| Shift+Alt+Enter | Show all three panels (Alt+Enter where the terminal does not report Shift) |
| Ctrl+F1     | Show the Help dialog (Enter or Esc closes it)          |
| F12         | Show the About dialog (CLOSE button: Enter, Esc or mouse click closes it) |
| F10         | Close the application; a dialog asks YES or NO         |
| Mouse click | Give focus to the clicked panel                        |

All three panels can be hidden. Without the coding panel the console takes the full height on the
right; without the coding and console panels the file panel takes the full width. Hiding the
panel with focus moves focus to the next visible panel, and opening a file from the file panel
shows the coding panel again.

### Project language

At start-up, and whenever the file panel gets focus or a file is created, codee detects the
language of the project and shows it at the left of the bottom border (`Go`, `C`, `C++` or
`Unknown`). It examines the working directory and its `src` subdirectory:

1. A `go.mod` file means Go.
2. Otherwise the language with the most source files wins (`.go`; `.c`; `.cpp`, `.cc`, `.cxx`,
   `.hpp`, `.hh`, `.hxx`). `.h` files count for neither, as C and C++ both use them.
3. Without source files, the content of a `Makefile` decides (`go build`, `g++`/`CXX`, `gcc`/`$(CC)`).

In a C++ project, `*.h` files are colored as C++; otherwise as C.

### Dialogs

The quit, delete, new file and go to line dialogs work the same way:

| Key                          | Action                                               |
|------------------------------|------------------------------------------------------|
| Typing / Backspace           | Edit the input field                                 |
| Tab, Shift+Tab, Left / Right | Move between the input field and the buttons         |
| Enter                        | Choose the button with focus (OK in the input field) |
| Y / N                        | YES / NO in the quit and delete dialogs              |
| Esc                          | NO / CANCEL                                          |
| Mouse click                  | Choose a button or focus the input field             |

The button with focus is shown in red; the other buttons are dark gray.

### File panel

| Key         | Action                                   |
|-------------|------------------------------------------|
| Up / Down   | Select the previous / next entry         |
| PgUp / PgDn | Move the selection by one page           |
| Home / End  | Select the first / last entry            |
| Enter       | Open the file or enter the directory     |
| Ctrl+N      | Create a new empty file                  |
| Delete      | Delete the selected file (asks first)    |
| Mouse click | Select and open the clicked entry        |
| Mouse wheel | Scroll                                   |

Ctrl+N asks for the name of the new file (OK / CANCEL). The file is created in the directory
shown by the file panel; the name may contain subdirectories (`pkg/util.go`), which are created as
needed, but the file must stay inside the working directory and must not exist yet. The new
file is opened in the editor right away.

Delete removes the selected file after a confirmation dialog (YES / NO; NO is selected, so
Enter alone does not delete anything, and Esc cancels). Directories and `..` cannot be deleted.
If the deleted file is open in the editor, it is closed there and the coding panel shows Editor
again.

Enter (or a mouse click) on a file opens it in the editor if it is a text file or an empty file,
whatever its name or extension. Binary files (a NUL byte or invalid UTF-8 in the first 8000
bytes) are not opened; the file panel shows a notice instead. The editor remembers the cursor and
scroll position of each file, so a file looks the same when you come back to it.

### Help and About dialogs

| Key                        | Action                                  |
|----------------------------|-----------------------------------------|
| PgUp / PgDn                | Scroll the help by one page             |
| Up / Down                  | Scroll the help by one line             |
| Home / End                 | Top / bottom of the help                |
| Mouse wheel                | Scroll the help                         |
| Enter or Esc               | Close (a click on CLOSE closes About)   |

### Console panel

| Key                        | Action                                          |
|----------------------------|-------------------------------------------------|
| Alt+Up / Alt+Down          | Scroll the history back / forward by one line   |
| Alt+PgUp / Alt+PgDn        | Scroll the history back / forward by one page   |
| Alt+Home / Alt+End         | Oldest line in the history / back to the prompt |
| Mouse wheel                | Scroll the history                              |
| Ctrl+R                     | Reset: close the shell and start a new one      |

Ctrl+R stops the shell and everything running in it, clears the screen and the history and
starts a fresh shell.

The console keeps the last 5000 lines that scrolled off its screen and shows a scrollbar on
the right. While scrolled back, the title shows how many lines; any other key returns to the
prompt and goes to the shell, so Up/Down still recall previous commands in bash.

### Coding panel

The bottom border of the coding panel shows the cursor position, e.g. `Ln 12/340, Col 5`: the
current line, the number of lines and the column on screen (a tab counts up to the next tab stop).

**Moving the cursor**

| Key                     | Action                                               |
|-------------------------|------------------------------------------------------|
| Arrows                  | Move the cursor                                      |
| Home / End              | Start / end of line                                  |
| Alt+Home / Alt+End      | Start / end of file                                  |
| PgUp / PgDn             | Move the cursor by one page                          |
| Ctrl+G                  | Go to a line; a dialog asks for its number           |
| Mouse click             | Move the cursor to the clicked position              |
| Mouse wheel             | Scroll                                               |

**Editing**

| Key                     | Action                                               |
|-------------------------|------------------------------------------------------|
| Tab                     | Insert spaces up to the next tab stop (4 columns)    |
| Alt+Up / Alt+Down       | Move the line (or all marked lines) up / down        |
| Ctrl+K                  | Delete the line (or all marked lines)                |
| Ctrl+Z / Ctrl+Y         | Undo / Redo                                          |

**Marking and clipboard**

| Key                     | Action                                               |
|-------------------------|------------------------------------------------------|
| Shift+Arrows            | Mark text character by character (Up/Down: by line) |
| Alt+Shift+Left / Right  | Mark text word by word                               |
| Alt+Shift+Up / Down     | Mark word by word to the line above / below          |
| Mouse drag              | Mark text                                            |
| Ctrl+X / Ctrl+C         | Cut / copy the marked text                           |
| Ctrl+V                  | Paste, replacing the marked text                     |

**Find, build and run**

| Key                     | Action                                               |
|-------------------------|------------------------------------------------------|
| F7                      | Find                                                 |
| F8                      | Find & Replace                                       |
| F5                      | Build the project in the console                     |
| F6                      | Run the project in the console                       |

F5 builds the project: `make` if a Makefile exists, otherwise `go build` if a go.mod file exists.
F6 runs it: `go run .` if a go.mod file exists, otherwise the binary built by the Makefile. The
binary is taken from a variable such as `TARGET`, `BIN` or `PROG`, or from the first rule target
that is not a common one like `all` or `clean`. The working directory is searched first, then its
`src` subdirectory. The open file is saved first, and the command is typed into the console
shell, which is shown if it was hidden; F6 also moves focus to the console so that the program
can read input. The shell's own current directory does not change. If a program is still running
in the console (detected on Linux and macOS), the command is not sent and the editor title says
so.

When another program, for example `go fmt` typed in the console, changes the open file on disk
while it has no unsaved changes, the editor reloads it, keeping the cursor position; Ctrl+Z
undoes the reload.

Alt+Shift+Up / Down mark from the previous cursor position to the same column on the line above
/ below, extended to the start (Up) or end (Down) of the word the cursor lands in, so the
marking always covers whole words.

Typing, Enter, Tab, Backspace or Delete replaces the marked text; any other cursor movement
removes the marking. Cut and paste are each a single undo step. Copied text is also sent to
the system clipboard through the terminal (OSC 52) where the terminal supports it, so it can be
pasted in other programs; text pasted from outside with the terminal's own paste is typed in.

Alt+Up / Alt+Down move the marked lines together with the marking; consecutive moves are one
undo step. Ctrl+K deletes the marked lines, or the cursor line, as one undo step.

Typing `}`, `)` or `]` with only whitespace left of the cursor re-aligns the line to the
indentation of the line holding the matching `{`, `(` or `[`, moving it left or right as needed.
The match is a best guess: brackets inside strings and comments are counted too. Pasted text is
not re-aligned.

Changes are saved automatically shortly after you stop typing and when another file is opened.
When you open a file again, the editor restores its cursor position and scroll position.

### Find and Find & Replace

**F7** opens a find bar at the bottom of the coding panel. **F8** opens it with an extra
Replace field. While the bar is open:

| Key                          | Action                                                  |
|------------------------------|---------------------------------------------------------|
| Typing / Backspace           | Edit the active field; the search updates as you type   |
| Down                         | Go to the next match                                    |
| Up                           | Go to the previous match                                |
| Tab or mouse click           | Switch between the Find and Replace fields              |
| Enter (in the Replace field) | Replace the match at the cursor and go to the next one  |
| Ctrl+A                       | Replace all matches                                     |
| F7 / F8                      | Switch to Find / Find & Replace                         |
| Ctrl+Z / Ctrl+Y              | Undo / Redo                                             |
| Esc                          | Close the bar                                           |

All matches are highlighted and the bar shows the position of the current match, for example
`2 of 5`. The search ignores case unless the searched text contains an upper case letter
(smart case). Each replace, including Replace All, is a single undo step.

## Terminal notes

### Keys reserved or changed by terminals

Some terminals report Ctrl+F1 as F25; codee accepts both forms. Most terminals, PuTTY included,
send Shift+Alt+Enter just like Alt+Enter, as Esc followed by Enter without Shift, so there
Alt+Enter also shows all three panels. Terminals with an extended keyboard protocol report Shift,
and there only Shift+Alt+Enter does.
Desktop environments or terminal emulators may reserve some keys (for example F10, F11 or
Alt+Enter for full screen) for themselves; free them in the terminal settings if they do not
reach codee. Shift+Alt+M, F and C are recognised by the upper case letter, so with Caps Lock on
Alt+M, F and C act like them.

### PuTTY

With its default keyboard settings PuTTY does not send modifiers with function keys or arrow
keys, so these keys reach codee without Ctrl, Shift or Alt:

| Key                    | Default PuTTY sends | Effect in codee                      | PuTTY setting that fixes it |
|------------------------|---------------------|--------------------------------------|-----------------------------|
| Ctrl+F1 (Help)         | F1                  | Nothing                              | Function keys: Xterm 216+   |
| Shift+Arrows (mark)    | Arrows              | Cursor moves, nothing is marked      | Arrow keys: xterm-style bitmap |
| Alt+Shift+Left / Right | Alt+Left / Right    | Cursor moves, nothing is marked      | Arrow keys: xterm-style bitmap |
| Alt+Shift+Up / Down    | Alt+Up / Down       | Moves the line instead of marking    | Arrow keys: xterm-style bitmap |

Both settings are in Configuration > Terminal > Keyboard ("The Function keys and keypad" and
"Shift/Ctrl/Alt with the arrow keys", PuTTY 0.76 or newer). Save the session afterwards. All
other codee keys work with the default settings: F5-F8, F10, F12, Alt+letters, Shift+Alt+letters,
Shift+Alt+Enter, Alt+Up/Down, Alt+Home/End, Home/End, PgUp/PgDn, Shift+Tab, Delete and the Ctrl+letter
keys. PuTTY's "Full screen on Alt-Enter" option (Window > Behaviour) must stay off for Shift+Alt+Enter.

## Building

Requires Go 1.27.4 or later (see `go.mod`).

```sh
make
```

This increments the build counter in `ide/BUILD_COUNTER` and builds the `codee` executable
(`codee.exe` on Windows) in the project root. Without `make` (for example on Windows), run the
build tool directly; it does the same:

```sh
go run ./tools/build
```

| Command      | Action                                                          |
|--------------|-----------------------------------------------------------------|
| `make`       | Increment the build counter and build `codee`                   |
| `make deb`   | Increment the build counter and build `.deb` packages in `dist` |
| `make vet`   | Run `go vet` on all packages                                    |
| `make clean` | Remove the `codee` executable and the `dist` directory          |

The `ide/BUILD_COUNTER` file is embedded into the executable, so a plain `go build` in the
project root also produces `codee` with the correct build number in its title. Go has no
pre-build hooks, so a plain `go build` cannot increment the counter; it reuses the current
number.

## Project layout

| Path            | Content                                                        |
|-----------------|----------------------------------------------------------------|
| `Makefile`      | Build, package, vet and clean targets                          |
| `main.go`       | Entry point; only calls `ide.Main`                             |
| `ide/`          | Application sources (package `ide`) and `BUILD_COUNTER`        |
| `tools/build/`  | Build tool                                                     |
| `tools/deb/`    | Debian package tool                                            |
| `third_party/`  | Modified copy of the vt10x terminal emulator                   |

## Third-party code

`third_party/vt10x` is a copy of the vt10x terminal emulator with a small addition for the
console scrollback, used through a `replace` directive in `go.mod`.

## Debian package

```sh
make deb [ARCH=amd64,arm64] [MAINTAINER="Name <email>"]
```

or, without `make`:

```sh
go run ./tools/deb [-arch amd64,arm64] [-maintainer "Name <email>"]
```

This increments the build counter, cross-compiles `codee` for Linux and writes
`codee_<MAJOR>.<MINOR>-b<BUILD>_<arch>.deb` files to the `dist` directory. The package version is
read from `ide/version.go` and `ide/BUILD_COUNTER`, so it always matches the version shown by the
application. Install with:

```sh
sudo dpkg -i dist/codee_1.1-b<BUILD>_amd64.deb
```

and remove with `sudo dpkg -r codee`.

## Usage

Run `codee` from the directory of your project:

```sh
cd my-project
codee
```

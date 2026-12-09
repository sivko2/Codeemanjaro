# Codeemanjaro (codee)

Codeemanjaro, also known as **codee**, is a terminal-based IDE for coding, building and
debugging applications written in **C**, **C++** and **Go**. It is written in Go and runs
on Linux, macOS and Windows.

Current version: **v1.0** (the About dialog shows `Codeemanjaro v1.0-b<BUILD>`, where `<BUILD>` is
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
- **Console panel** (bottom): a shell (bash) for build and run tasks, with a scrollable history,
  Esc emulation (F9) and reset (Ctrl+R).
- Mouse support: click to focus a panel, open files and place the editor cursor; drag to mark text;
  click dialog buttons.
- **Help dialog** (F1): scrollable overview of all keys.
- **About dialog** (F8 or Ctrl+I): application name, version, description, copyright and a CLOSE button.
- **Quit dialog** (F10): asks YES / NO before closing the application.

## Keys

### Global

| Key         | Action                                                 |
|-------------|--------------------------------------------------------|
| Shift+Tab   | Move focus between the coding, file and console panels |
| Alt+M       | Show/hide the coding panel                             |
| Alt+F       | Show/hide the file panel                               |
| Alt+C       | Show/hide the console panel                            |
| F1          | Show the Help dialog (Enter or Esc closes it)          |
| F8          | Show the About dialog (CLOSE button: Enter, Esc or mouse click closes it); Ctrl+I also works |
| F10         | Close the application; a dialog asks YES or NO         |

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

The quit, new file and go to line dialogs work the same way:

| Key                      | Action                                              |
|--------------------------|-----------------------------------------------------|
| Typing / Backspace       | Edit the input field                                |
| Tab, Left / Right        | Move between the input field and the buttons        |
| Enter                    | Choose the button with focus (OK in the input field)|
| Y / N                    | YES / NO in the quit dialog                         |
| Esc                      | NO / CANCEL                                         |
| Mouse click              | Choose a button or focus the input field            |

The button with focus is shown in red; the other buttons are dark gray.

### File panel

| Key        | Action                                   |
|------------|------------------------------------------|
| Up / Down  | Select the previous / next entry         |
| Enter      | Open the file or enter the directory     |
| Ctrl+N     | Create a new empty file                  |
| Delete     | Delete the selected file (asks first)    |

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

### Help dialog

| Key                        | Action                       |
|----------------------------|------------------------------|
| Alt+Up / Alt+Down          | Scroll by one line           |
| PgUp / PgDn, Home / End    | Scroll by a page / to an end |
| Mouse wheel                | Scroll                       |
| Enter or Esc               | Close                        |

### Console panel

| Key                        | Action                                          |
|----------------------------|-------------------------------------------------|
| Alt+Up / Alt+Down          | Scroll the history back / forward by one line   |
| Alt+PgUp / Alt+PgDn        | Scroll the history back / forward by one page   |
| Alt+Home / Alt+End         | Oldest line in the history / back to the prompt |
| Mouse wheel                | Scroll the history                              |
| F9                         | Send Esc to the shell                           |
| Ctrl+R                     | Reset: close the shell and start a new one      |

F9 sends Esc to the program running in the console, which is handy for programs such as `vi`
when the terminal delays or swallows the Esc key. Ctrl+R stops the shell and everything running
in it, clears the screen and the history and starts a fresh shell.

The console keeps the last 5000 lines that scrolled off its screen and shows a scrollbar on
the right. While scrolled back, the title shows how many lines; any other key returns to the
prompt and goes to the shell, so Up/Down still recall previous commands in bash.

### Coding panel

The bottom border of the coding panel shows the cursor position, e.g. `Ln 12/340, Col 5`: the
current line, the number of lines and the column on screen (a tab counts up to the next tab stop).

| Key                     | Action                                               |
|-------------------------|------------------------------------------------------|
| Arrows                  | Move the cursor                                      |
| PgUp / PgDn             | Move the cursor by one page                          |
| Home / End              | Start / end of line                                  |
| Ctrl+Home / Ctrl+End    | Start / end of file                                  |
| Ctrl+G                  | Go to a line; a dialog asks for its number           |
| Alt+Up / Alt+Down       | Move the line (or all marked lines) up / down        |
| Ctrl+K                  | Delete the line (or all marked lines)                |
| Tab                     | Insert spaces up to the next tab stop (4 columns)    |
| Ctrl+Z / Ctrl+Y         | Undo / Redo                                          |
| Ctrl+Arrows             | Mark text character by character (Up/Down: by line) |
| Ctrl+Shift+Left / Right | Mark text word by word                               |
| Ctrl+Shift+Up / Down    | Mark word by word to the line above / below          |
| Mouse drag              | Mark text                                            |
| Ctrl+X / Ctrl+C         | Cut / copy the marked text                           |
| Ctrl+V                  | Paste, replacing the marked text                     |
| F3                      | Find                                                 |
| Shift+F3                | Previous match of the last search                    |
| F4                      | Find & Replace                                       |
| F5                      | Build the project in the console                     |
| F6                      | Run the project in the console                       |
| F7                      | Format the Go project (`go fmt ./...`) in the console |

F5 builds the project: `make` if a Makefile exists, otherwise `go build` if a go.mod file exists.
F6 runs it: `go run .` if a go.mod file exists, otherwise the binary built by the Makefile. The
binary is taken from a variable such as `TARGET`, `BIN` or `PROG`, or from the first rule target
that is not a common one like `all` or `clean`. The working directory is searched first, then its
`src` subdirectory. The open file is saved first, and the command is typed into the console
shell, which is shown if it was hidden; F6 also moves focus to the console so that the program
can read input. The shell's own current directory does not change. If a program is still running
in the console (detected on Linux and macOS), the command is not sent and the editor title says
so.

F7 formats a Go project: `go fmt ./...` runs in the console in the directory of the go.mod file
(the working directory or its `src` subdirectory). The open file is saved first. When `go fmt`
changes it, the editor reloads it, keeping the cursor position; Ctrl+Z undoes the reload. The
editor reloads the open file in the same way whenever another program changes it on disk while
it has no unsaved changes.

Ctrl+Shift+Up / Down mark from the previous cursor position to the same column on the line above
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

**F3** opens a find bar at the bottom of the coding panel. **F4** opens it with an extra
Replace field. While the bar is open:

| Key                          | Action                                                  |
|------------------------------|---------------------------------------------------------|
| Typing / Backspace           | Edit the active field; the search updates as you type   |
| Enter, Down, F3              | Go to the next match                                    |
| Shift+Enter, Up, Shift+F3    | Go to the previous match                                |
| Tab or mouse click           | Switch between the Find and Replace fields              |
| Enter (in the Replace field) | Replace the match at the cursor and go to the next one  |
| Ctrl+A                       | Replace all matches                                     |
| F4                           | Switch from Find to Find & Replace                      |
| Ctrl+Z / Ctrl+Y              | Undo / Redo                                             |
| Esc                          | Close the bar                                           |

All matches are highlighted and the bar shows the position of the current match, for example
`2 of 5`. The search ignores case unless the searched text contains an upper case letter
(smart case). Each replace, including Replace All, is a single undo step.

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

### Ctrl+I and function keys

Most terminals send Ctrl+I as the same byte as Tab, so Ctrl+I (About) works only in terminals
that report the Ctrl modifier separately (for example Windows Terminal, used by WSL, or terminals
with the kitty keyboard protocol). F8 opens the About dialog in every terminal. Some terminals
report Shift+F3 as F15; codee accepts both forms. Desktop environments or terminal emulators may
reserve some function keys (for example F1, F10 or F11) for themselves; free them in the
terminal settings if they do not reach codee.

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
sudo dpkg -i dist/codee_1.0-b<BUILD>_amd64.deb
```

and remove with `sudo dpkg -r codee`.

## Usage

Run `codee` from the directory of your project:

```sh
cd my-project
codee
```

package ide

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// ShellKind is the command syntax understood by the console shell.
type ShellKind int

// Kinds of shells the console can run.
const (
	// A POSIX shell such as bash or sh.
	ShellPosix ShellKind = iota

	// Windows PowerShell or PowerShell Core.
	ShellPowerShell

	// The Windows command prompt cmd.exe.
	ShellCmd
)

// Characters that can appear in a shell word without quoting in every shell.
const shellSafeChars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_./:+=,@"

/* Finds the shell started in the console panel. Bash is preferred on every
   OS; without it the user's shell or /bin/sh is used on Unix and PowerShell
   or cmd.exe on Windows.
   Returns:
   - string: the path of the shell executable
   - []string: the arguments for the shell
 */
func findShell() (string, []string) {

	if path, err := exec.LookPath("bash"); err == nil {

		return path, []string{"-i"}
	}

	if runtime.GOOS == "windows" {

		for _, name := range []string{"pwsh.exe", "powershell.exe"} {

			if path, err := exec.LookPath(name); err == nil {

				return path, []string{"-NoLogo"}
			}
		}

		comspec := os.Getenv("COMSPEC")

		if comspec == "" {
			comspec = "cmd.exe"
		}

		return comspec, nil
	}

	if shell := os.Getenv("SHELL"); shell != "" {

		return shell, nil
	}

	return "/bin/sh", nil
}

/* Returns the command syntax of a shell executable.
   Parameters:
   - shell: the path of the shell executable
   Returns:
   - ShellKind: the kind of the shell
 */
func shellKindOf(shell string) ShellKind {
	name := strings.ToLower(strings.TrimSuffix(filepath.Base(shell), filepath.Ext(shell)))

	switch name {

	case "pwsh", "powershell":

		return ShellPowerShell

	case "cmd":

		return ShellCmd
	}

	return ShellPosix
}

/* Quotes a word for the given shell if it contains special characters.
   Parameters:
   - kind: the kind of the shell
   - word: the word to quote
   Returns:
   - string: the word, quoted if needed
 */
func shellQuote(kind ShellKind, word string) string {

	safe := shellSafeChars

	if kind != ShellPosix {
		safe += "\\"
	}

	if word != "" && strings.Trim(word, safe) == "" {

		return word
	}

	switch kind {

	case ShellPowerShell:

		return "'" + strings.ReplaceAll(word, "'", "''") + "'"

	case ShellCmd:

		return "\"" + word + "\""
	}

	return "'" + strings.ReplaceAll(word, "'", "'\\''") + "'"
}

/* Returns the command line that runs a project command in its directory
   and leaves the current directory of the shell unchanged. It starts with
   the key that clears any text already typed at the prompt.
   A program given as ./name is written as .\name for Windows shells.
   Parameters:
   - kind: the kind of the shell
   - cmd: the command to run
   Returns:
   - string: the text to type into the shell, ending with Enter
 */
func shellCommandLine(kind ShellKind, cmd ProjectCommand) string {
	words := make([]string, len(cmd.words))

	for i, word := range cmd.words {

		if i == 0 && kind != ShellPosix && strings.HasPrefix(word, "./") {
			word = strings.ReplaceAll(word, "/", "\\")
		}

		words[i] = shellQuote(kind, word)
	}

	line := strings.Join(words, " ")
	dir := shellQuote(kind, cmd.dir)

	switch kind {

	case ShellPowerShell:

		if strings.HasPrefix(words[0], "'") {
			line = "& " + line
		}

		return "\x1b" + "Push-Location " + dir + "; " + line + "; Pop-Location\r"

	case ShellCmd:

		return "\x1b" + "pushd " + dir + " && " + line + " & popd\r"
	}

	return "\x15" + "(cd " + dir + " && " + line + ")\r"
}

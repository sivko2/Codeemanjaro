package ide

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/gdamore/tcell/v2"
)

// Makefile variables that commonly hold the name of the built binary, in order of preference.
var makefileBinaryVars = []string{"TARGET", "BIN", "BINARY", "PROG", "PROGRAM", "EXEC", "EXECUTABLE", "EXE", "APP", "OUT", "OUTPUT", "NAME"}

// Makefile targets that never name the built binary.
var makefileCommonTargets = map[string]bool{
	"all": true, "build": true, "clean": true, "install": true, "uninstall": true,
	"test": true, "check": true, "run": true, "debug": true, "release": true,
	"dist": true, "deb": true, "vet": true, "lint": true, "fmt": true, "help": true,
}

// Matches a simple variable assignment in a Makefile, e.g. "TARGET := app".
var makefileAssignRe = regexp.MustCompile(`^\s*(?:export\s+)?([A-Za-z_][A-Za-z0-9_]*)\s*(?::=|::=|\?=|=)\s*(.*?)\s*$`)

// Matches a rule line in a Makefile, e.g. "app: main.o util.o".
var makefileRuleRe = regexp.MustCompile(`^([^\s:=#][^:=#]*?)\s*::?\s*([^=]*)$`)

// ProjectCommand is a command that builds or runs the project.
type ProjectCommand struct {
	// Directory the command runs in.
	dir string

	// Program followed by its arguments.
	words []string
}

/* Reports whether the event is the build key (F5).
   Parameters:
   - ev: the key event to check
   Returns:
   - bool: true if the project should be built
 */
func isBuildKey(ev *tcell.EventKey) bool {

	return ev.Key() == tcell.KeyF5 && ev.Modifiers() == tcell.ModNone
}

/* Reports whether the event is the run key (F6).
   Parameters:
   - ev: the key event to check
   Returns:
   - bool: true if the project should be run
 */
func isRunKey(ev *tcell.EventKey) bool {

	return ev.Key() == tcell.KeyF6 && ev.Modifiers() == tcell.ModNone
}

/* Reports whether the event is the format key (F7).
   Parameters:
   - ev: the key event to check
   Returns:
   - bool: true if the project should be formatted
 */
func isFormatKey(ev *tcell.EventKey) bool {

	return ev.Key() == tcell.KeyF7 && ev.Modifiers() == tcell.ModNone
}

/* Finds the directory holding the given project file: the working
   directory first, then its src subdirectory.
   Parameters:
   - root: the working directory
   - names: the accepted file names
   Returns:
   - string: the directory, empty if no file was found
   - string: the path of the file found, empty if none
 */
func findProjectFile(root string, names ...string) (string, string) {

	for _, sub := range projectSourceDirs {
		dir := filepath.Join(root, sub)

		for _, name := range names {
			path := filepath.Join(dir, name)

			if fileExists(path) {

				return dir, path
			}
		}
	}

	return "", ""
}

/* Returns the command that builds the project: make if a Makefile exists,
   otherwise go build if a go.mod file exists.
   Parameters:
   - root: the working directory
   Returns:
   - ProjectCommand: the build command
   - string: a message why the project cannot be built, empty if it can
 */
func buildCommand(root string) (ProjectCommand, string) {

	if dir, _ := findProjectFile(root, makefileNames...); dir != "" {

		return ProjectCommand{dir: dir, words: []string{"make"}}, ""
	}

	if dir, _ := findProjectFile(root, "go.mod"); dir != "" {

		return ProjectCommand{dir: dir, words: []string{"go", "build"}}, ""
	}

	return ProjectCommand{}, "F5: no Makefile or go.mod found"
}

/* Returns the command that runs the project: go run . if a go.mod file
   exists, otherwise the binary built by the Makefile.
   Parameters:
   - root: the working directory
   Returns:
   - ProjectCommand: the run command
   - string: a message why the project cannot be run, empty if it can
 */
func runCommand(root string) (ProjectCommand, string) {

	if dir, _ := findProjectFile(root, "go.mod"); dir != "" {

		return ProjectCommand{dir: dir, words: []string{"go", "run", "."}}, ""
	}

	dir, makefile := findProjectFile(root, makefileNames...)

	if dir == "" {

		return ProjectCommand{}, "F6: no go.mod or Makefile found"
	}

	name := makefileBinary(makefile)

	if name == "" {

		return ProjectCommand{}, "F6: cannot find the binary built by the Makefile"
	}

	path := filepath.Join(dir, filepath.FromSlash(name))

	if runtime.GOOS == "windows" && !fileExists(path) && fileExists(path+".exe") {
		name += ".exe"
		path += ".exe"
	}

	if !fileExists(path) {

		return ProjectCommand{}, "F6: " + name + " is not built yet, press F5"
	}

	return ProjectCommand{dir: dir, words: []string{"./" + filepath.ToSlash(name)}}, ""
}

/* Returns the command that formats the project: go fmt ./... if a go.mod
   file exists.
   Parameters:
   - root: the working directory
   Returns:
   - ProjectCommand: the format command
   - string: a message why the project cannot be formatted, empty if it can
 */
func formatCommand(root string) (ProjectCommand, string) {

	if dir, _ := findProjectFile(root, "go.mod"); dir != "" {

		return ProjectCommand{dir: dir, words: []string{"go", "fmt", "./..."}}, ""
	}

	return ProjectCommand{}, "F7: no go.mod found"
}

/* Guesses the name of the binary a Makefile builds. A variable such as
   TARGET or BIN wins; otherwise the first rule target that is not a
   common target like all or clean is used, or the first prerequisite of
   the all target.
   Parameters:
   - path: the path of the Makefile
   Returns:
   - string: the binary path relative to the Makefile, empty if unknown
 */
func makefileBinary(path string) string {
	file, err := os.Open(path)

	if err != nil {

		return ""
	}

	defer file.Close()
	vars := map[string]string{}
	phony := map[string]bool{}
	var targets []string
	allPrereq := ""
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()

		if strings.HasPrefix(line, "\t") {

			continue
		}

		if i := strings.Index(line, "#"); i >= 0 {
			line = line[:i]
		}

		if m := makefileAssignRe.FindStringSubmatch(line); m != nil {
			vars[m[1]] = m[2]

			continue
		}

		m := makefileRuleRe.FindStringSubmatch(line)

		if m == nil {

			continue
		}

		prereqs := strings.Fields(m[2])

		if m[1] == ".PHONY" {

			for _, name := range prereqs {
				phony[name] = true
			}

			continue
		}

		for _, target := range strings.Fields(m[1]) {

			if target == "all" && allPrereq == "" && len(prereqs) > 0 {
				allPrereq = prereqs[0]
			}

			targets = append(targets, target)
		}
	}

	for _, name := range makefileBinaryVars {

		if value := plainMakeWord(vars[name], vars); value != "" {

			return value
		}
	}

	for _, target := range targets {
		target = plainMakeWord(target, vars)

		if target != "" && !phony[target] && !makefileCommonTargets[target] && !strings.HasPrefix(target, ".") && !strings.ContainsAny(target, "%") && !isObjectFile(target) {

			return target
		}
	}

	if allPrereq = plainMakeWord(allPrereq, vars); allPrereq != "" && !phony[allPrereq] && !makefileCommonTargets[allPrereq] {

		return allPrereq
	}

	return ""
}

/* Expands a Makefile word that is a plain name or a single variable
   reference such as $(TARGET).
   Parameters:
   - word: the word to expand
   - vars: the variables of the Makefile
   Returns:
   - string: the expanded single word, empty if it cannot be expanded simply
 */
func plainMakeWord(word string, vars map[string]string) string {
	word = strings.TrimSpace(word)

	for depth := 0; depth < 5; depth++ {

		if len(word) > 3 && word[0] == '$' && (word[1] == '(' || word[1] == '{') && strings.IndexAny(word, ")}") == len(word)-1 {
			word = strings.TrimSpace(vars[word[2:len(word)-1]])

			continue
		}

		break
	}

	if word == "" || strings.ContainsAny(word, "$ \t*?") {

		return ""
	}

	return word
}

/* Reports whether a file name is an intermediate build file rather than
   a program.
   Parameters:
   - name: the file name
   Returns:
   - bool: true for object files, libraries and source files
 */
func isObjectFile(name string) bool {

	switch strings.ToLower(filepath.Ext(name)) {

	case ".o", ".obj", ".a", ".so", ".dylib", ".lib", ".dll", ".c", ".h", ".cpp", ".hpp", ".cc", ".go":

		return true
	}

	return false
}

/* Builds (F5) or runs (F6) the project in the console panel. The open file
   is saved first and the console is shown; running moves focus to the
   console so that the program can receive input.
   Parameters:
   - run: true to run the project, false to build it
 */
func (a *App) runProjectCommand(run bool) {
	a.coding.save()
	cmd, msg := buildCommand(a.workDir)

	if run {
		cmd, msg = runCommand(a.workDir)
	}

	if msg != "" {
		a.coding.notice = msg

		return
	}

	if msg := a.console.RunCommand(cmd); msg != "" {
		a.coding.notice = msg

		return
	}

	a.showConsole = true

	if run {
		a.setFocus(FocusConsole)
	}
}

/* Formats the project (F7) with go fmt in the console panel. The open file
   is saved first; the editor reloads it when go fmt has changed it.
 */
func (a *App) formatProject() {
	a.coding.save()
	cmd, msg := formatCommand(a.workDir)

	if msg != "" {
		a.coding.notice = msg

		return
	}

	if msg := a.console.RunCommand(cmd); msg != "" {
		a.coding.notice = msg

		return
	}

	a.showConsole = true
}

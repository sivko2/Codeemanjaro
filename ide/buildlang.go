package ide

import (
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
)

// Directories skipped when Java source files are searched.
var javaSkippedDirs = map[string]bool{
	"build": true, "target": true, "out": true, "bin": true, "node_modules": true,
}

// Directory, relative to the working directory, that holds the classes of
// a Java project compiled with plain javac.
const javacClassesDir = "build/classes"

// Matches the main method of a Java class.
var javaMainRe = regexp.MustCompile(`\bstatic\s+void\s+main\s*\(`)

// Matches the package declaration of a Java source file.
var javaPackageRe = regexp.MustCompile(`(?m)^\s*package\s+([A-Za-z_][\w.]*)\s*;`)

// Python files tried, in order, as the program to run.
var pythonEntryFiles = []string{"main.py", "__main__.py", "app.py", "run.py"}

// Matches the main guard of a Python program.
var pythonMainRe = regexp.MustCompile(`__name__\s*==\s*['"]__main__['"]`)

// JavaScript files tried, in order, as the program run by Node.js.
var nodeEntryFiles = []string{"index.js", "main.js", "app.js", "server.js", "index.mjs", "main.mjs", "app.mjs", "server.mjs"}

// PackageJSON holds the fields of a package.json file used to run a
// Node.js project.
type PackageJSON struct {
	// Entry point of the package.
	Main string `json:"main"`

	// Scripts run by npm, keyed by name.
	Scripts map[string]string `json:"scripts"`
}

/* Returns the command that builds a project in a language that is not
   built by make or go build: Rust with cargo or rustc, Java with Maven,
   Gradle or javac. Python and JavaScript projects need no build.
   Parameters:
   - root: the working directory
   - lang: the detected language of the project
   Returns:
   - ProjectCommand: the build command
   - string: a message why the project cannot be built, empty if it can
 */
func languageBuildCommand(root string, lang ProjectLanguage) (ProjectCommand, string) {

	switch lang {

	case LangRust:

		return rustBuildCommand(root)

	case LangJava:

		return javaBuildCommand(root)

	case LangPython, LangJavaScript:

		return ProjectCommand{}, "F5: a " + lang.String() + " project needs no build, press F6 to run it"
	}

	return ProjectCommand{}, "F5: no Makefile, go.mod, Cargo.toml or Java sources found"
}

/* Returns the command that runs a Rust, Java, Python or JavaScript
   project.
   Parameters:
   - root: the working directory
   - lang: the detected language of the project
   Returns:
   - ProjectCommand: the run command, with no words if the language is not one of these
   - string: a message why the project cannot be run, empty if it can
 */
func languageRunCommand(root string, lang ProjectLanguage) (ProjectCommand, string) {

	switch lang {

	case LangRust:

		return rustRunCommand(root)

	case LangJava:

		return javaRunCommand(root)

	case LangPython:

		return pythonRunCommand(root)

	case LangJavaScript:

		return nodeRunCommand(root)
	}

	return ProjectCommand{}, ""
}

/* Returns the command that builds a Rust project: cargo build with a
   Cargo.toml file, otherwise rustc main.rs.
   Parameters:
   - root: the working directory
   Returns:
   - ProjectCommand: the build command
   - string: a message why the project cannot be built, empty if it can
 */
func rustBuildCommand(root string) (ProjectCommand, string) {

	if dir, _ := findProjectFile(root, "Cargo.toml"); dir != "" {

		return ProjectCommand{dir: dir, words: []string{"cargo", "build"}}, ""
	}

	if dir, _ := findProjectFile(root, "main.rs"); dir != "" {

		return ProjectCommand{dir: dir, words: []string{"rustc", "main.rs"}}, ""
	}

	return ProjectCommand{}, "F5: no Cargo.toml or main.rs found"
}

/* Returns the command that runs a Rust project: cargo run with a
   Cargo.toml file, otherwise the main binary built by rustc main.rs.
   Parameters:
   - root: the working directory
   Returns:
   - ProjectCommand: the run command
   - string: a message why the project cannot be run, empty if it can
 */
func rustRunCommand(root string) (ProjectCommand, string) {

	if dir, _ := findProjectFile(root, "Cargo.toml"); dir != "" {

		return ProjectCommand{dir: dir, words: []string{"cargo", "run"}}, ""
	}

	dir, _ := findProjectFile(root, "main.rs")

	if dir == "" {

		return ProjectCommand{}, "F6: no Cargo.toml or main.rs found"
	}

	name := "main"

	if runtime.GOOS == "windows" {
		name += ".exe"
	}

	if !fileExists(filepath.Join(dir, name)) {

		return ProjectCommand{}, "F6: " + name + " is not built yet, press F5"
	}

	return ProjectCommand{dir: dir, words: []string{"./" + name}}, ""
}

/* Returns the build tool wrapper script of a Maven or Gradle project if
   it exists, otherwise the build tool itself.
   Parameters:
   - dir: the directory of the project file
   - wrapper: the name of the wrapper script, e.g. mvnw
   - tool: the name of the build tool, e.g. mvn
   Returns:
   - string: the program to run
 */
func javaBuildTool(dir string, wrapper string, tool string) string {

	if fileExists(filepath.Join(dir, wrapper)) || fileExists(filepath.Join(dir, wrapper+".bat")) || fileExists(filepath.Join(dir, wrapper+".cmd")) {

		return "./" + wrapper
	}

	return tool
}

/* Returns the command that builds a Java project: mvn package with a
   pom.xml file, gradle build with a Gradle build file, otherwise javac of
   all Java sources into build/classes.
   Parameters:
   - root: the working directory
   Returns:
   - ProjectCommand: the build command
   - string: a message why the project cannot be built, empty if it can
 */
func javaBuildCommand(root string) (ProjectCommand, string) {

	if dir, _ := findProjectFile(root, "pom.xml"); dir != "" {

		return ProjectCommand{dir: dir, words: []string{javaBuildTool(dir, "mvnw", "mvn"), "package"}}, ""
	}

	if dir, _ := findProjectFile(root, "build.gradle", "build.gradle.kts"); dir != "" {

		return ProjectCommand{dir: dir, words: []string{javaBuildTool(dir, "gradlew", "gradle"), "build"}}, ""
	}

	sources := javaSources(root)

	if len(sources) == 0 {

		return ProjectCommand{}, "F5: no Java source files found"
	}

	words := []string{"javac", "-d", javacClassesDir}

	for _, path := range sources {
		rel, err := filepath.Rel(root, path)

		if err != nil {

			continue
		}

		words = append(words, filepath.ToSlash(rel))
	}

	return ProjectCommand{dir: root, words: words}, ""
}

/* Returns the command that runs a compiled Java project: java with the
   classes directory of Maven (target/classes), Gradle
   (build/classes/java/main) or javac (build/classes) and the class that
   holds the main method.
   Parameters:
   - root: the working directory
   Returns:
   - ProjectCommand: the run command
   - string: a message why the project cannot be run, empty if it can
 */
func javaRunCommand(root string) (ProjectCommand, string) {
	dir := root
	classes := javacClassesDir

	if pomDir, _ := findProjectFile(root, "pom.xml"); pomDir != "" {
		dir = pomDir
		classes = "target/classes"
	} else if gradleDir, _ := findProjectFile(root, "build.gradle", "build.gradle.kts"); gradleDir != "" {
		dir = gradleDir
		classes = "build/classes/java/main"
	}

	mainClass := javaMainClass(javaSources(dir))

	if mainClass == "" {

		return ProjectCommand{}, "F6: no Java class with a main method found"
	}

	classFile := filepath.Join(dir, filepath.FromSlash(classes), filepath.FromSlash(strings.ReplaceAll(mainClass, ".", "/"))+".class")

	if !fileExists(classFile) {

		return ProjectCommand{}, "F6: " + mainClass + " is not built yet, press F5"
	}

	return ProjectCommand{dir: dir, words: []string{"java", "-cp", classes, mainClass}}, ""
}

/* Returns all Java source files below a directory, sorted, skipping hidden
   directories and build output directories.
   Parameters:
   - dir: the directory to search
   Returns:
   - []string: the paths of the source files
 */
func javaSources(dir string) []string {
	var sources []string

	filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {

		if err != nil {

			return nil
		}

		if entry.IsDir() {

			if path != dir && (strings.HasPrefix(entry.Name(), ".") || javaSkippedDirs[entry.Name()]) {

				return filepath.SkipDir
			}

			return nil
		}

		if strings.EqualFold(filepath.Ext(path), ".java") {
			sources = append(sources, path)
		}

		return nil
	})

	sort.Strings(sources)

	return sources
}

/* Finds the fully qualified name of the class that holds the main method.
   Main.java and App.java are preferred when several classes have one.
   Parameters:
   - sources: the paths of the Java source files
   Returns:
   - string: the class name, e.g. com.example.Main, empty if none was found
 */
func javaMainClass(sources []string) string {
	best := ""
	bestPreferred := false

	for _, path := range sources {
		data, err := os.ReadFile(path)

		if err != nil || !javaMainRe.Match(data) {

			continue
		}

		name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
		preferred := name == "Main" || name == "App"

		if m := javaPackageRe.FindSubmatch(data); m != nil {
			name = string(m[1]) + "." + name
		}

		if best == "" || (preferred && !bestPreferred) {
			best = name
			bestPreferred = preferred
		}
	}

	return best
}

/* Returns the command that runs a Python project: the Python interpreter
   with main.py, __main__.py, app.py or run.py, otherwise with the first
   file that has an if __name__ == "__main__" guard, or with the only
   Python file.
   Parameters:
   - root: the working directory
   Returns:
   - ProjectCommand: the run command
   - string: a message why the project cannot be run, empty if it can
 */
func pythonRunCommand(root string) (ProjectCommand, string) {
	dir, path := findProjectFile(root, pythonEntryFiles...)

	if dir == "" {
		dir, path = pythonMainFile(root)
	}

	if dir == "" {

		return ProjectCommand{}, "F6: no Python program to run found (e.g. main.py)"
	}

	return ProjectCommand{dir: dir, words: []string{pythonInterpreter(), filepath.Base(path)}}, ""
}

/* Finds the Python file to run when no file has a common entry name: the
   first file with a main guard, or the only Python file of a directory.
   Parameters:
   - root: the working directory
   Returns:
   - string: the directory of the file, empty if none was found
   - string: the path of the file, empty if none was found
 */
func pythonMainFile(root string) (string, string) {

	for _, sub := range projectSourceDirs {
		dir := filepath.Join(root, sub)
		files, _ := filepath.Glob(filepath.Join(dir, "*.py"))
		sort.Strings(files)

		for _, path := range files {
			data, err := os.ReadFile(path)

			if err == nil && pythonMainRe.Match(data) {

				return dir, path
			}
		}

		if len(files) == 1 {

			return dir, files[0]
		}
	}

	return "", ""
}

/* Returns the name of the Python interpreter: python3 if it is installed,
   otherwise python.
   Returns:
   - string: the interpreter program
 */
func pythonInterpreter() string {

	if runtime.GOOS != "windows" {

		if _, err := exec.LookPath("python3"); err == nil {

			return "python3"
		}
	}

	return "python"
}

/* Returns the command that runs a Node.js project: npm start if the
   package.json file has a start script, node with the main file of
   package.json, otherwise node with index.js, main.js, app.js or
   server.js.
   Parameters:
   - root: the working directory
   Returns:
   - ProjectCommand: the run command
   - string: a message why the project cannot be run, empty if it can
 */
func nodeRunCommand(root string) (ProjectCommand, string) {

	if dir, path := findProjectFile(root, "package.json"); dir != "" {
		var pkg PackageJSON
		data, err := os.ReadFile(path)

		if err == nil && json.Unmarshal(data, &pkg) == nil {

			if pkg.Scripts["start"] != "" {

				return ProjectCommand{dir: dir, words: []string{"npm", "start"}}, ""
			}

			if pkg.Main != "" && fileExists(filepath.Join(dir, filepath.FromSlash(pkg.Main))) {

				return ProjectCommand{dir: dir, words: []string{"node", pkg.Main}}, ""
			}
		}

		for _, name := range nodeEntryFiles {

			if fileExists(filepath.Join(dir, name)) {

				return ProjectCommand{dir: dir, words: []string{"node", name}}, ""
			}
		}
	}

	if dir, path := findProjectFile(root, nodeEntryFiles...); dir != "" {

		return ProjectCommand{dir: dir, words: []string{"node", filepath.Base(path)}}, ""
	}

	return ProjectCommand{}, "F6: no Node.js program to run found (e.g. index.js)"
}

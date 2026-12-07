package ide

import (
	"os"
	"path/filepath"
	"strings"
)

// ProjectLanguage is the programming language a project is written in.
type ProjectLanguage int

// Programming languages that can be detected.
const (
	// The language could not be detected.
	LangUnknown ProjectLanguage = iota

	// The C language.
	LangC

	// The C++ language.
	LangCpp

	// The Go language.
	LangGo
)

// Directories, relative to the working directory, that are examined to detect the project language.
var projectSourceDirs = []string{".", "src"}

// Source file extensions, in lower case, and the language they belong to.
// The .h extension is missing on purpose, because C and C++ both use it.
var languageExtensions = map[string]ProjectLanguage{
	".go":  LangGo,
	".c":   LangC,
	".cpp": LangCpp,
	".cc":  LangCpp,
	".cxx": LangCpp,
	".hpp": LangCpp,
	".hh":  LangCpp,
	".hxx": LangCpp,
}

// Names of the make files examined to detect the project language.
var makefileNames = []string{"Makefile", "makefile", "GNUmakefile"}

/* Returns the name of a language as shown to the user.
   Returns:
   - string: "C", "C++", "Go" or "Unknown"
 */
func (l ProjectLanguage) String() string {

	switch l {

	case LangC:

		return "C"

	case LangCpp:

		return "C++"

	case LangGo:

		return "Go"
	}

	return "Unknown"
}

/* Detects the language of the project in the working directory. It looks
   at the working directory and its src subdirectory: a go.mod file means
   Go; otherwise the language with most source files wins; without source
   files the content of a Makefile decides.
   Parameters:
   - root: the working directory
   Returns:
   - ProjectLanguage: the detected language, LangUnknown if none
 */
func detectProjectLanguage(root string) ProjectLanguage {
	counts := map[ProjectLanguage]int{}
	var makefiles []string

	for _, sub := range projectSourceDirs {
		dir := filepath.Join(root, sub)

		if fileExists(filepath.Join(dir, "go.mod")) {

			return LangGo
		}

		entries, err := os.ReadDir(dir)

		if err != nil {

			continue
		}

		for _, entry := range entries {

			if entry.IsDir() {

				continue
			}

			counts[languageExtensions[strings.ToLower(filepath.Ext(entry.Name()))]]++
		}

		for _, name := range makefileNames {
			path := filepath.Join(dir, name)

			if fileExists(path) {
				makefiles = append(makefiles, path)
			}
		}
	}

	best := LangUnknown

	for _, lang := range []ProjectLanguage{LangGo, LangCpp, LangC} {

		if counts[lang] > counts[best] || (best == LangUnknown && counts[lang] > 0) {
			best = lang
		}
	}

	if best != LangUnknown {

		return best
	}

	for _, path := range makefiles {

		if lang := makefileLanguage(path); lang != LangUnknown {

			return lang
		}
	}

	return LangUnknown
}

/* Guesses the language built by a Makefile from the tools and file names
   it mentions.
   Parameters:
   - path: the path of the Makefile
   Returns:
   - ProjectLanguage: the language, LangUnknown if the Makefile gives no hint
 */
func makefileLanguage(path string) ProjectLanguage {
	data, err := os.ReadFile(path)

	if err != nil {

		return LangUnknown
	}

	text := string(data)

	switch {

	case strings.Contains(text, "go build") || strings.Contains(text, "go run") || strings.Contains(text, "$(GO)"):

		return LangGo

	case strings.Contains(text, "g++") || strings.Contains(text, "clang++") || strings.Contains(text, "CXX") || strings.Contains(text, ".cpp"):

		return LangCpp

	case strings.Contains(text, "gcc") || strings.Contains(text, "clang") || strings.Contains(text, "$(CC)") || strings.Contains(text, ".c "):

		return LangC
	}

	return LangUnknown
}

/* Reports whether a regular file exists.
   Parameters:
   - path: the path to check
   Returns:
   - bool: true if the path is an existing file and not a directory
 */
func fileExists(path string) bool {
	info, err := os.Stat(path)

	return err == nil && !info.IsDir()
}

/* Sets the detected language of the project and recolors the open file,
   since *.h files are colored as C++ in a C++ project.
   Parameters:
   - lang: the detected language of the project
 */
func (p *CodingPanel) setProject(lang ProjectLanguage) {

	if lang == p.project {

		return
	}

	p.project = lang

	if p.path != "" {
		p.language = languageForFile(p.path, lang)
		p.lineStates = nil
	}
}

package ide

import (
	"path/filepath"
	"strings"
	"unicode"

	"github.com/gdamore/tcell/v2"
)

// Style of language keywords.
var keywordStyle = tcell.StyleDefault.Foreground(tcell.ColorCornflowerBlue).Bold(true)

// Style of built-in and well-known type names.
var typeStyle = tcell.StyleDefault.Foreground(tcell.ColorMediumAquamarine)

// Style of predeclared constants such as true, false, nil and NULL.
var constantStyle = tcell.StyleDefault.Foreground(tcell.ColorLightSkyBlue)

// Style of built-in functions.
var builtinStyle = tcell.StyleDefault.Foreground(tcell.ColorKhaki)

// Style of string and character literals.
var stringStyle = tcell.StyleDefault.Foreground(tcell.ColorSandyBrown)

// Style of escape sequences inside string and character literals.
var escapeStyle = tcell.StyleDefault.Foreground(tcell.ColorGold)

// Style of numeric literals.
var numberStyle = tcell.StyleDefault.Foreground(tcell.ColorDarkSeaGreen)

// Style of comments.
var commentStyle = tcell.StyleDefault.Foreground(tcell.ColorOliveDrab).Italic(true)

// Style of C and C++ preprocessor directives.
var preprocessorStyle = tcell.StyleDefault.Foreground(tcell.ColorOrchid)

// SyntaxLanguage describes the lexical rules and word lists of a language
// used for syntax coloring.
type SyntaxLanguage struct {
	// Name of the language.
	name string

	// Reserved words of the language.
	keywords map[string]bool

	// Built-in and commonly used type names.
	types map[string]bool

	// Predeclared constant names.
	constants map[string]bool

	// Built-in function names.
	builtins map[string]bool

	// True if backtick quoted raw strings, which can span lines, exist.
	rawStrings bool

	// True if lines starting with '#' are preprocessor directives.
	preprocessor bool

	// True if a single quote can separate digits in numbers, e.g. 1'000.
	digitSeparators bool
}

// LexState is the lexer state carried from the end of one line to the
// start of the next one.
type LexState int

// Lexer states between lines.
const (
	// Plain code.
	lexNormal LexState = iota

	// Inside a /* */ block comment.
	lexBlockComment

	// Inside a Go raw string literal.
	lexRawString
)

/* Builds a set from a space separated list of words.
   Parameters:
   - words: the space separated words
   Returns:
   - map[string]bool: the set of the words
 */
func wordSet(words string) map[string]bool {
	set := map[string]bool{}

	for _, word := range strings.Fields(words) {
		set[word] = true
	}

	return set
}

// Keywords common to C and C++.
const cCommonKeywords = "auto break case const continue default do else enum extern for goto if inline " +
	"register return sizeof static struct switch typedef union volatile while alignas alignof " +
	"static_assert thread_local constexpr"

// Type names common to C and C++.
const cCommonTypes = "void char short int long float double signed unsigned bool size_t ssize_t ptrdiff_t " +
	"int8_t int16_t int32_t int64_t uint8_t uint16_t uint32_t uint64_t intptr_t uintptr_t " +
	"intmax_t uintmax_t wchar_t FILE va_list"

// Syntax rules of the Go language.
var goLanguage = &SyntaxLanguage{
	name: "Go",
	keywords: wordSet("break case chan const continue default defer else fallthrough for func go goto if " +
		"import interface map package range return select struct switch type var"),
	types: wordSet("any bool byte comparable complex64 complex128 error float32 float64 int int8 int16 " +
		"int32 int64 rune string uint uint8 uint16 uint32 uint64 uintptr"),
	constants: wordSet("true false iota nil"),
	builtins: wordSet("append cap clear close complex copy delete imag len make max min new panic print " +
		"println real recover"),
	rawStrings: true,
}

// Syntax rules of the C language.
var cLanguage = &SyntaxLanguage{
	name:         "C",
	keywords:     wordSet(cCommonKeywords + " restrict typeof _Alignas _Alignof _Atomic _Generic _Noreturn _Static_assert _Thread_local"),
	types:        wordSet(cCommonTypes + " _Bool _Complex _Imaginary"),
	constants:    wordSet("NULL true false nullptr EOF"),
	builtins:     map[string]bool{},
	preprocessor: true,
}

// Syntax rules of the C++ language.
var cppLanguage = &SyntaxLanguage{
	name: "C++",
	keywords: wordSet(cCommonKeywords + " and and_eq asm bitand bitor catch class compl concept consteval " +
		"constinit const_cast co_await co_return co_yield decltype delete dynamic_cast explicit export " +
		"final friend mutable namespace new noexcept not not_eq operator or or_eq override private " +
		"protected public reinterpret_cast requires static_cast template this throw try typeid typename " +
		"using virtual xor xor_eq"),
	types:           wordSet(cCommonTypes + " char8_t char16_t char32_t"),
	constants:       wordSet("NULL true false nullptr EOF"),
	builtins:        map[string]bool{},
	preprocessor:    true,
	digitSeparators: true,
}

// Languages selected by lower case file extension.
var syntaxLanguages = map[string]*SyntaxLanguage{
	".go":  goLanguage,
	".c":   cLanguage,
	".h":   cLanguage,
	".cpp": cppLanguage,
	".hpp": cppLanguage,
}

/* Returns the syntax rules for a file based on its extension. A *.h file
   is colored as C++ when the project is detected as a C++ project.
   Parameters:
   - path: the path of the file
   - project: the detected language of the project
   Returns:
   - *SyntaxLanguage: the language, or nil if the file is not colored
 */
func languageForFile(path string, project ProjectLanguage) *SyntaxLanguage {
	ext := strings.ToLower(filepath.Ext(path))

	if ext == ".h" && project == LangCpp {

		return cppLanguage
	}

	return syntaxLanguages[ext]
}

/* Reports whether a character can start an identifier.
   Parameters:
   - r: the character
   Returns:
   - bool: true for letters and underscore
 */
func isIdentStart(r rune) bool {

	return r == '_' || unicode.IsLetter(r)
}

/* Reports whether a character can continue an identifier.
   Parameters:
   - r: the character
   Returns:
   - bool: true for letters, digits and underscore
 */
func isIdentPart(r rune) bool {

	return isIdentStart(r) || unicode.IsDigit(r)
}

/* Colors one line of source code.
   Parameters:
   - lang: the language rules
   - line: the characters of the line
   - state: the lexer state at the start of the line
   Returns:
   - []tcell.Style: the style of each character of the line
   - LexState: the lexer state at the end of the line
 */
func highlightLine(lang *SyntaxLanguage, line []rune, state LexState) ([]tcell.Style, LexState) {
	styles := make([]tcell.Style, len(line))

	for i := range styles {
		styles[i] = textStyle
	}

	fill := func(from, to int, style tcell.Style) {

		for k := from; k < to && k < len(line); k++ {
			styles[k] = style
		}
	}

	i := 0

	if state == lexBlockComment {
		end := indexOf(line, 0, "*/")

		if end < 0 {
			fill(0, len(line), commentStyle)

			return styles, lexBlockComment
		}

		fill(0, end+2, commentStyle)
		i = end + 2
	}

	if state == lexRawString {
		end := indexOf(line, 0, "`")

		if end < 0 {
			fill(0, len(line), stringStyle)

			return styles, lexRawString
		}

		fill(0, end+1, stringStyle)
		i = end + 1
	}

	if lang.preprocessor && state == lexNormal {
		i = highlightDirective(line, styles)
	}

	for i < len(line) {
		r := line[i]
		next := rune(0)

		if i+1 < len(line) {
			next = line[i+1]
		}

		switch {

		case r == '/' && next == '/':
			fill(i, len(line), commentStyle)

			return styles, lexNormal

		case r == '/' && next == '*':
			end := indexOf(line, i+2, "*/")

			if end < 0 {
				fill(i, len(line), commentStyle)

				return styles, lexBlockComment
			}

			fill(i, end+2, commentStyle)
			i = end + 2

		case r == '`' && lang.rawStrings:
			end := indexOf(line, i+1, "`")

			if end < 0 {
				fill(i, len(line), stringStyle)

				return styles, lexRawString
			}

			fill(i, end+1, stringStyle)
			i = end + 1

		case r == '"' || r == '\'':
			i = highlightQuoted(line, i, styles)

		case unicode.IsDigit(r) || (r == '.' && unicode.IsDigit(next)):
			i = highlightNumber(lang, line, i, styles)

		case isIdentStart(r):
			start := i

			for i < len(line) && isIdentPart(line[i]) {
				i++
			}

			word := string(line[start:i])

			if style, ok := wordStyle(lang, word); ok {
				fill(start, i, style)
			}

		default:
			i++
		}
	}

	return styles, lexNormal
}

/* Returns the style of an identifier if it is a known word of the language.
   Parameters:
   - lang: the language rules
   - word: the identifier
   Returns:
   - tcell.Style: the style of the word
   - bool: false if the word is an ordinary identifier
 */
func wordStyle(lang *SyntaxLanguage, word string) (tcell.Style, bool) {

	switch {

	case lang.keywords[word]:

		return keywordStyle, true

	case lang.types[word]:

		return typeStyle, true

	case lang.constants[word]:

		return constantStyle, true

	case lang.builtins[word]:

		return builtinStyle, true
	}

	return textStyle, false
}

/* Returns the index of the first occurrence of a text in a line.
   Parameters:
   - line: the characters to search
   - from: the index the search starts at
   - text: the text to find
   Returns:
   - int: the index of the text, or -1 if not found
 */
func indexOf(line []rune, from int, text string) int {
	pattern := []rune(text)

	for i := from; i+len(pattern) <= len(line); i++ {
		match := true

		for k, r := range pattern {

			if line[i+k] != r {
				match = false

				break
			}
		}

		if match {

			return i
		}
	}

	return -1
}

/* Colors a string or character literal that starts at a quote and ends
   at the matching unescaped quote or the end of the line.
   Parameters:
   - line: the characters of the line
   - start: the index of the opening quote
   - styles: the styles of the line, updated in place
   Returns:
   - int: the index after the literal
 */
func highlightQuoted(line []rune, start int, styles []tcell.Style) int {
	quote := line[start]
	styles[start] = stringStyle
	i := start + 1

	for i < len(line) {

		if line[i] == '\\' {
			styles[i] = escapeStyle

			if i+1 < len(line) {
				styles[i+1] = escapeStyle
			}

			i += 2

			continue
		}

		styles[i] = stringStyle

		if line[i] == quote {

			return i + 1
		}

		i++
	}

	return len(line)
}

/* Colors a numeric literal, including hexadecimal, binary, octal, floating
   point, exponent and suffix forms.
   Parameters:
   - lang: the language rules
   - line: the characters of the line
   - start: the index of the first character of the number
   - styles: the styles of the line, updated in place
   Returns:
   - int: the index after the number
 */
func highlightNumber(lang *SyntaxLanguage, line []rune, start int, styles []tcell.Style) int {
	i := start
	hex := i+1 < len(line) && line[i] == '0' && (line[i+1] == 'x' || line[i+1] == 'X')

	for i < len(line) {
		r := line[i]

		if isIdentPart(r) || r == '.' {
			i++

			continue
		}

		exponent := line[i-1] == 'e' || line[i-1] == 'E'

		if hex {
			exponent = line[i-1] == 'p' || line[i-1] == 'P'
		}

		if (r == '+' || r == '-') && exponent {
			i++

			continue
		}

		if r == '\'' && lang.digitSeparators && i+1 < len(line) && unicode.IsDigit(line[i+1]) {
			i++

			continue
		}

		break
	}

	for k := start; k < i; k++ {
		styles[k] = numberStyle
	}

	return i
}

/* Colors a C or C++ preprocessor directive at the start of a line, such as
   #include or #define, and the header name of an #include.
   Parameters:
   - line: the characters of the line
   - styles: the styles of the line, updated in place
   Returns:
   - int: the index where normal coloring continues
 */
func highlightDirective(line []rune, styles []tcell.Style) int {
	i := 0

	for i < len(line) && (line[i] == ' ' || line[i] == '\t') {
		i++
	}

	if i >= len(line) || line[i] != '#' {

		return 0
	}

	start := i
	i++

	for i < len(line) && (line[i] == ' ' || line[i] == '\t') {
		i++
	}

	nameStart := i

	for i < len(line) && isIdentPart(line[i]) {
		i++
	}

	for k := start; k < i; k++ {
		styles[k] = preprocessorStyle
	}

	if string(line[nameStart:i]) != "include" {

		return i
	}

	for i < len(line) && (line[i] == ' ' || line[i] == '\t') {
		i++
	}

	if i < len(line) && line[i] == '<' {
		end := indexOf(line, i, ">")

		if end < 0 {
			end = len(line) - 1
		}

		for k := i; k <= end; k++ {
			styles[k] = stringStyle
		}

		return end + 1
	}

	return i
}

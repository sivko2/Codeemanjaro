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

// Style of shell and Makefile variable references such as $HOME or $(CC).
var variableStyle = tcell.StyleDefault.Foreground(tcell.ColorOrchid)

// Style of Makefile rule targets.
var targetStyle = tcell.StyleDefault.Foreground(tcell.ColorKhaki).Bold(true)

// Style of Markdown headings.
var headingStyle = tcell.StyleDefault.Foreground(tcell.ColorGold).Bold(true)

// Style of Markdown list markers, block quote markers and horizontal rules.
var markerStyle = tcell.StyleDefault.Foreground(tcell.ColorOrchid).Bold(true)

// Style of Markdown inline code and fenced code blocks.
var codeStyle = tcell.StyleDefault.Foreground(tcell.ColorSandyBrown)

// Style of Markdown bold and italic text.
var emphasisStyle = tcell.StyleDefault.Foreground(tcell.ColorWhite).Bold(true)

// Style of Markdown link and image texts.
var linkTextStyle = tcell.StyleDefault.Foreground(tcell.ColorMediumAquamarine).Underline(true)

// Style of Markdown link and image targets.
var linkURLStyle = tcell.StyleDefault.Foreground(tcell.ColorGray)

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

	// True if '#' starts a line comment instead of // and /* */.
	hashComments bool

	// True if $NAME, ${NAME} and $(NAME) are variable references.
	dollarVariables bool

	// True if a target before ':' at the start of a line is a Makefile rule.
	makeTargets bool

	// True if words such as v1.2.3 are module versions, colored as numbers.
	versionWords bool

	// True if the file is Markdown, which has its own line based coloring.
	markdown bool

	// True if the file is HTML, which has its own tag based coloring.
	html bool

	// True if a backslash escapes characters inside backtick strings, as in
	// JavaScript template literals.
	backtickEscapes bool

	// True if """ and ''' start strings that can span lines, as in Python
	// and Java text blocks.
	tripleQuotes bool

	// True if @name is a decorator, annotation or at-rule.
	decorators bool

	// True if '#' starts a comment anywhere outside a string, not only after
	// white space.
	hashAnywhere bool

	// True if only /* */ comments exist and // is not a comment, as in CSS.
	blockCommentsOnly bool

	// True if 'name is a lifetime and name! is a macro call, as in Rust.
	lifetimes bool

	// True if #[...] and #![...] are attributes and r"..." and r#"..."# are
	// raw strings, as in Rust.
	rustSyntax bool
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

	// Inside a Markdown fenced code block.
	lexCodeFence

	// Inside a string started by """.
	lexTripleDouble

	// Inside a string started by '''.
	lexTripleSingle

	// Inside an HTML <!-- --> comment.
	lexHTMLComment

	// Inside an HTML tag, among its attributes.
	lexHTMLTag

	// Inside an HTML <script> start tag, among its attributes.
	lexHTMLScriptTag

	// Inside an HTML <style> start tag, among its attributes.
	lexHTMLStyleTag
)

// Base of the states inside the content of an HTML <script> element. The
// JavaScript lexer state is added to it.
const lexHTMLScript LexState = 100

// Base of the states inside the content of an HTML <style> element. The
// CSS lexer state is added to it.
const lexHTMLStyle LexState = 200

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

// Syntax rules of shell scripts.
var shellLanguage = &SyntaxLanguage{
	name: "Shell",
	keywords: wordSet("if then else elif fi case esac for select while until do done in function " +
		"time return break continue local export readonly declare typeset unset shift exit"),
	types:     map[string]bool{},
	constants: wordSet("true false"),
	builtins: wordSet("echo printf read cd pwd test source eval exec set trap wait kill alias unalias " +
		"getopts let mapfile type command builtin hash ulimit umask"),
	hashComments:    true,
	dollarVariables: true,
}

// Syntax rules of Makefiles.
var makeLanguage = &SyntaxLanguage{
	name: "Makefile",
	keywords: wordSet("ifeq ifneq ifdef ifndef else endif include sinclude define endef " +
		"export unexport override private vpath"),
	types:     map[string]bool{},
	constants: map[string]bool{},
	builtins: wordSet("subst patsubst strip findstring filter sort word wordlist words " +
		"firstword lastword dir notdir suffix basename addsuffix addprefix join wildcard realpath " +
		"abspath error warning info shell origin flavor foreach if or and call eval file value"),
	hashComments:    true,
	dollarVariables: true,
	makeTargets:     true,
}

// Syntax rules of go.mod files.
var goModLanguage = &SyntaxLanguage{
	name:         "go.mod",
	keywords:     wordSet("module go toolchain godebug require replace exclude retract tool ignore"),
	types:        map[string]bool{},
	constants:    wordSet("indirect"),
	builtins:     map[string]bool{},
	rawStrings:   true,
	versionWords: true,
}

// Syntax rules of Markdown files.
var markdownLanguage = &SyntaxLanguage{
	name:     "Markdown",
	markdown: true,
}

// Languages selected by lower case file extension.
var syntaxLanguages = map[string]*SyntaxLanguage{
	".go":   goLanguage,
	".c":    cLanguage,
	".h":    cLanguage,
	".cpp":  cppLanguage,
	".hpp":  cppLanguage,
	".sh":   shellLanguage,
	".bash": shellLanguage,
	".mk":   makeLanguage,
	".md":   markdownLanguage,
	".js":   javaScriptLanguage,
	".mjs":  javaScriptLanguage,
	".cjs":  javaScriptLanguage,
	".jsx":  javaScriptLanguage,
	".html": htmlLanguage,
	".htm":  htmlLanguage,
	".css":  cssLanguage,
	".py":   pythonLanguage,
	".pyw":  pythonLanguage,
	".rs":   rustLanguage,
	".java": javaLanguage,
}

// Languages selected by lower case file name, for files without a
// meaningful extension.
var syntaxFileNames = map[string]*SyntaxLanguage{
	"makefile":    makeLanguage,
	"gnumakefile": makeLanguage,
	"go.mod":      goModLanguage,
}

/* Returns the syntax rules for a file based on its extension. A *.h file
   is colored as C++ when the project is detected as a C++ project. A
   Makefile and go.mod are recognized by their names.
   Parameters:
   - path: the path of the file
   - project: the detected language of the project
   Returns:
   - *SyntaxLanguage: the language, or nil if the file is not colored
 */
func languageForFile(path string, project ProjectLanguage) *SyntaxLanguage {

	if lang, ok := syntaxFileNames[strings.ToLower(filepath.Base(path))]; ok {

		return lang
	}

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
	if lang.markdown {

		return highlightMarkdown(line, state)
	}

	if lang.html {

		return highlightHTML(line, state)
	}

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

	if state == lexTripleDouble || state == lexTripleSingle {
		quotes := `"""`

		if state == lexTripleSingle {
			quotes = "'''"
		}

		end := indexOf(line, 0, quotes)

		if end < 0 {
			fill(0, len(line), stringStyle)

			return styles, state
		}

		fill(0, end+3, stringStyle)
		i = end + 3
	}

	if state == lexRawString {
		end := closingBacktick(lang, line, 0)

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

	if lang.makeTargets && state == lexNormal {
		highlightMakeTarget(line, styles)
	}

	for i < len(line) {
		r := line[i]
		next := rune(0)

		if i+1 < len(line) {
			next = line[i+1]
		}

		switch {

		case r == '#' && lang.hashComments && (lang.hashAnywhere || i == 0 || unicode.IsSpace(line[i-1]) || line[i-1] == ';'):
			fill(i, len(line), commentStyle)

			return styles, lexNormal

		case r == '$' && lang.dollarVariables:
			i = highlightVariable(line, i, styles)

		case (r == '/' && next == '/' || r == '/' && next == '*') && lang.hashComments:
			i++

		case r == '/' && next == '/' && lang.blockCommentsOnly:
			i += 2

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

		case r == '#' && lang.rustSyntax && (next == '[' || next == '!' && i+2 < len(line) && line[i+2] == '['):
			i = highlightAttribute(line, i, styles)

		case r == '@' && lang.decorators && isIdentStart(next):
			start := i
			i++

			for i < len(line) && (isIdentPart(line[i]) || line[i] == '.' || line[i] == '-') {
				i++
			}

			fill(start, i, preprocessorStyle)

		case r == '`' && lang.rawStrings:
			end := closingBacktick(lang, line, i+1)

			if end < 0 {
				fill(i, len(line), stringStyle)

				return styles, lexRawString
			}

			fill(i, end+1, stringStyle)
			i = end + 1

		case (r == '"' || r == '\'') && lang.tripleQuotes && i+2 < len(line) && line[i+1] == r && line[i+2] == r:
			end := indexOf(line, i+3, string([]rune{r, r, r}))

			if end < 0 {
				fill(i, len(line), stringStyle)

				if r == '"' {

					return styles, lexTripleDouble
				}

				return styles, lexTripleSingle
			}

			fill(i, end+3, stringStyle)
			i = end + 3

		case r == '\'' && lang.lifetimes && isLifetime(line, i):
			start := i
			i++

			for i < len(line) && isIdentPart(line[i]) {
				i++
			}

			fill(start, i, typeStyle)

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

			if lang.versionWords && isVersionStart(line, start) {

				for i < len(line) && (isIdentPart(line[i]) || strings.ContainsRune(".+-", line[i])) {
					i++
				}

				fill(start, i, numberStyle)

				continue
			}

			if lang.rustSyntax && (word == "r" || word == "br") {

				if end := rustRawStringEnd(line, i); end > 0 {
					fill(start, end, stringStyle)
					i = end

					continue
				}
			}

			if lang.lifetimes && i < len(line) && line[i] == '!' && (i+1 >= len(line) || line[i+1] != '=') {
				fill(start, i+1, builtinStyle)
				i++

				continue
			}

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

/* Colors a shell or Makefile variable reference that starts at '$': $NAME,
   a special parameter such as $1 or $@, ${NAME} and $(NAME). A $(...) or
   ${...} reference ends at its matching closing bracket on the same line.
   Parameters:
   - line: the characters of the line
   - start: the index of the '$'
   - styles: the styles of the line, updated in place
   Returns:
   - int: the index after the reference
 */
func highlightVariable(line []rune, start int, styles []tcell.Style) int {
	i := start + 1

	if i >= len(line) {
		styles[start] = variableStyle

		return i
	}

	switch r := line[i]; {

	case r == '(' || r == '{':
		closing := ')'

		if r == '{' {
			closing = '}'
		}

		depth := 0

		for i < len(line) {

			if line[i] == r {
				depth++
			} else if line[i] == closing {
				depth--

				if depth == 0 {
					i++

					break
				}
			}

			i++
		}

	case isIdentStart(r):

		for i < len(line) && isIdentPart(line[i]) {
			i++
		}

	case unicode.IsDigit(r) || strings.ContainsRune("@<^?*+%#!$-", r):
		i++
	}

	for k := start; k < i; k++ {
		styles[k] = variableStyle
	}

	return i
}

/* Colors the target of a Makefile rule: the text before a single ':' on a
   line that does not start with a tab (a recipe) and is not a variable
   assignment such as NAME := value.
   Parameters:
   - line: the characters of the line
   - styles: the styles of the line, updated in place
 */
func highlightMakeTarget(line []rune, styles []tcell.Style) {

	if len(line) == 0 || line[0] == '\t' || line[0] == '#' {

		return
	}

	for i, r := range line {

		if r == '=' || r == '#' {

			return
		}

		if r != ':' {

			continue
		}

		if i+1 < len(line) && (line[i+1] == '=' || line[i+1] == ':' && i+2 < len(line) && line[i+2] == '=') {

			return
		}

		if strings.TrimSpace(string(line[:i])) == "" {

			return
		}

		for k := 0; k < i; k++ {
			styles[k] = targetStyle
		}

		return
	}
}

/* Reports whether a word is a module version such as v1.2.3, which starts
   with 'v' followed by a digit.
   Parameters:
   - line: the characters of the line
   - start: the index of the first character of the word
   Returns:
   - bool: true if the word is a version
 */
func isVersionStart(line []rune, start int) bool {

	return line[start] == 'v' && start+1 < len(line) && unicode.IsDigit(line[start+1])
}

/* Colors a line of a Markdown file: fenced code blocks, headings, block
   quotes, list markers, horizontal rules and, in other text, inline code,
   bold and italic text, links and images.
   Parameters:
   - line: the characters of the line
   - state: the lexer state at the start of the line
   Returns:
   - []tcell.Style: the style of each character of the line
   - LexState: the lexer state at the end of the line
 */
func highlightMarkdown(line []rune, state LexState) ([]tcell.Style, LexState) {
	styles := make([]tcell.Style, len(line))
	trimmed := strings.TrimSpace(string(line))
	fence := strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~")
	style := textStyle

	switch {

	case fence:
		style = markerStyle

	case state == lexCodeFence:
		style = codeStyle

	case strings.HasPrefix(trimmed, "#"):
		style = headingStyle

	case isMarkdownRule(trimmed):
		style = markerStyle
	}

	for i := range styles {
		styles[i] = style
	}

	if fence {

		if state == lexCodeFence {

			return styles, lexNormal
		}

		return styles, lexCodeFence
	}

	if state == lexCodeFence {

		return styles, lexCodeFence
	}

	if style != textStyle {

		return styles, lexNormal
	}

	i := highlightMarkdownMarker(line, styles)
	highlightMarkdownInline(line, i, styles)

	return styles, lexNormal
}

/* Reports whether a trimmed Markdown line is a horizontal rule: three or
   more '-', '*' or '_' characters, optionally separated by spaces.
   Parameters:
   - trimmed: the line without leading and trailing white space
   Returns:
   - bool: true if the line is a horizontal rule
 */
func isMarkdownRule(trimmed string) bool {
	text := strings.ReplaceAll(trimmed, " ", "")

	if len(text) < 3 {

		return false
	}

	return strings.Trim(text, "-") == "" || strings.Trim(text, "*") == "" || strings.Trim(text, "_") == ""
}

/* Colors the block quote and list markers at the start of a Markdown line,
   such as "> ", "- ", "* ", "+ " and "1. ".
   Parameters:
   - line: the characters of the line
   - styles: the styles of the line, updated in place
   Returns:
   - int: the index where the text after the markers starts
 */
func highlightMarkdownMarker(line []rune, styles []tcell.Style) int {
	i := 0

	for {

		for i < len(line) && (line[i] == ' ' || line[i] == '\t') {
			i++
		}

		if i >= len(line) {

			return i
		}

		end := i

		switch {

		case line[i] == '>':
			end = i + 1

		case strings.ContainsRune("-*+", line[i]) && i+1 < len(line) && line[i+1] == ' ':
			end = i + 1

		case unicode.IsDigit(line[i]):
			k := i

			for k < len(line) && unicode.IsDigit(line[k]) {
				k++
			}

			if k+1 < len(line) && (line[k] == '.' || line[k] == ')') && line[k+1] == ' ' {
				end = k + 1
			}
		}

		if end == i {

			return i
		}

		for k := i; k < end; k++ {
			styles[k] = markerStyle
		}

		i = end
	}
}

/* Colors inline Markdown elements from a position to the end of the line:
   `code`, **bold**, *italic*, _italic_, [links](url) and ![images](url).
   Parameters:
   - line: the characters of the line
   - start: the index where coloring starts
   - styles: the styles of the line, updated in place
 */
func highlightMarkdownInline(line []rune, start int, styles []tcell.Style) {
	fill := func(from, to int, style tcell.Style) {

		for k := from; k < to && k < len(line); k++ {
			styles[k] = style
		}
	}

	i := start

	for i < len(line) {
		r := line[i]

		switch {

		case r == '\\':
			i += 2

		case r == '`':
			k := i

			for k < len(line) && line[k] == '`' {
				k++
			}

			end := indexOf(line, k, string(line[i:k]))

			if end < 0 {
				i = k

				continue
			}

			fill(i, end+k-i, codeStyle)
			i = end + k - i

		case r == '*' || r == '_':
			k := i

			for k < len(line) && line[k] == r && k-i < 2 {
				k++
			}

			if k >= len(line) || line[k] == ' ' || (r == '_' && i > 0 && isIdentPart(line[i-1])) {
				i = k

				continue
			}

			end := indexOf(line, k, string(line[i:k]))

			if end < 0 || line[end-1] == ' ' {
				i = k

				continue
			}

			fill(i, end+k-i, emphasisStyle)
			i = end + k - i

		case r == '[' || (r == '!' && i+1 < len(line) && line[i+1] == '['):
			open := i

			if r == '!' {
				open++
			}

			closeText := indexOf(line, open+1, "]")

			if closeText < 0 || closeText+1 >= len(line) || line[closeText+1] != '(' {
				i = open + 1

				continue
			}

			closeURL := indexOf(line, closeText+2, ")")

			if closeURL < 0 {
				i = open + 1

				continue
			}

			fill(i, closeText+1, linkTextStyle)
			fill(closeText+1, closeURL+1, linkURLStyle)
			i = closeURL + 1

		default:
			i++
		}
	}
}

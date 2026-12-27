package ide

import (
	"unicode"

	"github.com/gdamore/tcell/v2"
)

// Syntax rules of the JavaScript language.
var javaScriptLanguage = &SyntaxLanguage{
	name: "JavaScript",
	keywords: wordSet("async await break case catch class const continue debugger default delete do else " +
		"export extends finally for from function if import in instanceof let new of return static super " +
		"switch this throw try typeof var void while with yield"),
	types: wordSet("Array ArrayBuffer BigInt Boolean Date Error Function Map Number Object Promise Proxy " +
		"Reflect RegExp Set String Symbol TypeError WeakMap WeakSet JSON Math Intl"),
	constants: wordSet("true false null undefined NaN Infinity"),
	builtins: wordSet("console document window globalThis require module exports parseInt parseFloat " +
		"isNaN isFinite setTimeout setInterval clearTimeout clearInterval fetch alert structuredClone"),
	rawStrings:      true,
	backtickEscapes: true,
	decorators:      true,
}

// Syntax rules of CSS, used for *.css files and HTML <style> elements.
var cssLanguage = &SyntaxLanguage{
	name:              "CSS",
	keywords:          wordSet("important"),
	types:             map[string]bool{},
	constants:         wordSet("inherit initial unset revert none auto transparent currentColor"),
	builtins:          wordSet("url rgb rgba hsl hsla var calc min max clamp attr"),
	decorators:        true,
	blockCommentsOnly: true,
}

// Syntax rules of HTML5 files. Elements <script> and <style> are colored as
// JavaScript and CSS.
var htmlLanguage = &SyntaxLanguage{
	name: "HTML",
	html: true,
}

// Syntax rules of the Python language.
var pythonLanguage = &SyntaxLanguage{
	name: "Python",
	keywords: wordSet("and as assert async await break class continue def del elif else except finally " +
		"for from global if import in is lambda nonlocal not or pass raise return try while with yield"),
	types: wordSet("int float complex str bytes bytearray bool list dict set frozenset tuple object type " +
		"range memoryview BaseException Exception ValueError TypeError KeyError IndexError " +
		"AttributeError RuntimeError StopIteration OSError NotImplementedError"),
	constants: wordSet("True False None NotImplemented Ellipsis self cls __name__ __file__"),
	builtins: wordSet("abs all any ascii bin callable chr classmethod compile delattr dir divmod enumerate " +
		"eval exec filter format getattr globals hasattr hash help hex id input isinstance issubclass " +
		"iter len locals map max min next oct open ord pow print property repr reversed round setattr " +
		"slice sorted staticmethod sum super vars zip __import__"),
	hashComments: true,
	hashAnywhere: true,
	tripleQuotes: true,
	decorators:   true,
}

// Syntax rules of the Rust language.
var rustLanguage = &SyntaxLanguage{
	name: "Rust",
	keywords: wordSet("as async await break const continue crate dyn else enum extern fn for if impl in " +
		"let loop match mod move mut pub ref return self Self static struct super trait type union " +
		"unsafe use where while"),
	types: wordSet("bool char str i8 i16 i32 i64 i128 isize u8 u16 u32 u64 u128 usize f32 f64 String " +
		"Vec Option Result Box Rc Arc RefCell Cell HashMap HashSet BTreeMap BTreeSet"),
	constants:  wordSet("true false None Some Ok Err"),
	builtins:   map[string]bool{},
	lifetimes:  true,
	rustSyntax: true,
}

// Syntax rules of the Java language.
var javaLanguage = &SyntaxLanguage{
	name: "Java",
	keywords: wordSet("abstract assert break case catch class const continue default do else enum " +
		"extends final finally for goto if implements import instanceof interface native new package " +
		"permits private protected public record return sealed static strictfp super switch " +
		"synchronized this throw throws transient try var volatile while yield"),
	types: wordSet("boolean byte char short int long float double void String Object Integer Long " +
		"Double Float Boolean Character Byte Short StringBuilder List Map Set ArrayList HashMap " +
		"HashSet Optional Exception RuntimeException Thread"),
	constants:    wordSet("true false null"),
	builtins:     wordSet("System Math"),
	tripleQuotes: true,
	decorators:   true,
}

/* Returns the index of the closing backtick of a backtick string. With
   backtick escapes, a backtick after a backslash does not close the string.
   Parameters:
   - lang: the language rules
   - line: the characters of the line
   - from: the index the search starts at
   Returns:
   - int: the index of the closing backtick, or -1 if not found
 */
func closingBacktick(lang *SyntaxLanguage, line []rune, from int) int {

	if !lang.backtickEscapes {

		return indexOf(line, from, "`")
	}

	for i := from; i < len(line); i++ {

		if line[i] == '\\' {
			i++

			continue
		}

		if line[i] == '`' {

			return i
		}
	}

	return -1
}

/* Reports whether a single quote starts a Rust lifetime such as 'a or
   'static rather than a character literal such as 'a'.
   Parameters:
   - line: the characters of the line
   - start: the index of the single quote
   Returns:
   - bool: true if the quote starts a lifetime
 */
func isLifetime(line []rune, start int) bool {
	i := start + 1

	if i >= len(line) || !isIdentStart(line[i]) {

		return false
	}

	for i < len(line) && isIdentPart(line[i]) {
		i++
	}

	return i >= len(line) || line[i] != '\''
}

/* Returns the end of a Rust raw string such as r"..." or r#"..."# whose
   prefix r or br ends at the given index.
   Parameters:
   - line: the characters of the line
   - start: the index after the r prefix
   Returns:
   - int: the index after the raw string, the end of the line if the string
     is not closed, or -1 if no raw string starts there
 */
func rustRawStringEnd(line []rune, start int) int {
	i := start

	for i < len(line) && line[i] == '#' {
		i++
	}

	if i >= len(line) || line[i] != '"' {

		return -1
	}

	closing := "\""

	for k := start; k < i; k++ {
		closing += "#"
	}

	end := indexOf(line, i+1, closing)

	if end < 0 {

		return len(line)
	}

	return end + len([]rune(closing))
}

/* Colors a Rust attribute such as #[derive(Debug)] or #![allow(unused)] up
   to its matching closing bracket on the same line.
   Parameters:
   - line: the characters of the line
   - start: the index of the '#'
   - styles: the styles of the line, updated in place
   Returns:
   - int: the index after the attribute
 */
func highlightAttribute(line []rune, start int, styles []tcell.Style) int {
	i := start
	depth := 0

	for i < len(line) {
		r := line[i]
		i++

		if r == '[' {
			depth++
		} else if r == ']' {
			depth--

			if depth == 0 {

				break
			}
		}
	}

	for k := start; k < i; k++ {
		styles[k] = preprocessorStyle
	}

	return i
}

/* Returns the index of the first occurrence of a text in a line, ignoring
   the case of letters.
   Parameters:
   - line: the characters to search
   - from: the index the search starts at
   - text: the lower case text to find
   Returns:
   - int: the index of the text, or -1 if not found
 */
func indexOfFold(line []rune, from int, text string) int {
	pattern := []rune(text)

	for i := from; i+len(pattern) <= len(line); i++ {
		match := true

		for k, r := range pattern {

			if unicode.ToLower(line[i+k]) != r {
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

/* Colors a line of an HTML file: tags, attributes, attribute values,
   comments, entities and the doctype. The content of <script> and <style>
   elements is colored as JavaScript and CSS.
   Parameters:
   - line: the characters of the line
   - state: the lexer state at the start of the line
   Returns:
   - []tcell.Style: the style of each character of the line
   - LexState: the lexer state at the end of the line
 */
func highlightHTML(line []rune, state LexState) ([]tcell.Style, LexState) {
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

	for {

		switch {

		case state == lexHTMLComment:
			end := indexOf(line, i, "-->")

			if end < 0 {
				fill(i, len(line), commentStyle)

				return styles, lexHTMLComment
			}

			fill(i, end+3, commentStyle)
			i = end + 3
			state = lexNormal

		case state == lexHTMLTag || state == lexHTMLScriptTag || state == lexHTMLStyleTag:
			end, closed, selfClosing := highlightHTMLAttributes(line, i, styles)
			i = end

			if !closed {

				return styles, state
			}

			switch {

			case selfClosing || state == lexHTMLTag:
				state = lexNormal

			case state == lexHTMLScriptTag:
				state = lexHTMLScript

			default:
				state = lexHTMLStyle
			}

		case state >= lexHTMLScript:
			base, lang, closing := lexHTMLScript, javaScriptLanguage, "</script"

			if state >= lexHTMLStyle {
				base, lang, closing = lexHTMLStyle, cssLanguage, "</style"
			}

			end := indexOfFold(line, i, closing)
			to := end

			if end < 0 {
				to = len(line)
			}

			inner, innerState := highlightLine(lang, line[i:to], state-base)
			copy(styles[i:to], inner)

			if end < 0 {

				return styles, base + innerState
			}

			i = end
			state = lexNormal

		case i >= len(line):

			return styles, lexNormal

		default:
			i = highlightHTMLText(line, i, styles, &state)
		}
	}
}

/* Colors HTML text outside tags from a position up to the start of the next
   tag or comment, or colors that tag name or comment start, and sets the
   lexer state the coloring continues in.
   Parameters:
   - line: the characters of the line
   - start: the index where coloring starts
   - styles: the styles of the line, updated in place
   - state: the lexer state, updated when a tag or a comment starts
   Returns:
   - int: the index where coloring continues
 */
func highlightHTMLText(line []rune, start int, styles []tcell.Style, state *LexState) int {
	i := start

	for i < len(line) {
		r := line[i]
		next := rune(0)

		if i+1 < len(line) {
			next = line[i+1]
		}

		switch {

		case r == '<' && indexOf(line, i, "<!--") == i:

			for k := i; k < i+4; k++ {
				styles[k] = commentStyle
			}

			*state = lexHTMLComment

			return i + 4

		case r == '<' && next == '!':
			end := indexOf(line, i, ">")

			if end < 0 {
				end = len(line) - 1
			}

			for k := i; k <= end; k++ {
				styles[k] = preprocessorStyle
			}

			i = end + 1

		case r == '<' && (unicode.IsLetter(next) || next == '/'):
			nameStart := i + 1

			if next == '/' {
				nameStart++
			}

			end := nameStart

			for end < len(line) && (isIdentPart(line[end]) || line[end] == '-' || line[end] == ':') {
				end++
			}

			for k := i; k < end; k++ {
				styles[k] = keywordStyle
			}

			name := ""

			if next != '/' {
				name = string(line[nameStart:end])
			}

			switch {

			case equalFold(name, "script"):
				*state = lexHTMLScriptTag

			case equalFold(name, "style"):
				*state = lexHTMLStyleTag

			default:
				*state = lexHTMLTag
			}

			return end

		case r == '&':
			end := i + 1

			for end < len(line) && end-i < 32 && (isIdentPart(line[end]) || line[end] == '#') {
				end++
			}

			if end < len(line) && line[end] == ';' && end > i+1 {

				for k := i; k <= end; k++ {
					styles[k] = escapeStyle
				}

				i = end + 1
			} else {
				i++
			}

		default:
			i++
		}
	}

	return i
}

/* Reports whether two ASCII texts are equal, ignoring the case of letters.
   Parameters:
   - a: the first text
   - b: the second text, in lower case
   Returns:
   - bool: true if the texts are equal
 */
func equalFold(a string, b string) bool {

	if len(a) != len(b) {

		return false
	}

	return indexOfFold([]rune(a), 0, b) == 0
}

/* Colors the attributes of an HTML tag from a position up to the closing
   '>' or '/>' of the tag.
   Parameters:
   - line: the characters of the line
   - start: the index where coloring starts
   - styles: the styles of the line, updated in place
   Returns:
   - int: the index after the tag, or the end of the line
   - bool: true if the tag is closed on this line
   - bool: true if the tag is closed by '/>'
 */
func highlightHTMLAttributes(line []rune, start int, styles []tcell.Style) (int, bool, bool) {
	i := start

	for i < len(line) {
		r := line[i]

		switch {

		case r == '>':
			styles[i] = keywordStyle

			return i + 1, true, false

		case r == '/' && i+1 < len(line) && line[i+1] == '>':
			styles[i] = keywordStyle
			styles[i+1] = keywordStyle

			return i + 2, true, true

		case r == '"' || r == '\'':
			end := indexOf(line, i+1, string(r))

			if end < 0 {
				end = len(line) - 1
			}

			for k := i; k <= end; k++ {
				styles[k] = stringStyle
			}

			i = end + 1

		case isIdentStart(r):
			nameStart := i

			for i < len(line) && (isIdentPart(line[i]) || line[i] == '-' || line[i] == ':' || line[i] == '.') {
				i++
			}

			for k := nameStart; k < i; k++ {
				styles[k] = typeStyle
			}

		default:
			i++
		}
	}

	return i, false, false
}

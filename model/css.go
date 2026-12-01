package model

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

// Property names and keywords of the white-space shorthand and its longhands.
const (
	cssWhiteSpace         = "white-space"
	cssWhiteSpaceCollapse = "white-space-collapse"
	cssTextWrapMode       = "text-wrap-mode"
	cssTextWrap           = "text-wrap"
	cssCollapse           = "collapse"
	cssPreserve           = "preserve"
	cssPreserveBreaks     = "preserve-breaks"
	cssWrap               = "wrap"
	cssNowrap             = "nowrap"
)

// cssToken is a token of an inline style attribute value, with its position in that value.
type cssToken struct {
	Type  css.TokenType
	Text  string
	Start int
	End   int
	// Depth is the number of functions and simple blocks the token is nested in. The opening and closing tokens of a function or a simple block have
	// the depth of the function or block itself.
	Depth int
}

// cssDeclaration is a declaration of an inline style attribute value.
type cssDeclaration struct {
	// Name is the property name with escapes decoded, ASCII-lowercased unless it is a custom property name.
	Name string
	// Value holds the tokens of the value, without leading and trailing whitespace and without a trailing "!important". Comments are not included.
	Value []cssToken
	// Important is true when the declaration ends with "!important".
	Important bool
	// Source is the value as written in the attribute value, from its first to its last token.
	Source string
}

// parseCSSDeclarations parses an inline style attribute value into its declarations, in order, the way CSS parses a list of declarations: parts which
// are not declarations, like at-rules and stray tokens, are skipped up to the next ";" outside of functions and simple blocks. Declarations without a
// ":" are skipped. Values are not validated.
func parseCSSDeclarations(style string) []cssDeclaration {
	tokens := cssTokenize(style)
	var declarations []cssDeclaration
	for i := 0; i < len(tokens); {
		switch tokens[i].Type { //nolint:exhaustive
		case css.WhitespaceToken, css.SemicolonToken:
			i++
		case css.AtKeywordToken:
			i = cssAtRuleEnd(tokens, i+1)
		case css.IdentToken, css.CustomPropertyNameToken:
			end := cssDeclarationEnd(tokens, i)
			if declaration, ok := cssParseDeclaration(style, tokens[i:end]); ok {
				declarations = append(declarations, declaration)
			}
			i = end
		default:
			i = cssDeclarationEnd(tokens, i)
		}
	}
	return declarations
}

// cssTokenize splits an inline style attribute value into tokens, without comments, and computes their depth.
func cssTokenize(style string) []cssToken {
	lexer := css.NewLexer(parse.NewInput(strings.NewReader(style)))
	var tokens []cssToken
	var closers []css.TokenType
	offset := 0
	for {
		tokenType, data := lexer.Next()
		if tokenType == css.ErrorToken {
			return tokens
		}
		start := offset
		offset += len(data)
		if tokenType == css.CommentToken {
			continue
		}
		// The lexer returns "--name(" as a custom property name followed by a parenthesis, while CSS tokenizes it as one function token.
		if tokenType == css.LeftParenthesisToken && len(tokens) > 0 {
			last := &tokens[len(tokens)-1]
			if last.Type == css.CustomPropertyNameToken && last.End == start {
				last.Type = css.FunctionToken
				last.Text = style[last.Start:offset]
				last.End = offset
				closers = append(closers, css.RightParenthesisToken)
				continue
			}
		}
		token := cssToken{Type: tokenType, Text: style[start:offset], Start: start, End: offset, Depth: len(closers)}
		if closer := cssCloser(tokenType); closer != css.ErrorToken {
			closers = append(closers, closer)
		} else if len(closers) > 0 && closers[len(closers)-1] == tokenType {
			closers = closers[:len(closers)-1]
			token.Depth = len(closers)
		}
		tokens = append(tokens, token)
	}
}

// cssCloser returns the token type which closes the function or simple block the given token type opens, or css.ErrorToken when it opens none.
func cssCloser(tokenType css.TokenType) css.TokenType {
	switch tokenType { //nolint:exhaustive
	case css.FunctionToken, css.LeftParenthesisToken:
		return css.RightParenthesisToken
	case css.LeftBracketToken:
		return css.RightBracketToken
	case css.LeftBraceToken:
		return css.RightBraceToken
	default:
		return css.ErrorToken
	}
}

// cssDeclarationEnd returns the index of the first ";" at depth 0 at or after the given index, or the number of tokens when there is none.
func cssDeclarationEnd(tokens []cssToken, i int) int {
	for ; i < len(tokens); i++ {
		if tokens[i].Type == css.SemicolonToken && tokens[i].Depth == 0 {
			return i
		}
	}
	return i
}

// cssAtRuleEnd returns the index after the at-rule whose prelude starts at the given index: after the first ";" at depth 0, or after the "{}" block at
// depth 0 which ends the at-rule.
func cssAtRuleEnd(tokens []cssToken, i int) int {
	for ; i < len(tokens); i++ {
		if tokens[i].Depth != 0 {
			continue
		}
		switch tokens[i].Type { //nolint:exhaustive
		case css.SemicolonToken:
			return i + 1
		case css.LeftBraceToken:
			// All tokens inside the block have a larger depth, so the next token at depth 0 closes the block.
			for j := i + 1; j < len(tokens); j++ {
				if tokens[j].Depth == 0 {
					return j + 1
				}
			}
			return len(tokens)
		}
	}
	return i
}

// cssParseDeclaration parses the tokens of one declaration, from its name up to the ";" which ends it. It returns false when there is no ":" after the
// name.
func cssParseDeclaration(style string, tokens []cssToken) (cssDeclaration, bool) {
	name := cssUnescape(tokens[0].Text)
	if !strings.HasPrefix(name, "--") {
		// CSS folds only ASCII letters. Unicode case mapping would match names browsers reject, like "white-space" with U+017F in place of "s".
		name = asciiLower(name)
	}
	i := 1
	for i < len(tokens) && tokens[i].Type == css.WhitespaceToken {
		i++
	}
	if i == len(tokens) || tokens[i].Type != css.ColonToken {
		return cssDeclaration{}, false
	}
	value := cssTrimWhitespace(tokens[i+1:])
	important := false
	// The value ends with "!important" when its last two tokens at depth 0, other than whitespace, are "!" and the identifier "important".
	last := len(value) - 1
	if last > 0 && value[last].Type == css.IdentToken && value[last].Depth == 0 && asciiLower(cssUnescape(value[last].Text)) == "important" {
		j := last - 1
		for j >= 0 && value[j].Type == css.WhitespaceToken {
			j--
		}
		if j >= 0 && value[j].Type == css.DelimToken && value[j].Text == "!" && value[j].Depth == 0 {
			value = cssTrimWhitespace(value[:j])
			important = true
		}
	}
	source := ""
	if len(value) > 0 {
		source = style[value[0].Start:value[len(value)-1].End]
	}
	return cssDeclaration{Name: name, Value: value, Important: important, Source: source}, true
}

// cssTrimWhitespace returns the tokens without leading and trailing whitespace tokens.
func cssTrimWhitespace(tokens []cssToken) []cssToken {
	for len(tokens) > 0 && tokens[0].Type == css.WhitespaceToken {
		tokens = tokens[1:]
	}
	for len(tokens) > 0 && tokens[len(tokens)-1].Type == css.WhitespaceToken {
		tokens = tokens[:len(tokens)-1]
	}
	return tokens
}

// cssUnescape returns the value of an identifier or a function name as written: escapes are replaced by the code points they denote.
func cssUnescape(text string) string {
	if !strings.Contains(text, `\`) {
		return text
	}
	var b strings.Builder
	for i := 0; i < len(text); {
		if text[i] != '\\' {
			b.WriteByte(text[i])
			i++
			continue
		}
		i++
		if i == len(text) {
			b.WriteRune(utf8.RuneError)
			break
		}
		j := i
		for j < len(text) && j-i < 6 && isHexDigit(text[j]) {
			j++
		}
		if j == i {
			r, size := utf8.DecodeRuneInString(text[i:])
			b.WriteRune(r)
			i += size
			continue
		}
		value, _ := strconv.ParseUint(text[i:j], 16, 32)
		i = j
		// A single whitespace after the hex digits belongs to the escape, with "\r\n" counting as one.
		if i < len(text) {
			switch text[i] {
			case '\r':
				i++
				if i < len(text) && text[i] == '\n' {
					i++
				}
			case ' ', '\t', '\n', '\f':
				i++
			}
		}
		if value == 0 || (value >= 0xD800 && value <= 0xDFFF) || value > utf8.MaxRune {
			b.WriteRune(utf8.RuneError)
		} else {
			b.WriteRune(rune(value))
		}
	}
	return b.String()
}

func isHexDigit(c byte) bool {
	return ('0' <= c && c <= '9') || ('a' <= c && c <= 'f') || ('A' <= c && c <= 'F')
}

// cssValueValid reports whether a declaration value is syntactically valid for any property, and whether it contains a substitution function
// (like var()), which makes the value valid for the property without checking it against the property grammar. A syntactically valid value is not
// empty, contains no bad strings or bad URLs, no "!", no closing token which closes nothing, no "{}" block at depth 0, and no ";" outside of an if()
// function, and its substitution functions are well formed. A function or a simple block which is not closed at the end of the value is valid.
func cssValueValid(value []cssToken) (bool, bool) {
	if len(value) == 0 {
		return false, false
	}
	type frame struct {
		Closer css.TokenType
		// Function is the lowercased name of a substitution function, or "" for other functions and simple blocks.
		Function string
		// Arguments are the tokens directly inside the function.
		Arguments []cssToken
	}
	var frames []frame
	pending := false
	for _, token := range value {
		if len(frames) > 0 && token.Type == frames[len(frames)-1].Closer {
			closed := frames[len(frames)-1]
			frames = frames[:len(frames)-1]
			if !cssSubstitutionValid(closed.Function, closed.Arguments) {
				return false, false
			}
			if len(frames) > 0 {
				frames[len(frames)-1].Arguments = append(frames[len(frames)-1].Arguments, token)
			}
			continue
		}
		switch token.Type { //nolint:exhaustive
		case css.BadStringToken, css.BadURLToken, css.RightParenthesisToken, css.RightBracketToken, css.RightBraceToken:
			return false, false
		case css.DelimToken:
			if token.Text == "!" {
				return false, false
			}
		case css.SemicolonToken:
			if len(frames) == 0 || frames[len(frames)-1].Function != "if" {
				return false, false
			}
		case css.LeftBraceToken:
			if len(frames) == 0 {
				return false, false
			}
		}
		if len(frames) > 0 {
			frames[len(frames)-1].Arguments = append(frames[len(frames)-1].Arguments, token)
		}
		if closer := cssCloser(token.Type); closer != css.ErrorToken {
			function := ""
			if token.Type == css.FunctionToken {
				function = cssSubstitutionFunction(token.Text)
				if function != "" {
					pending = true
				}
			}
			frames = append(frames, frame{Closer: closer, Function: function, Arguments: nil})
		}
	}
	for _, unclosed := range frames {
		if !cssSubstitutionValid(unclosed.Function, unclosed.Arguments) {
			return false, false
		}
	}
	return true, pending
}

// cssSubstitutionFunction returns the lowercased name of the substitution function the given function token starts: "var", "env", "attr", "if", or a
// custom function name starting with "--". It returns "" for other functions.
func cssSubstitutionFunction(text string) string {
	name := cssUnescape(strings.TrimSuffix(text, "("))
	if strings.HasPrefix(name, "--") {
		return name
	}
	name = asciiLower(name)
	switch name {
	case "var", "env", "attr", "if":
		return name
	default:
		return ""
	}
}

// cssSubstitutionValid reports whether the arguments of a substitution function are well formed, as far as browsers check them when parsing a
// declaration: var() starts with a custom property name followed by nothing or by a ",", env() and attr() start with an identifier, if() contains a ":",
// and a custom function name is longer than "--". It returns true for other functions and simple blocks, given as "".
func cssSubstitutionValid(function string, arguments []cssToken) bool {
	arguments = cssTrimWhitespace(arguments)
	switch {
	case function == "":
		return true
	case strings.HasPrefix(function, "--"):
		return len(function) > len("--")
	case function == "if":
		for _, argument := range arguments {
			if argument.Type == css.ColonToken {
				return true
			}
		}
		return false
	case len(arguments) == 0 || (arguments[0].Type != css.IdentToken && arguments[0].Type != css.CustomPropertyNameToken):
		return false
	case function == "var":
		name := cssUnescape(arguments[0].Text)
		if !strings.HasPrefix(name, "--") || len(name) == len("--") {
			return false
		}
		rest := cssTrimWhitespace(arguments[1:])
		return len(rest) == 0 || rest[0].Type == css.CommaToken
	default:
		return true
	}
}

// cssKeywords returns the identifiers of a value with escapes decoded and ASCII-lowercased. It returns false when the value contains anything other than
// identifiers and whitespace.
func cssKeywords(value []cssToken) ([]string, bool) {
	var keywords []string
	for _, token := range value {
		switch token.Type { //nolint:exhaustive
		case css.WhitespaceToken:
		case css.IdentToken:
			keywords = append(keywords, asciiLower(cssUnescape(token.Text)))
		default:
			return nil, false
		}
	}
	return keywords, true
}

// cssWideKeyword reports whether the given lowercased keyword is a CSS-wide keyword, valid as the whole value of any property.
func cssWideKeyword(keyword string) bool {
	switch keyword {
	case "inherit", "initial", "unset", "revert", "revert-layer":
		return true
	default:
		return false
	}
}

// cssValueText returns the text of a value as the style rules match it: whitespace and comments between tokens become a single space, which is dropped
// next to ",", "/", ":", "!", and "=".
func cssValueText(value []cssToken) string {
	separator := func(token cssToken) bool {
		return len(token.Text) == 1 && strings.ContainsAny(token.Text, ",/:!=")
	}
	var b strings.Builder
	var last cssToken
	space := false
	for i, token := range value {
		// A gap between two tokens is a comment, which separates tokens like whitespace does.
		if token.Type == css.WhitespaceToken || (i > 0 && token.Start > value[i-1].End) {
			space = true
			if token.Type == css.WhitespaceToken {
				continue
			}
		}
		if space && b.Len() > 0 && !separator(last) && !separator(token) {
			b.WriteByte(' ')
		}
		b.WriteString(token.Text)
		last = token
		space = false
	}
	return b.String()
}

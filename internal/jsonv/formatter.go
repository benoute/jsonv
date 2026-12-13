package jsonv

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

// --- Constants ---

const maxDepth = 512

// --- Types ---

// Result holds the formatted HTML output and whether the input was valid JSON.
type Result struct {
	HTML string
	OK   bool
}

// ParseError describes a JSON syntax error at a 1-indexed line and rune column.
type ParseError struct {
	Message string
	Line    int
	Column  int
}

func (e *ParseError) Error() string {
	return e.Message + " (line " + strconv.Itoa(e.Line) + ", column " + strconv.Itoa(e.Column) + ")"
}

type containerKind uint8

const (
	kindObject containerKind = iota
	kindArray
)

type containerFrame struct {
	kind  containerKind
	path  string
	index int
}

type parser struct {
	src  string
	pos  int
	line int
	col  int
	out  strings.Builder
}

// --- Exports ---

// FormatBody parses JSON (or NDJSON / JSON Lines, with optional UTF-8 BOM or
// XSSI prefix) and returns an HTML fragment (<div id="json">...</div>).
// On syntax errors it returns an error banner with the raw text and highlighted line/column.
func FormatBody(input string) Result {
	p := parser{
		src:  input,
		line: 1,
		col:  1,
	}

	// Strip optional leading UTF-8 BOM.
	if strings.HasPrefix(p.src, "\xEF\xBB\xBF") {
		p.pos = 3
	}

	p.skipWS()
	xssiPrefix := p.consumeXSSIPrefix()
	p.skipWS()

	startPos, startLine, startCol := p.pos, p.line, p.col
	hasRecordSep := p.pos < len(p.src) && p.src[p.pos] == 0x1e
	if hasRecordSep {
		return formatNDJSON(input, startPos, startLine, startCol, xssiPrefix)
	}

	if p.pos >= len(p.src) {
		err := &ParseError{Message: "unexpected end of JSON input", Line: p.line, Column: p.col}
		return Result{HTML: formatErrorBody(input, err), OK: false}
	}

	// Pre-size output buffer to reduce reallocations on large payloads.
	p.out.Grow(len(input)*2 + 128)
	if xssiPrefix != "" {
		writeNoticeBanner(&p.out, xssiPrefix, 0)
	}
	p.out.WriteString(`<div id="json">`)

	if err := p.parseValue("$", 0); err != nil {
		return Result{HTML: formatErrorBody(input, err), OK: false}
	}

	newlineSeen := p.skipWSDetectNewline()
	if p.pos < len(p.src) {
		if newlineSeen {
			return formatNDJSON(input, startPos, startLine, startCol, xssiPrefix)
		}
		err := &ParseError{Message: "unexpected trailing character", Line: p.line, Column: p.col}
		return Result{HTML: formatErrorBody(input, err), OK: false}
	}

	p.out.WriteString(`</div>`)
	return Result{HTML: p.out.String(), OK: true}
}

func formatNDJSON(input string, startPos, startLine, startCol int, xssiPrefix string) Result {
	p := parser{
		src:  input,
		pos:  startPos,
		line: startLine,
		col:  startCol,
	}

	var body strings.Builder
	body.Grow(len(input)*2 + 128)
	body.WriteString(`<div id="json"><span class="collapser" role="button" aria-expanded="true" tabindex="0"></span>[<ul class="array collapsible" data-ndjson="true">`)

	count := 0
	for p.pos < len(p.src) {
		if p.src[p.pos] == 0x1e {
			p.pos++
			p.col++
			p.skipWS()
			if p.pos >= len(p.src) {
				break
			}
		}

		if count > 0 {
			body.WriteString(`,</li>`)
		}
		path := "$[" + strconv.Itoa(count) + "]"
		body.WriteString(`<li data-path="`)
		writeHTMLEscaped(&body, path)
		body.WriteString(`">`)
		writeIndent(&body, 1)

		p.out.Reset()
		if err := p.parseValue(path, 1); err != nil {
			return Result{HTML: formatErrorBody(input, err), OK: false}
		}
		body.WriteString(p.out.String())
		count++

		newlineSeen := p.skipWSDetectNewline()
		if p.pos < len(p.src) && !newlineSeen && p.src[p.pos] != 0x1e {
			err := &ParseError{Message: "unexpected trailing character", Line: p.line, Column: p.col}
			return Result{HTML: formatErrorBody(input, err), OK: false}
		}
	}

	if count == 0 {
		err := &ParseError{Message: "unexpected end of JSON input", Line: p.line, Column: p.col}
		return Result{HTML: formatErrorBody(input, err), OK: false}
	}

	body.WriteString(`</li></ul>]</div>`)

	var out strings.Builder
	out.Grow(body.Len() + 128)
	writeNoticeBanner(&out, xssiPrefix, count)
	out.WriteString(body.String())
	return Result{HTML: out.String(), OK: true}
}

func writeNoticeBanner(b *strings.Builder, xssiPrefix string, ndjsonCount int) {
	if xssiPrefix == "" && ndjsonCount == 0 {
		return
	}
	b.WriteString(`<div class="jsonv-notice">`)
	if ndjsonCount > 0 {
		b.WriteString(`NDJSON · `)
		b.WriteString(strconv.Itoa(ndjsonCount))
		if ndjsonCount == 1 {
			b.WriteString(` record`)
		} else {
			b.WriteString(` records`)
		}
	}
	if xssiPrefix != "" {
		if ndjsonCount > 0 {
			b.WriteString(` · `)
		}
		b.WriteString(`Stripped XSSI prefix <code>`)
		writeHTMLEscaped(b, xssiPrefix)
		b.WriteString(`</code>`)
	}
	b.WriteString(`</div>`)
}

// FormatDocument wraps FormatBody in a full HTML5 document referencing cssURL.
func FormatDocument(input, title, cssURL string) Result {
	res := FormatBody(input)
	if !res.OK {
		title += " - Error"
	}

	var doc strings.Builder
	doc.Grow(len(res.HTML) + len(title) + len(cssURL) + 256)
	doc.WriteString("<!DOCTYPE html>\n<html><head><title>")
	writeHTMLEscaped(&doc, title)
	doc.WriteString("</title>\n<meta charset=\"utf-8\">\n<meta name=\"color-scheme\" content=\"light dark\">\n")
	if cssURL != "" {
		doc.WriteString(`<link rel="stylesheet" type="text/css" href="`)
		writeHTMLEscaped(&doc, cssURL)
		doc.WriteString("\">\n")
	}
	doc.WriteString("</head><body>\n")
	doc.WriteString(res.HTML)
	doc.WriteString("\n</body></html>")

	return Result{HTML: doc.String(), OK: res.OK}
}

// --- Parser ---

func (p *parser) skipWS() {
	p.skipWSDetectNewline()
}

func (p *parser) skipWSDetectNewline() bool {
	newline := false
	for p.pos < len(p.src) {
		switch p.src[p.pos] {
		case ' ', '\t':
			p.pos++
			p.col++
		case '\n':
			p.pos++
			p.line++
			p.col = 1
			newline = true
		case '\r':
			p.pos++
			if p.pos < len(p.src) && p.src[p.pos] == '\n' {
				p.pos++
			}
			p.line++
			p.col = 1
			newline = true
		default:
			return newline
		}
	}
	return newline
}

// consumeXSSIPrefix strips common JSON hijacking prefixes (")]}'", "while(1);",
// "for(;;);") when followed by more input, keeping line/column positions accurate.
func (p *parser) consumeXSSIPrefix() string {
	rest := p.src[p.pos:]
	prefixes := [...]string{
		")]}',",
		")]}'",
		"while(1);",
		"while (1);",
		"for(;;);",
		"for (;;);",
	}
	for _, pref := range prefixes {
		if strings.HasPrefix(rest, pref) && len(rest) > len(pref) {
			p.pos += len(pref)
			p.col += len(pref)
			return pref
		}
	}
	return ""
}

func (p *parser) parseValue(rootPath string, baseDepth int) *ParseError {
	// Iterative container stack keeps WASM call stack usage O(1) even at deep nesting.
	stack := make([]containerFrame, 0, 16)
	curPath := rootPath

	for {
		if p.pos >= len(p.src) {
			return &ParseError{Message: "unexpected end of JSON input", Line: p.line, Column: p.col}
		}

		switch p.src[p.pos] {
		case '{':
			if len(stack)+baseDepth >= maxDepth {
				return &ParseError{Message: "maximum nesting depth exceeded", Line: p.line, Column: p.col}
			}
			p.pos++
			p.col++
			p.skipWS()

			if p.pos < len(p.src) && p.src[p.pos] == '}' {
				p.pos++
				p.col++
				p.out.WriteString("{ }")
			} else {
				p.out.WriteString(`<span class="collapser" role="button" aria-expanded="true" tabindex="0"></span>{<ul class="obj collapsible">`)
				stack = append(stack, containerFrame{kind: kindObject, path: curPath})
				subPath, err := p.parseObjectEntry(curPath, len(stack)+baseDepth)
				if err != nil {
					return err
				}
				curPath = subPath
				continue
			}

		case '[':
			if len(stack)+baseDepth >= maxDepth {
				return &ParseError{Message: "maximum nesting depth exceeded", Line: p.line, Column: p.col}
			}
			p.pos++
			p.col++
			p.skipWS()

			if p.pos < len(p.src) && p.src[p.pos] == ']' {
				p.pos++
				p.col++
				p.out.WriteString("[ ]")
			} else {
				p.out.WriteString(`<span class="collapser" role="button" aria-expanded="true" tabindex="0"></span>[<ul class="array collapsible">`)
				stack = append(stack, containerFrame{kind: kindArray, path: curPath, index: 0})
				curPath = curPath + "[0]"
				p.out.WriteString(`<li data-path="`)
				writeHTMLEscaped(&p.out, curPath)
				p.out.WriteString(`">`)
				writeIndent(&p.out, len(stack)+baseDepth)
				continue
			}

		case '"':
			s, err := p.parseString()
			if err != nil {
				return err
			}
			writeStringValue(&p.out, s)

		case 't':
			if err := p.parseLiteral("true", `<span class="bool">true</span>`); err != nil {
				return err
			}

		case 'f':
			if err := p.parseLiteral("false", `<span class="bool">false</span>`); err != nil {
				return err
			}

		case 'n':
			if err := p.parseLiteral("null", `<span class="null">null</span>`); err != nil {
				return err
			}

		case '-', '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
			if err := p.parseNumber(); err != nil {
				return err
			}

		default:
			return &ParseError{Message: "unexpected character", Line: p.line, Column: p.col}
		}

		// Close completed containers or advance to the next sibling entry.
		for {
			if len(stack) == 0 {
				return nil
			}
			p.skipWS()

			top := &stack[len(stack)-1]
			if top.kind == kindObject {
				if p.pos >= len(p.src) {
					return &ParseError{Message: "expected ',' or '}' in object", Line: p.line, Column: p.col}
				}
				switch p.src[p.pos] {
				case ',':
					p.pos++
					p.col++
					p.skipWS()
					p.out.WriteString(`,</li>`)
					subPath, err := p.parseObjectEntry(top.path, len(stack)+baseDepth)
					if err != nil {
						return err
					}
					curPath = subPath
				case '}':
					p.pos++
					p.col++
					stack = stack[:len(stack)-1]
					p.out.WriteString(`</li></ul>`)
					writeIndent(&p.out, len(stack)+baseDepth)
					p.out.WriteByte('}')
					continue
				default:
					return &ParseError{Message: "expected ',' or '}' in object", Line: p.line, Column: p.col}
				}
				break
			}

			// Array frame.
			if p.pos >= len(p.src) {
				return &ParseError{Message: "expected ',' or ']' in array", Line: p.line, Column: p.col}
			}
			switch p.src[p.pos] {
			case ',':
				p.pos++
				p.col++
				p.skipWS()
				p.out.WriteString(`,</li>`)
				top.index++
				curPath = top.path + "[" + strconv.Itoa(top.index) + "]"
				p.out.WriteString(`<li data-path="`)
				writeHTMLEscaped(&p.out, curPath)
				p.out.WriteString(`">`)
				writeIndent(&p.out, len(stack)+baseDepth)
			case ']':
				p.pos++
				p.col++
				stack = stack[:len(stack)-1]
				p.out.WriteString(`</li></ul>`)
				writeIndent(&p.out, len(stack)+baseDepth)
				p.out.WriteByte(']')
				continue
			default:
				return &ParseError{Message: "expected ',' or ']' in array", Line: p.line, Column: p.col}
			}
			break
		}
	}
}

func (p *parser) parseObjectEntry(parentPath string, depth int) (string, *ParseError) {
	if p.pos >= len(p.src) {
		return "", &ParseError{Message: "unexpected end of object", Line: p.line, Column: p.col}
	}
	if p.src[p.pos] != '"' {
		return "", &ParseError{Message: "expected property name string", Line: p.line, Column: p.col}
	}

	key, err := p.parseString()
	if err != nil {
		return "", err
	}

	p.skipWS()
	if p.pos >= len(p.src) || p.src[p.pos] != ':' {
		return "", &ParseError{Message: "expected ':' after property name", Line: p.line, Column: p.col}
	}
	p.pos++
	p.col++
	p.skipWS()

	// Build JSONPath tooltip/data-path and decide bare vs quoted styling.
	bare := isBareProp(key)
	var subPath string
	if isPathIdentifier(key) {
		subPath = parentPath + "." + key
	} else {
		subPath = parentPath + "[" + jsonQuote(key) + "]"
	}

	p.out.WriteString(`<li data-path="`)
	writeHTMLEscaped(&p.out, subPath)
	p.out.WriteString(`">`)
	writeIndent(&p.out, depth)
	if bare {
		p.out.WriteString(`<span class="prop" title="`)
	} else {
		p.out.WriteString(`<span class="prop quoted" title="`)
	}
	writeHTMLEscaped(&p.out, subPath)
	p.out.WriteString(`"><span class="q">&quot;</span>`)
	writeJSONHTMLEscaped(&p.out, key)
	p.out.WriteString(`<span class="q">&quot;</span></span>: `)

	return subPath, nil
}

func (p *parser) parseLiteral(lit, html string) *ParseError {
	if !strings.HasPrefix(p.src[p.pos:], lit) {
		return &ParseError{Message: "invalid literal", Line: p.line, Column: p.col}
	}
	p.pos += len(lit)
	p.col += len(lit)
	p.out.WriteString(html)
	return nil
}

func (p *parser) parseNumber() *ParseError {
	start := p.pos

	if p.src[p.pos] == '-' {
		p.pos++
		p.col++
		if p.pos >= len(p.src) {
			return &ParseError{Message: "invalid number", Line: p.line, Column: p.col}
		}
	}

	// Integer part: single '0' or [1-9][0-9]*.
	if p.src[p.pos] == '0' {
		p.pos++
		p.col++
	} else if p.src[p.pos] >= '1' && p.src[p.pos] <= '9' {
		for p.pos < len(p.src) && p.src[p.pos] >= '0' && p.src[p.pos] <= '9' {
			p.pos++
			p.col++
		}
	} else {
		return &ParseError{Message: "invalid number", Line: p.line, Column: p.col}
	}

	// Optional fractional part: '.' followed by one or more digits.
	if p.pos < len(p.src) && p.src[p.pos] == '.' {
		p.pos++
		p.col++
		if p.pos >= len(p.src) || p.src[p.pos] < '0' || p.src[p.pos] > '9' {
			return &ParseError{Message: "invalid number fraction", Line: p.line, Column: p.col}
		}
		for p.pos < len(p.src) && p.src[p.pos] >= '0' && p.src[p.pos] <= '9' {
			p.pos++
			p.col++
		}
	}

	// Optional exponent part: [eE][+-]?[0-9]+.
	if p.pos < len(p.src) && (p.src[p.pos] == 'e' || p.src[p.pos] == 'E') {
		p.pos++
		p.col++
		if p.pos < len(p.src) && (p.src[p.pos] == '+' || p.src[p.pos] == '-') {
			p.pos++
			p.col++
		}
		if p.pos >= len(p.src) || p.src[p.pos] < '0' || p.src[p.pos] > '9' {
			return &ParseError{Message: "invalid number exponent", Line: p.line, Column: p.col}
		}
		for p.pos < len(p.src) && p.src[p.pos] >= '0' && p.src[p.pos] <= '9' {
			p.pos++
			p.col++
		}
	}

	p.out.WriteString(`<span class="num">`)
	p.out.WriteString(p.src[start:p.pos])
	p.out.WriteString(`</span>`)
	return nil
}

func (p *parser) parseString() (string, *ParseError) {
	// Consume opening '"'.
	p.pos++
	p.col++

	// Fast path: scan for strings with no escapes or control characters.
	plainStart := p.pos
	for p.pos < len(p.src) {
		b := p.src[p.pos]
		if b == '"' {
			s := p.src[plainStart:p.pos]
			p.pos++
			p.col++
			return s, nil
		}
		if b == '\\' {
			break
		}
		if b < 0x20 {
			return "", &ParseError{Message: "unescaped control character in string", Line: p.line, Column: p.col}
		}
		if b < utf8.RuneSelf {
			p.pos++
			p.col++
		} else {
			_, size := utf8.DecodeRuneInString(p.src[p.pos:])
			p.pos += size
			p.col++
		}
	}

	if p.pos >= len(p.src) {
		return "", &ParseError{Message: "unterminated string", Line: p.line, Column: p.col}
	}

	var buf strings.Builder
	buf.WriteString(p.src[plainStart:p.pos])

	for p.pos < len(p.src) {
		b := p.src[p.pos]
		if b == '"' {
			p.pos++
			p.col++
			return buf.String(), nil
		}
		if b < 0x20 {
			return "", &ParseError{Message: "unescaped control character in string", Line: p.line, Column: p.col}
		}
		if b == '\\' {
			p.pos++
			p.col++
			if p.pos >= len(p.src) {
				return "", &ParseError{Message: "unterminated escape sequence", Line: p.line, Column: p.col}
			}
			esc := p.src[p.pos]
			switch esc {
			case '"', '\\', '/':
				buf.WriteByte(esc)
				p.pos++
				p.col++
			case 'b':
				buf.WriteByte('\b')
				p.pos++
				p.col++
			case 'f':
				buf.WriteByte('\f')
				p.pos++
				p.col++
			case 'n':
				buf.WriteByte('\n')
				p.pos++
				p.col++
			case 'r':
				buf.WriteByte('\r')
				p.pos++
				p.col++
			case 't':
				buf.WriteByte('\t')
				p.pos++
				p.col++
			case 'u':
				p.pos++
				p.col++
				r1, err := p.parseHex4()
				if err != nil {
					return "", err
				}
				if utf16.IsSurrogate(r1) {
					// Decode surrogate pair if followed by \uXXXX.
					if p.pos+6 <= len(p.src) && p.src[p.pos] == '\\' && p.src[p.pos+1] == 'u' {
						savedPos, savedCol := p.pos, p.col
						p.pos += 2
						p.col += 2
						r2, err2 := p.parseHex4()
						if err2 == nil {
							if combined := utf16.DecodeRune(r1, r2); combined != unicode.ReplacementChar {
								buf.WriteRune(combined)
								continue
							}
						}
						p.pos, p.col = savedPos, savedCol
					}
					buf.WriteRune(unicode.ReplacementChar)
				} else {
					buf.WriteRune(r1)
				}
			default:
				return "", &ParseError{Message: "invalid escape sequence", Line: p.line, Column: p.col}
			}
			continue
		}
		if b < utf8.RuneSelf {
			buf.WriteByte(b)
			p.pos++
			p.col++
		} else {
			r, size := utf8.DecodeRuneInString(p.src[p.pos:])
			buf.WriteRune(r)
			p.pos += size
			p.col++
		}
	}

	return "", &ParseError{Message: "unterminated string", Line: p.line, Column: p.col}
}

func (p *parser) parseHex4() (rune, *ParseError) {
	if p.pos+4 > len(p.src) {
		return 0, &ParseError{Message: "incomplete unicode escape", Line: p.line, Column: p.col}
	}

	var val rune
	for range 4 {
		c := p.src[p.pos]
		val <<= 4
		switch {
		case c >= '0' && c <= '9':
			val |= rune(c - '0')
		case c >= 'a' && c <= 'f':
			val |= rune(c - 'a' + 10)
		case c >= 'A' && c <= 'F':
			val |= rune(c - 'A' + 10)
		default:
			return 0, &ParseError{Message: "invalid hex digit in unicode escape", Line: p.line, Column: p.col}
		}
		p.pos++
		p.col++
	}
	return val, nil
}

// --- Formatting Helpers ---

func writeIndent(b *strings.Builder, depth int) {
	b.WriteString(`<span class="spacer">`)
	for range depth {
		b.WriteString(`&nbsp;&nbsp;`)
	}
	b.WriteString(`</span>`)
}

func writeStringValue(b *strings.Builder, s string) {
	if isLinkURL(s) {
		b.WriteString(`<a href="`)
		writeHTMLEscaped(b, s)
		b.WriteString(`" rel="noopener noreferrer"><span class="q">&quot;</span>`)
		writeJSONHTMLEscaped(b, s)
		b.WriteString(`<span class="q">&quot;</span></a>`)
		return
	}

	b.WriteString(`<span class="string">&quot;`)
	writeJSONHTMLEscaped(b, s)
	b.WriteString(`&quot;</span>`)
}

func isLinkURL(s string) bool {
	var rest string
	switch {
	case len(s) > 7 && strings.EqualFold(s[:7], "http://"):
		rest = s[7:]
	case len(s) > 8 && strings.EqualFold(s[:8], "https://"):
		rest = s[8:]
	case len(s) > 7 && strings.EqualFold(s[:7], "file://"):
		rest = s[7:]
	default:
		return false
	}

	if len(rest) == 0 {
		return false
	}

	for _, r := range rest {
		if r < 0x20 || r == 0x7f || unicode.IsSpace(r) {
			return false
		}
	}
	return true
}

func isBareProp(prop string) bool {
	if len(prop) == 0 {
		return false
	}

	// All ASCII digits.
	allDigits := true
	for i := range len(prop) {
		if prop[i] < '0' || prop[i] > '9' {
			allDigits = false
			break
		}
	}
	if allDigits {
		return true
	}

	// ASCII identifier: [A-Za-z_$][A-Za-z0-9_$]*
	c0 := prop[0]
	if !((c0 >= 'A' && c0 <= 'Z') || (c0 >= 'a' && c0 <= 'z') || c0 == '_' || c0 == '$') {
		return false
	}
	for i := 1; i < len(prop); i++ {
		c := prop[i]
		if !((c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '_' || c == '$') {
			return false
		}
	}
	return true
}

// isPathIdentifier reports whether key is safe for dot notation in JSONPath, jq, and JS.
func isPathIdentifier(key string) bool {
	if len(key) == 0 {
		return false
	}
	c0 := key[0]
	if !((c0 >= 'A' && c0 <= 'Z') || (c0 >= 'a' && c0 <= 'z') || c0 == '_') {
		return false
	}
	for i := 1; i < len(key); i++ {
		c := key[i]
		if !((c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '_') {
			return false
		}
	}
	return true
}

func jsonQuote(s string) string {
	var b strings.Builder
	b.Grow(len(s) + 2)
	b.WriteByte('"')
	writeJSONEscaped(&b, s)
	b.WriteByte('"')
	return b.String()
}

func writeJSONEscaped(b *strings.Builder, s string) {
	const hex = "0123456789abcdef"
	for i := 0; i < len(s); {
		c := s[i]
		if c < utf8.RuneSelf {
			switch c {
			case '"':
				b.WriteString(`\"`)
			case '\\':
				b.WriteString(`\\`)
			case '\b':
				b.WriteString(`\b`)
			case '\f':
				b.WriteString(`\f`)
			case '\n':
				b.WriteString(`\n`)
			case '\r':
				b.WriteString(`\r`)
			case '\t':
				b.WriteString(`\t`)
			default:
				if c < 0x20 {
					b.WriteString(`\u00`)
					b.WriteByte(hex[c>>4])
					b.WriteByte(hex[c&0x0f])
				} else {
					b.WriteByte(c)
				}
			}
			i++
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		b.WriteRune(r)
		i += size
	}
}

func writeJSONHTMLEscaped(b *strings.Builder, s string) {
	const hex = "0123456789abcdef"
	for i := 0; i < len(s); {
		c := s[i]
		if c < utf8.RuneSelf {
			switch c {
			case '"':
				b.WriteString(`\&quot;`)
			case '\\':
				b.WriteString(`\\`)
			case '&':
				b.WriteString(`&amp;`)
			case '\'':
				b.WriteString(`&apos;`)
			case '<':
				b.WriteString(`&lt;`)
			case '>':
				b.WriteString(`&gt;`)
			case '\b':
				b.WriteString(`\b`)
			case '\f':
				b.WriteString(`\f`)
			case '\n':
				b.WriteString(`\n`)
			case '\r':
				b.WriteString(`\r`)
			case '\t':
				b.WriteString(`\t`)
			default:
				if c < 0x20 {
					b.WriteString(`\u00`)
					b.WriteByte(hex[c>>4])
					b.WriteByte(hex[c&0x0f])
				} else {
					b.WriteByte(c)
				}
			}
			i++
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		b.WriteRune(r)
		i += size
	}
}

func writeHTMLEscaped(b *strings.Builder, s string) {
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '&':
			b.WriteString(`&amp;`)
		case '"':
			b.WriteString(`&quot;`)
		case '\'':
			b.WriteString(`&apos;`)
		case '<':
			b.WriteString(`&lt;`)
		case '>':
			b.WriteString(`&gt;`)
		default:
			b.WriteByte(s[i])
		}
	}
}

func formatErrorBody(raw string, parseErr *ParseError) string {
	// Replace NUL bytes so browser rendering never truncates the error display.
	safeRaw := strings.ReplaceAll(raw, "\x00", "\uFFFD")

	var b strings.Builder
	b.Grow(len(safeRaw) + 256)
	b.WriteString(`<div id="error">Error parsing JSON<div class="errormessage">`)
	writeHTMLEscaped(&b, parseErr.Error())
	b.WriteString(`</div></div><div id="json">`)

	// Walk input line by line (supporting \r\n, \n, \r) and highlight the error line/column.
	lineNum := 1
	i := 0
	highlighted := false

	for i < len(safeRaw) {
		lineStart := i
		for i < len(safeRaw) && safeRaw[i] != '\n' && safeRaw[i] != '\r' {
			i++
		}
		lineBody := safeRaw[lineStart:i]

		lineEnd := i
		if i < len(safeRaw) {
			if safeRaw[i] == '\r' && i+1 < len(safeRaw) && safeRaw[i+1] == '\n' {
				i += 2
			} else {
				i++
			}
		}
		newline := safeRaw[lineEnd:i]

		if lineNum == parseErr.Line {
			highlighted = true
			writeHighlightedLine(&b, lineBody, parseErr.Column)
			b.WriteString(newline)
		} else {
			writeHTMLEscaped(&b, lineBody)
			b.WriteString(newline)
		}
		lineNum++
	}

	if !highlighted && parseErr.Line >= lineNum {
		b.WriteString(`<span class="errorline"><span class="errorcolumn">&nbsp;</span></span>`)
	}

	b.WriteString(`</div>`)
	return b.String()
}

func writeHighlightedLine(b *strings.Builder, line string, targetCol int) {
	b.WriteString(`<span class="errorline">`)
	col := 1
	marked := false

	for i := 0; i < len(line); {
		_, size := utf8.DecodeRuneInString(line[i:])
		if col == targetCol {
			b.WriteString(`<span class="errorcolumn">`)
			writeHTMLEscaped(b, line[i:i+size])
			b.WriteString(`</span>`)
			marked = true
		} else {
			writeHTMLEscaped(b, line[i:i+size])
		}
		i += size
		col++
	}

	if !marked {
		b.WriteString(`<span class="errorcolumn">&nbsp;</span>`)
	}
	b.WriteString(`</span>`)
}

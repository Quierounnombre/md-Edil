package parse

import "strings"

// spans extracts code spans and links from a text node, left to right.
// Links inside code spans are not links.
func spans(text string) []Span {
	found := []Span{}
	rest := text
	for rest != EMPTY {
		span, next, isSpan := nextSpan(rest)
		if isSpan {
			found = append(found, span)
		}
		rest = next
	}
	return found
}

func nextSpan(text string) (Span, string, bool) {
	code := strings.Index(text, CODE_MARK)
	link := strings.Index(text, LINK_OPEN)
	if code < 0 && link < 0 {
		return Span{}, EMPTY, false
	}
	if link < 0 || (code >= 0 && code < link) {
		return codeSpan(text[code:])
	}
	return linkSpan(text[link:])
}

// codeSpan reads a span that starts at text[0]. An unclosed span ends the scan.
func codeSpan(text string) (Span, string, bool) {
	start := len(CODE_MARK)
	end := strings.Index(text[start:], CODE_MARK)
	if end < 0 {
		return Span{}, EMPTY, false
	}
	stop := start + end
	return Span{Kind: SPAN_CODE, Text: text[start:stop]}, text[stop+start:], true
}

// linkSpan reads [label](target) at text[0]. Anything else skips the bracket.
func linkSpan(text string) (Span, string, bool) {
	skip := text[len(LINK_OPEN):]
	mid := strings.Index(text, LINK_LABEL_END)
	if mid < 0 || !strings.HasPrefix(text[mid:], LINK_MID) {
		return Span{}, skip, false
	}
	end := strings.Index(text[mid:], LINK_CLOSE)
	if end < 0 {
		return Span{}, skip, false
	}
	label := text[len(LINK_OPEN):mid]
	target := text[mid+len(LINK_MID) : mid+end]
	return Span{Kind: SPAN_LINK, Text: label, Target: target}, text[mid+end+len(LINK_CLOSE):], true
}

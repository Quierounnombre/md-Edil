package parse

import (
	"strings"
	"unicode"
)

// Parse splits markdown source into block nodes. It is line-based and covers
// only what the rules need: headings, fences, bullets, paragraphs, and the
// code spans and links inside text.
func Parse(src []byte) []Node {
	state := parser{}
	lines := strings.Split(string(src), LINE_BREAK)
	for index, raw := range lines {
		state.feed(raw, index+FIRST_LINE)
	}
	state.flush()
	return state.nodes
}

// Sections groups nodes into leaf sections. Nodes before the first heading
// form a section with a zero Heading.
func Sections(nodes []Node) []Section {
	result := []Section{}
	current := Section{}
	for _, node := range nodes {
		if node.Kind != KIND_HEADING {
			current.Nodes = append(current.Nodes, node)
			continue
		}
		result = appendSection(result, current)
		current = Section{Heading: node}
	}
	return appendSection(result, current)
}

func appendSection(result []Section, section Section) []Section {
	if section.Heading.Level < 1 && len(section.Nodes) < 1 {
		return result
	}
	return append(result, section)
}

func (p *parser) feed(raw string, line int) {
	trimmed := strings.TrimSpace(raw)
	if p.fence != EMPTY {
		p.feedFence(raw, trimmed)
		return
	}
	marker := fenceMarker(trimmed)
	if marker != EMPTY {
		p.flush()
		p.fence = marker
		p.current = &Node{Kind: KIND_FENCE, Line: line}
		return
	}
	if trimmed == EMPTY {
		p.flush()
		return
	}
	p.feedText(trimmed, line)
}

func (p *parser) feedFence(raw string, trimmed string) {
	if strings.HasPrefix(trimmed, p.fence) {
		p.flush()
		return
	}
	if p.current.Text != EMPTY {
		p.current.Text += LINE_BREAK
	}
	p.current.Text += raw
}

func (p *parser) feedText(trimmed string, line int) {
	level := headingLevel(trimmed)
	if level > 0 {
		p.flush()
		text := strings.TrimSpace(trimmed[level:])
		p.current = &Node{Kind: KIND_HEADING, Line: line, Level: level, Text: text}
		p.flush()
		return
	}
	item, isBullet := bulletText(trimmed)
	if isBullet {
		p.flush()
		p.current = &Node{Kind: KIND_BULLET, Line: line, Text: item}
		return
	}
	if p.current != nil {
		p.current.Text += SPACE + trimmed
		return
	}
	p.current = &Node{Kind: KIND_PARAGRAPH, Line: line, Text: trimmed}
}

func (p *parser) flush() {
	if p.current == nil {
		return
	}
	if p.current.Kind != KIND_FENCE {
		p.current.Spans = spans(p.current.Text)
	}
	p.nodes = append(p.nodes, *p.current)
	p.current = nil
	p.fence = EMPTY
}

func fenceMarker(trimmed string) string {
	if strings.HasPrefix(trimmed, FENCE_BACKTICK) {
		return FENCE_BACKTICK
	}
	if strings.HasPrefix(trimmed, FENCE_TILDE) {
		return FENCE_TILDE
	}
	return EMPTY
}

func headingLevel(trimmed string) int {
	level := 0
	for level < len(trimmed) && trimmed[level] == HEADING_MARK {
		level++
	}
	if level > MAX_HEADING_LEVEL {
		return 0
	}
	rest := trimmed[level:]
	if rest != EMPTY && !strings.HasPrefix(rest, SPACE) {
		return 0
	}
	return level
}

func bulletText(trimmed string) (string, bool) {
	marks := []string{BULLET_DASH, BULLET_STAR, BULLET_PLUS}
	for _, mark := range marks {
		if strings.HasPrefix(trimmed, mark) {
			return strings.TrimPrefix(trimmed, mark), true
		}
	}
	dot := strings.Index(trimmed, ORDERED_MARK)
	if dot < 1 || !allDigits(trimmed[:dot]) {
		return EMPTY, false
	}
	return trimmed[dot+len(ORDERED_MARK):], true
}

func allDigits(text string) bool {
	for _, char := range text {
		if !unicode.IsDigit(char) {
			return false
		}
	}
	return true
}

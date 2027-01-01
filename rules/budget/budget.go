package budget

import (
	"fmt"
	"path/filepath"
	"unicode"

	"mdedil/rules"
	"mdedil/rules/kit/parse"
	"mdedil/rules/kit/report"
)

// budgetFile reports every section over SECTION_CHARS and the file if its
// total is over its limit. The total is the sum of its sections.
func budgetFile(path string, nodes []parse.Node) []report.Finding {
	findings := []report.Finding{}
	totalSize := 0
	for _, section := range parse.Sections(nodes) {
		size := sectionSize(section)
		totalSize += size
		if size > SECTION_CHARS {
			findings = append(findings, sectionFinding(path, section, size))
		}
	}
	limit := fileLimit(path)
	if totalSize > limit {
		findings = append(findings, report.Finding{
			Path:    path,
			Line:    FILE_LINE,
			Rule:    RULE_NAME,
			Message: fmt.Sprintf("file is %d chars, max %d", totalSize, limit),
		})
	}
	return findings
}

// sectionSize counts the heading and every node under it.
func sectionSize(section parse.Section) int {
	size := weight(section.Heading.Text)
	for _, node := range section.Nodes {
		size += weight(node.Text)
	}
	return size
}

// sectionFinding places the preamble, which has no heading, on line 1.
func sectionFinding(path string, section parse.Section, size int) report.Finding {
	line := section.Heading.Line
	name := section.Heading.Text
	if section.Heading.Level < 1 {
		line = FILE_LINE
		name = PREAMBLE_NAME
	}
	return report.Finding{
		Path:    path,
		Line:    line,
		Rule:    RULE_NAME,
		Message: fmt.Sprintf("section %q is %d chars, max %d", name, size, SECTION_CHARS),
	}
}

// fileLimit gives the README its tighter limit.
func fileLimit(path string) int {
	if filepath.Base(path) == rules.README_FILE {
		return README_CHARS
	}
	return FILE_CHARS
}

// weight counts non-whitespace runes.
func weight(text string) int {
	count := 0
	for _, char := range text {
		if !unicode.IsSpace(char) {
			count++
		}
	}
	return count
}

package parse

import (
	"reflect"
	"testing"
)

func TestParse(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want []Node
	}{
		{
			name: "heading levels",
			src:  "# One\n###### Six",
			want: []Node{
				{Kind: KIND_HEADING, Line: 1, Level: 1, Text: "One", Spans: []Span{}},
				{Kind: KIND_HEADING, Line: 2, Level: 6, Text: "Six", Spans: []Span{}},
			},
		},
		{
			name: "not headings",
			src:  "#nospace\n\n####### seven",
			want: []Node{
				{Kind: KIND_PARAGRAPH, Line: 1, Text: "#nospace", Spans: []Span{}},
				{Kind: KIND_PARAGRAPH, Line: 3, Text: "####### seven", Spans: []Span{}},
			},
		},
		{
			name: "fence hides markdown",
			src:  "```go\n# not a heading\n- not a bullet\n```\nafter",
			want: []Node{
				{Kind: KIND_FENCE, Line: 1, Text: "# not a heading\n- not a bullet"},
				{Kind: KIND_PARAGRAPH, Line: 5, Text: "after", Spans: []Span{}},
			},
		},
		{
			name: "tilde fence ignores backticks",
			src:  "~~~\n```\n~~~",
			want: []Node{
				{Kind: KIND_FENCE, Line: 1, Text: "```"},
			},
		},
		{
			name: "unclosed fence runs to end",
			src:  "```\na\n# b",
			want: []Node{
				{Kind: KIND_FENCE, Line: 1, Text: "a\n# b"},
			},
		},
		{
			name: "bullets",
			src:  "- dash\n* star\n+ plus\n12. ordered",
			want: []Node{
				{Kind: KIND_BULLET, Line: 1, Text: "dash", Spans: []Span{}},
				{Kind: KIND_BULLET, Line: 2, Text: "star", Spans: []Span{}},
				{Kind: KIND_BULLET, Line: 3, Text: "plus", Spans: []Span{}},
				{Kind: KIND_BULLET, Line: 4, Text: "ordered", Spans: []Span{}},
			},
		},
		{
			name: "continuation lines join",
			src:  "first\nsecond\n\n- item\n  more",
			want: []Node{
				{Kind: KIND_PARAGRAPH, Line: 1, Text: "first second", Spans: []Span{}},
				{Kind: KIND_BULLET, Line: 4, Text: "item more", Spans: []Span{}},
			},
		},
		{
			name: "not ordered",
			src:  "v1. not a list",
			want: []Node{
				{Kind: KIND_PARAGRAPH, Line: 1, Text: "v1. not a list", Spans: []Span{}},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Parse([]byte(tc.src))
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got  %+v\nwant %+v", got, tc.want)
			}
		})
	}
}

func TestSpans(t *testing.T) {
	cases := []struct {
		name string
		text string
		want []Span
	}{
		{"code", "run `make test` now", []Span{{Kind: SPAN_CODE, Text: "make test"}}},
		{"link", "see [docs](docs/a.md#x)", []Span{{Kind: SPAN_LINK, Text: "docs", Target: "docs/a.md#x"}}},
		{"image", "![logo](img/logo.png)", []Span{{Kind: SPAN_LINK, Text: "logo", Target: "img/logo.png"}}},
		{"link in code is code", "`[a](b)`", []Span{{Kind: SPAN_CODE, Text: "[a](b)"}}},
		{"bare bracket then link", "[a] and [b](c)", []Span{{Kind: SPAN_LINK, Text: "b", Target: "c"}}},
		{"unclosed code", "a `b", []Span{}},
		{"mixed order", "[a](b) `c`", []Span{{Kind: SPAN_LINK, Text: "a", Target: "b"}, {Kind: SPAN_CODE, Text: "c"}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := spans(tc.text)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got  %+v\nwant %+v", got, tc.want)
			}
		})
	}
}

func TestSections(t *testing.T) {
	nodes := Parse([]byte("intro\n# A\ntext\n## B\nmore\n# C"))
	got := Sections(nodes)
	levels := []int{0, 1, 2, 1}
	sizes := []int{1, 1, 1, 0}
	if len(got) != len(levels) {
		t.Fatalf("got %d sections, want %d", len(got), len(levels))
	}
	for index, section := range got {
		if section.Heading.Level != levels[index] || len(section.Nodes) != sizes[index] {
			t.Errorf("section %d: level %d nodes %d", index, section.Heading.Level, len(section.Nodes))
		}
	}
}

func TestSectionsNoPreamble(t *testing.T) {
	got := Sections(Parse([]byte("# Only")))
	if len(got) != 1 {
		t.Fatalf("got %d sections, want 1", len(got))
	}
}

package parse

// Kind is the block type of a Node.
type Kind int

// SpanKind is the type of an inline Span.
type SpanKind int

// Span is an inline element found inside a text node.
type Span struct {
	Kind   SpanKind
	Text   string
	Target string
}

// Node is one markdown block. Line is 1-based; Level is set for headings only.
type Node struct {
	Kind  Kind
	Line  int
	Level int
	Text  string
	Spans []Span
}

// Section is a heading and the nodes up to the next heading of any level.
type Section struct {
	Heading Node
	Nodes   []Node
}

type parser struct {
	nodes   []Node
	current *Node
	fence   string
}

package parse

const (
	KIND_HEADING Kind = iota
	KIND_FENCE
	KIND_BULLET
	KIND_PARAGRAPH
)

const (
	SPAN_CODE SpanKind = iota
	SPAN_LINK
)

const (
	EMPTY             = ""
	SPACE             = " "
	LINE_BREAK        = "\n"
	FIRST_LINE        = 1
	HEADING_MARK      = '#'
	MAX_HEADING_LEVEL = 6
	FENCE_BACKTICK    = "```"
	FENCE_TILDE       = "~~~"
	BULLET_DASH       = "- "
	BULLET_STAR       = "* "
	BULLET_PLUS       = "+ "
	ORDERED_MARK      = ". "
	CODE_MARK         = "`"
	LINK_OPEN         = "["
	LINK_LABEL_END    = "]"
	LINK_MID          = "]("
	LINK_CLOSE        = ")"
)

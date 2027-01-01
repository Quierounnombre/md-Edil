package budget

import (
	"strings"
	"testing"

	"mdedil/rules/kit/parse"
)

func TestWeight(t *testing.T) {
	cases := map[string]int{"": 0, "a b\tc\n": 3, "├──": 3, "é": 1}
	for text, want := range cases {
		if got := weight(text); got != want {
			t.Errorf("weight(%q) = %d, want %d", text, got, want)
		}
	}
}

func TestBudgetFile(t *testing.T) {
	long := strings.Repeat("x", SECTION_CHARS+1)
	src := long + "\n# Big\n" + long + "\n# Small\nok"
	got := budgetFile("docs/a.md", parse.Parse([]byte(src)))
	if len(got) != 2 || got[0].Line != FILE_LINE || got[1].Line != 2 {
		t.Fatalf("got %+v", got)
	}
	chunk := strings.Repeat("x", README_CHARS/3)
	got = budgetFile("README.md", parse.Parse([]byte("# A\n"+chunk+"\n# B\n"+chunk+"\n# C\n"+chunk)))
	if len(got) != 1 || !strings.Contains(got[0].Message, "max 3200") {
		t.Fatalf("readme: got %+v", got)
	}
}

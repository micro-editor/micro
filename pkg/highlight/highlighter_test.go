package highlight

import (
	"os"
	"strings"
	"testing"
)

func testHighlighter(t *testing.T, syntax string) *Highlighter {
	t.Helper()
	f, err := ParseFile([]byte(syntax))
	if err != nil {
		t.Fatalf("ParseFile: %v", err)
	}
	def, err := ParseDef(f, &Header{})
	if err != nil {
		t.Fatalf("ParseDef: %v", err)
	}
	return NewHighlighter(def)
}

// The rules inside a region must be applied no matter where on the line the
// region begins. The end match is located in the region's own slice of the
// line, so its index must not be compared against the region's absolute start
// offset: when the two happened to be equal, every rule inside the region was
// skipped and the contents were left with the region's own group.
const regionSyntax = `filetype: test

detect:
    filename: "\\.test$"

rules:
    - comment:
        start: "//"
        end: "$"
        rules:
            - todo: "TODO"
`

func TestRegionRulesAppliedAtAnyStartOffset(t *testing.T) {
	for prefix := 0; prefix < 24; prefix++ {
		line := strings.Repeat("x", prefix) + "// TODO"

		h := testHighlighter(t, regionSyntax)

		todo, ok := Groups["todo"]
		if !ok {
			t.Fatal("todo group not defined")
		}

		matches := h.HighlightString(line)

		g, ok2 := matches[0][prefix+3]
		if !ok2 || g != todo {
			t.Errorf("prefix %d: %q: todo inside the comment was not highlighted", prefix, line)
		}
	}
}

// The rules inside a region must be applied even if it contains a nested region.
const regionSyntax2 = `filetype: test

detect:
    filename: "\\.test$"

rules:
    - comment:
        start: "//"
        end: "$"
        rules:
            - todo: "TODO"
            - comment:
                start: "<"
                end: ">"
                rules:
                    - error: "FIXME"
`

func TestRegionRulesApplyWithNestedRegion(t *testing.T) {
	line := "xxx // TODO < FIXME > "

	h := testHighlighter(t, regionSyntax2)

	todo, ok := Groups["todo"]
	if !ok {
		t.Fatal("todo group not defined")
	}

	matches := h.HighlightString(line)

	g, ok2 := matches[0][7]
	if !ok2 || g != todo {
		t.Errorf("%q: todo inside the comment was not highlighted", line)
	}
}

func TestRegionSkipPreservesMultibyteOffsets(t *testing.T) {
	const syntax = `filetype: test
rules:
    - statement: '\bafter\b'
    - constant.string:
        start: '"'
        end: '"'
        skip: '\\.'
        rules: []
`

	for _, line := range []string{`"\a" after`, `"\"" after`, `"\π" after`, `"\界" after`} {
		h := testHighlighter(t, syntax)
		matches := h.HighlightString(line)

		closingQuote := CharacterCountInString(line[:strings.LastIndex(line, `"`)])
		if got, ok := matches[0][closingQuote+1]; !ok || got != 0 {
			t.Errorf("%q: expected a transition to the default group after the closing quote, got %v", line, got)
		}

		keyword := CharacterCountInString(line[:strings.Index(line, "after")])
		if got := matches[0][keyword]; got != Groups["statement"] {
			t.Errorf("%q: group at after = %v, want statement", line, got)
		}
	}
}

func TestIncludeHeaderNameNotHighlighted(t *testing.T) {
	for file, lines := range map[string][]string{
		"c.yaml":   {"#include <float.h>", "  #  include<float.h> // float"},
		"cpp.yaml": {"#include <new>", "  #  include<new> // new"},
	} {
		syntax, err := os.ReadFile("../../runtime/syntax/" + file)
		if err != nil {
			t.Fatal(err)
		}

		for _, line := range lines {
			h := testHighlighter(t, string(syntax))
			matches := h.HighlightString(line)

			if got := matches[0][0]; got != Groups["preproc"] {
				t.Errorf("%s: %q: group at directive = %v, want preproc", file, line, got)
			}
			if got, ok := matches[0][strings.Index(line, "<")+1]; !ok || got != Groups["default"] {
				t.Errorf("%s: %q: group at header name = %v, want default", file, line, got)
			}
		}
	}
}

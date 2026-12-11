package highlight

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"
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

type mockLineStates struct {
	sync.Mutex
	lines     [][]byte
	states    []State
	matches   []LineMatch
	onLine    func(lineN int)
	stateSets int
	matchSets int
}

func newMockLineStates(lines []string, onLine func(int)) *mockLineStates {
	data := make([][]byte, len(lines))
	for i, l := range lines {
		data[i] = []byte(l)
	}
	return &mockLineStates{
		lines:   data,
		states:  make([]State, len(lines)),
		matches: make([]LineMatch, len(lines)),
		onLine:  onLine,
	}
}

func (m *mockLineStates) LineBytes(n int) []byte {
	if m.onLine != nil {
		m.onLine(n)
	}
	return m.lines[n]
}

func (m *mockLineStates) LinesNum() int {
	return len(m.lines)
}

func (m *mockLineStates) State(lineN int) State {
	return m.states[lineN]
}

func (m *mockLineStates) SetState(lineN int, s State) {
	m.states[lineN] = s
	m.stateSets++
}

func (m *mockLineStates) SetMatch(lineN int, lm LineMatch) {
	m.matches[lineN] = lm
	m.matchSets++
}

func TestHighlightStatesContextCancellation(t *testing.T) {
	h := testHighlighter(t, regionSyntax)
	ctx, cancel := context.WithCancel(context.Background())

	lines := make([]string, 100)
	for i := range lines {
		lines[i] = "// TODO"
	}

	input := newMockLineStates(lines, func(n int) {
		if n == 5 {
			cancel()
		}
	})

	h.HighlightStatesContext(ctx, input)

	if input.stateSets != 5 {
		t.Fatalf("expected 5 states set before cancellation, got %d", input.stateSets)
	}
}

func TestHighlightMatchesContextCancellation(t *testing.T) {
	h := testHighlighter(t, regionSyntax)
	ctx, cancel := context.WithCancel(context.Background())

	lines := make([]string, 100)
	for i := range lines {
		lines[i] = "// TODO"
	}

	input := newMockLineStates(lines, func(n int) {
		if n == 5 {
			cancel()
		}
	})

	h.HighlightMatchesContext(ctx, input, 0, len(lines)-1)

	if input.matchSets != 5 {
		t.Fatalf("expected 5 matches set before cancellation, got %d", input.matchSets)
	}
}

func TestHighlightMatchesContextCancelsLongLine(t *testing.T) {
	const patternSyntax = `filetype: test

rules:
    - constant.number: "0x[0-9a-f]+"
    - symbol.operator: ","
`
	h := testHighlighter(t, patternSyntax)
	longLine := strings.Repeat("0x12, ", 40000)
	input := newMockLineStates([]string{longLine}, nil)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		h.HighlightMatchesContext(ctx, input, 0, 0)
	}()

	time.Sleep(10 * time.Millisecond)
	cancel()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("HighlightMatchesContext did not stop promptly after cancellation on a long line")
	}
}

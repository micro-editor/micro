package buffer

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCursorSelectWord(t *testing.T) {
	tests := []struct {
		name      string
		text      string
		start     Loc
		wantSel   [2]Loc
		wantLoc   Loc
		wantBytes string
	}{
		{
			name:      "word char moves cursor to selection end",
			text:      "aaaaa.dddddd",
			start:     Loc{2, 0},
			wantSel:   [2]Loc{{0, 0}, {5, 0}},
			wantLoc:   Loc{5, 0},
			wantBytes: "aaaaa",
		},
		{
			name:      "non-word char moves cursor to selection end",
			text:      "aaaaa.dddddd",
			start:     Loc{5, 0},
			wantSel:   [2]Loc{{5, 0}, {6, 0}},
			wantLoc:   Loc{6, 0},
			wantBytes: ".",
		},
		{
			name:      "non-word char at end of line",
			text:      "aaaaa.\nbbbbb",
			start:     Loc{5, 0},
			wantSel:   [2]Loc{{5, 0}, {6, 0}},
			wantLoc:   Loc{6, 0},
			wantBytes: ".",
		},
		{
			name:      "non-word char at end of last line",
			text:      "aaaaa.",
			start:     Loc{5, 0},
			wantSel:   [2]Loc{{5, 0}, {6, 0}},
			wantLoc:   Loc{6, 0},
			wantBytes: ".",
		},
		{
			name:      "cursor at EOL selects newline and moves to next line",
			text:      "aaaaa\nbbbbb",
			start:     Loc{5, 0},
			wantSel:   [2]Loc{{5, 0}, {0, 1}},
			wantLoc:   Loc{0, 1},
			wantBytes: "\n",
		},
		{
			name:      "cursor at EOF stays at EOF without selection",
			text:      "aaaaa",
			start:     Loc{5, 0},
			wantSel:   [2]Loc{{0, 0}, {0, 0}},
			wantLoc:   Loc{5, 0},
			wantBytes: "",
		},
		{
			name:      "multibyte non-word char",
			text:      "foo。bar",
			start:     Loc{3, 0},
			wantSel:   [2]Loc{{3, 0}, {4, 0}},
			wantLoc:   Loc{4, 0},
			wantBytes: "。",
		},
		{
			name:      "empty line leaves cursor unchanged",
			text:      "\nfoo",
			start:     Loc{0, 0},
			wantSel:   [2]Loc{{0, 0}, {0, 0}},
			wantLoc:   Loc{0, 0},
			wantBytes: "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			b := NewBufferFromString(tc.text, "", BTDefault)
			defer b.Close()

			c := b.GetActiveCursor()
			c.GotoLoc(tc.start)
			c.SelectWord()

			assert.Equal(t, tc.wantSel, c.CurSelection)
			assert.Equal(t, tc.wantSel, c.OrigSelection)
			assert.Equal(t, tc.wantLoc, c.Loc)
			assert.True(t, InBounds(c.Loc, b))
			assert.Equal(t, tc.wantBytes, string(c.GetSelection()))
		})
	}
}

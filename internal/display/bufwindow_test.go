package display

import (
	"testing"

	"github.com/micro-editor/micro/v2/internal/buffer"
	"github.com/micro-editor/micro/v2/internal/config"
	ulua "github.com/micro-editor/micro/v2/internal/lua"
	lua "github.com/yuin/gopher-lua"
)

func init() {
	ulua.L = lua.NewState()
	config.InitRuntimeFiles(false)
	config.InitGlobalSettings()
	config.GlobalSettings["backup"] = false
	config.GlobalSettings["fastdirty"] = true
}

func TestRelocateHorizontal(t *testing.T) {
	ascii := "0123456789abcdefghijklmnopqrstuvwxyz"
	wide := "一二三四五六七八九十"
	loc := func(x, y int) buffer.Loc {
		return buffer.Loc{X: x, Y: y}
	}

	tests := []struct {
		name      string
		text      string
		width     int
		startCol  int
		cursor    buffer.Loc
		selection [2]buffer.Loc
		want      int
	}{
		{
			name: "cursor right of the view",
			text: ascii, width: 10, startCol: 0,
			cursor: loc(15, 0),
			want:   6,
		},
		{
			name: "cursor left of the view",
			text: ascii, width: 10, startCol: 10,
			cursor: loc(2, 0),
			want:   2,
		},
		{
			name: "selection already in view",
			text: ascii, width: 10, startCol: 0,
			cursor:    loc(8, 0),
			selection: [2]buffer.Loc{loc(5, 0), loc(8, 0)},
			want:      0,
		},
		{
			name: "selection cut off on the left",
			text: ascii, width: 10, startCol: 5,
			cursor:    loc(8, 0),
			selection: [2]buffer.Loc{loc(0, 0), loc(8, 0)},
			want:      0,
		},
		{
			name: "selection cut off on the right",
			text: ascii, width: 10, startCol: 12,
			cursor:    loc(20, 0),
			selection: [2]buffer.Loc{loc(20, 0), loc(25, 0)},
			want:      15,
		},
		{
			name: "selection as wide as the view",
			text: ascii, width: 10, startCol: 15,
			cursor:    loc(20, 0),
			selection: [2]buffer.Loc{loc(20, 0), loc(30, 0)},
			want:      20,
		},
		{
			name: "reversed selection",
			text: ascii, width: 10, startCol: 12,
			cursor:    loc(20, 0),
			selection: [2]buffer.Loc{loc(25, 0), loc(20, 0)},
			want:      15,
		},
		{
			name: "too wide selection with the cursor at its start",
			text: ascii, width: 10, startCol: 0,
			cursor:    loc(20, 0),
			selection: [2]buffer.Loc{loc(20, 0), loc(35, 0)},
			want:      11,
		},
		{
			name: "too wide selection with the cursor at its end",
			text: ascii, width: 10, startCol: 0,
			cursor:    loc(30, 0),
			selection: [2]buffer.Loc{loc(15, 0), loc(30, 0)},
			want:      21,
		},
		{
			name: "multi-line selection is not taken into account",
			text: ascii + "\n" + ascii, width: 20, startCol: 0,
			cursor:    loc(10, 1),
			selection: [2]buffer.Loc{loc(25, 0), loc(10, 1)},
			want:      0,
		},
		{
			name: "selection on another line is not taken into account",
			text: ascii + "\n" + ascii, width: 10, startCol: 0,
			cursor:    loc(8, 1),
			selection: [2]buffer.Loc{loc(9, 0), loc(12, 0)},
			want:      0,
		},
		{
			name: "tabs",
			text: "\t\twidth", width: 10, startCol: 0,
			cursor:    loc(2, 0),
			selection: [2]buffer.Loc{loc(2, 0), loc(7, 0)},
			want:      3,
		},
		{
			name: "double-width runes",
			text: wide, width: 10, startCol: 0,
			cursor:    loc(4, 0),
			selection: [2]buffer.Loc{loc(4, 0), loc(7, 0)},
			want:      4,
		},
		{
			name: "rune wider than the view",
			text: wide, width: 1, startCol: 0,
			cursor: loc(1, 0),
			want:   2,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			b := buffer.NewBufferFromString(test.text, "", buffer.BTDefault)
			b.Settings["softwrap"] = false
			b.Settings["ruler"] = false
			b.Settings["diffgutter"] = false
			b.Settings["scrollbar"] = false
			// without a statusline updateDisplayInfo() needs a screen
			b.Settings["statusline"] = true

			w := NewBufWindow(0, 0, test.width, 5, b)
			w.updateDisplayInfo()
			w.StartCol = test.startCol

			c := b.GetActiveCursor()
			c.GotoLoc(test.cursor)
			c.CurSelection = test.selection

			moved := w.Relocate()

			if w.StartCol != test.want {
				t.Errorf("StartCol = %d, want %d", w.StartCol, test.want)
			}
			if wantMoved := test.want != test.startCol; moved != wantMoved {
				t.Errorf("Relocate() = %v, want %v", moved, wantMoved)
			}
		})
	}
}

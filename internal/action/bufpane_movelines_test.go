package action

import (
	"testing"

	"github.com/micro-editor/micro/v2/internal/buffer"
	"github.com/micro-editor/micro/v2/internal/config"
	ulua "github.com/micro-editor/micro/v2/internal/lua"
	"github.com/micro-editor/micro/v2/internal/screen"
	"github.com/micro-editor/tcell/v2"
	"github.com/stretchr/testify/assert"
	lua "github.com/yuin/gopher-lua"
)

// newMultiCursorPane returns a pane showing text with a cursor at the start
// of each of the given lines, in the given order.
func newMultiCursorPane(t *testing.T, text string, lines ...int) *BufPane {
	ulua.L = lua.NewState()
	config.InitRuntimeFiles(false)
	config.InitGlobalSettings()
	config.GlobalSettings["backup"] = false
	config.GlobalSettings["fastdirty"] = true
	config.ConfigDir = t.TempDir()

	s := tcell.NewSimulationScreen("")
	assert.NoError(t, s.Init())
	screen.Screen = s
	InitGlobals()
	InitBindings()

	b := buffer.NewBufferFromString(text, "", buffer.BTDefault)
	InitTabs([]*buffer.Buffer{b})
	h := MainTab().CurPane()
	h.Resize(80, 24)
	b.GetActiveCursor().GotoLoc(buffer.Loc{X: 0, Y: lines[0]})
	for _, y := range lines[1:] {
		b.AddCursor(buffer.NewCursor(b, buffer.Loc{X: 0, Y: y}))
	}
	return h
}

func cursorLines(h *BufPane) []string {
	var lines []string
	for _, c := range h.Buf.GetCursors() {
		lines = append(lines, string(h.Buf.LineBytes(c.Y)))
	}
	return lines
}

func TestMoveLinesMultiCursor(t *testing.T) {
	const text = "a\nb\nc\nd\ne"
	altUp := tcell.NewEventKey(tcell.KeyUp, 0, tcell.ModAlt, "")
	altDown := tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModAlt, "")

	tests := []struct {
		name    string
		lines   []int
		event   *tcell.EventKey
		text    string
		cursors []string
	}{
		{"down, cursors on adjacent lines", []int{1, 2}, altDown, "a\nd\nb\nc\ne", []string{"b", "c"}},
		{"down, adjacent lines, last cursor first", []int{2, 1}, altDown, "a\nd\nb\nc\ne", []string{"c", "b"}},
		{"down, three adjacent lines", []int{0, 1, 2}, altDown, "d\na\nb\nc\ne", []string{"a", "b", "c"}},
		{"down, apart", []int{0, 2}, altDown, "b\na\nd\nc\ne", []string{"a", "c"}},
		{"up, cursors on adjacent lines", []int{1, 2}, altUp, "b\nc\na\nd\ne", []string{"b", "c"}},
		{"up, adjacent lines, last cursor first", []int{2, 1}, altUp, "b\nc\na\nd\ne", []string{"c", "b"}},
		{"up, three adjacent lines", []int{3, 2, 1}, altUp, "b\nc\nd\na\ne", []string{"d", "c", "b"}},
		{"up, apart", []int{3, 1}, altUp, "b\na\nd\nc\ne", []string{"d", "b"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newMultiCursorPane(t, text, tt.lines...)

			h.HandleEvent(tt.event)

			assert.Equal(t, tt.text, string(h.Buf.Bytes()))
			assert.Equal(t, tt.cursors, cursorLines(h))
		})
	}
}

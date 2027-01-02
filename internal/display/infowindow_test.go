package display

import (
	"strings"
	"testing"

	"github.com/micro-editor/micro/v2/internal/buffer"
	"github.com/micro-editor/micro/v2/internal/config"
	"github.com/micro-editor/micro/v2/internal/info"
	ulua "github.com/micro-editor/micro/v2/internal/lua"
	"github.com/micro-editor/micro/v2/internal/screen"
	"github.com/micro-editor/tcell/v2"
	"github.com/stretchr/testify/assert"
	lua "github.com/yuin/gopher-lua"
)

func init() {
	ulua.L = lua.NewState()
	config.InitRuntimeFiles(false)
	config.InitGlobalSettings()
	config.GlobalSettings["fakecursor"] = false
	config.GlobalSettings["savehistory"] = false
}

func newTestInfoWindow(t *testing.T, width int) (*InfoWindow, tcell.SimulationScreen) {
	s, err := screen.InitSimScreen()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Fini)
	s.SetSize(width, 5)

	return NewInfoWindow(info.NewBuffer()), s
}

// row returns the text in a row of the screen without spaces at the end
func row(s tcell.SimulationScreen, y int) string {
	width, _ := s.Size()
	text := ""
	for x := 0; x < width; x++ {
		r, _, _, w := s.GetContent(x, y)
		text += string(r)
		if w == 2 {
			x++
		}
	}
	return strings.TrimRight(text, " ")
}

func TestInfoPrompt(t *testing.T) {
	iw, s := newTestInfoWindow(t, 20)

	iw.Prompt("파일: ", "abc", "Test", nil, func(string, bool) {})
	iw.Display()
	s.Show()

	assert.Equal(t, "파일: abc", row(s, iw.Y))
	x, _, _ := s.GetCursor()
	assert.Equal(t, 9, x)
	assert.Equal(t, buffer.Loc{X: 1, Y: 0}, iw.LocFromVisual(buffer.Loc{X: 7, Y: iw.Y}))
}

func TestInfoYNPrompt(t *testing.T) {
	iw, s := newTestInfoWindow(t, 20)

	iw.YNPrompt("한글.txt? (y,n)", func(bool, bool) {})
	iw.Display()
	s.Show()

	assert.Equal(t, "한글.txt? (y,n)", row(s, iw.Y))
	x, _, _ := s.GetCursor()
	assert.Equal(t, 15, x)
}

func TestInfoSuggestions(t *testing.T) {
	iw, s := newTestInfoWindow(t, 10)

	iw.Prompt("> ", "", "Test", nil, func(string, bool) {})
	iw.HasSuggestions = true
	iw.Suggestions = []string{"한글한글", "abc"}
	iw.CurSuggestion = 1
	iw.Display()
	s.Show()

	assert.Contains(t, row(s, iw.Y-1), "abc")
}

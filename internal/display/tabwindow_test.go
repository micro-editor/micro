package display

import (
	"testing"

	"github.com/micro-editor/micro/v2/internal/buffer"
	"github.com/stretchr/testify/assert"
)

func TestTabLocFromVisual(t *testing.T) {
	// The tab bar is displayed as " abc    한글    x "
	w := NewTabWindow(40, 0)
	w.Names = []string{"abc", "한글", "x"}

	for _, test := range []struct {
		x   int
		tab int
	}{
		{1, 0},  // a
		{3, 0},  // c
		{8, 1},  // 한
		{10, 1}, // 글
		{11, 1}, // right half of 글
		{16, 2}, // x
		{30, -1},
	} {
		assert.Equal(t, test.tab, w.LocFromVisual(buffer.Loc{X: test.x, Y: 0}), "click at column %d", test.x)
	}
}

func TestTabSetActive(t *testing.T) {
	w := NewTabWindow(12, 0)
	w.Names = []string{"한글", "한글", "한글"}

	// " 한글    한글    한글 " is 22 columns wide, and the last tab ends with it
	assert.Equal(t, 22, w.TotalSize())
	w.SetActive(2)
	assert.Equal(t, 10, w.hscroll)
	w.SetActive(0)
	assert.Equal(t, 0, w.hscroll)
}

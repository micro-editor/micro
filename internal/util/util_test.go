package util

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStringWidth(t *testing.T) {
	bytes := []byte("\tPot să \tmănânc sticlă și ea nu mă rănește.")

	n := StringWidth(bytes, 23, 4)
	assert.Equal(t, 26, n)
}

func TestSliceVisualEnd(t *testing.T) {
	s := []byte("\thello")
	slc, n, _ := SliceVisualEnd(s, 2, 4)
	assert.Equal(t, []byte("\thello"), slc)
	assert.Equal(t, 2, n)

	slc, n, _ = SliceVisualEnd(s, 1, 4)
	assert.Equal(t, []byte("\thello"), slc)
	assert.Equal(t, 1, n)

	slc, n, _ = SliceVisualEnd(s, 4, 4)
	assert.Equal(t, []byte("hello"), slc)
	assert.Equal(t, 0, n)

	slc, n, _ = SliceVisualEnd(s, 5, 4)
	assert.Equal(t, []byte("ello"), slc)
	assert.Equal(t, 0, n)
}

func TestStringWidthASCIIAndCombiningMarks(t *testing.T) {
	line := []byte("a\tb\u0301\u0302界!")
	for n, want := range []int{0, 1, 4, 5, 7, 8, 8} {
		if got := StringWidth(line, n, 4); got != want {
			t.Errorf("StringWidth(%q, %d, 4) = %d, want %d", line, n, got, want)
		}
	}
}

func BenchmarkStringWidthLine(b *testing.B) {
	for _, tc := range []struct{ name, line string }{
		{"ASCII", "\t\tvisualx := util.StringWidth(w.Buf.LineBytes(loc.Y), loc.X, tabsize)"},
		{"Mixed", "\tconst msg = \"こんにちは世界\" // Cafe\u0301"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			line := []byte(tc.line)
			for i := 0; i < b.N; i++ {
				StringWidth(line, len(line), 4)
			}
		})
	}
}

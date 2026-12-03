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

func TestTextExtentSingleLine(t *testing.T) {
	chars, newlines := TextExtent([]byte("hello"))
	assert.Equal(t, 5, chars)
	assert.Equal(t, 0, newlines)
}

func TestTextExtentMultiLine(t *testing.T) {
	chars, newlines := TextExtent([]byte("hello\n\nwörld"))
	assert.Equal(t, 5, chars)
	assert.Equal(t, 2, newlines)
}

func TestTextExtentTrailingNewline(t *testing.T) {
	chars, newlines := TextExtent([]byte("hello\n"))
	assert.Equal(t, 0, chars)
	assert.Equal(t, 1, newlines)
}

func TestTextExtentEmpty(t *testing.T) {
	chars, newlines := TextExtent([]byte{})
	assert.Equal(t, 0, chars)
	assert.Equal(t, 0, newlines)
}

func TestTextExtentCRLF(t *testing.T) {
	chars, newlines := TextExtent([]byte("ab\r\ncd"))
	assert.Equal(t, 2, chars)
	assert.Equal(t, 1, newlines)
}

func TestTextExtentCombiningMark(t *testing.T) {
	chars, newlines := TextExtent([]byte("e\u0301x"))
	assert.Equal(t, 2, chars)
	assert.Equal(t, 0, newlines)
}

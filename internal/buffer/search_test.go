package buffer

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFindNextWord(t *testing.T) {
	const notFound = -1

	for _, test := range []struct {
		text string
		word string
		from int
		down bool
		x    int
	}{
		{"foo foobar _foo foo", "foo", 3, true, 16},
		{"foo foobar _foo foo", "foo", 16, false, 0},
		{"가나 가나다 나가나 가나", "가나", 2, true, 11},
		{"가나 가나다 나가나 가나", "가나", 11, false, 0},
		// wraps around
		{"가나 가나다 나가나 가나", "가나", 13, true, 0},
		{"가나 가나다 나가나 가나", "가나", 0, false, 11},
		// only in other words
		{"가나다 나가나", "가나", 0, true, notFound},
		{"가나다 나가나", "가나", 7, false, notFound},
		// not a word
		{"(가나)(다)", "(", 1, true, 4},
		{"", "가나", 0, true, notFound},
	} {
		b := NewBufferFromString(test.text, "", BTDefault)
		match, found, err := b.FindNextWord(test.word, b.Start(), b.End(), Loc{X: test.from, Y: 0}, test.down)
		assert.NoError(t, err)
		if test.x == notFound {
			assert.False(t, found, "%q in %q", test.word, test.text)
			continue
		}
		assert.True(t, found, "%q in %q", test.word, test.text)
		end := Loc{X: test.x + len([]rune(test.word)), Y: 0}
		assert.Equal(t, [2]Loc{{X: test.x, Y: 0}, end}, match, "%q in %q", test.word, test.text)
		b.Close()
	}
}

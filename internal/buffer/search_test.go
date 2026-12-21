package buffer

import (
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestReplaceRegexCaptureGroupsNeedContext(t *testing.T) {
	b := NewBufferFromString("fooBar\nbazQux", "", BTDefault)

	n, _ := b.ReplaceRegex(b.Start(), b.End(), regexp.MustCompile(`(?m)\B([A-Z])`), []byte("_$1"), true)

	assert.Equal(t, 2, n)
	assert.Equal(t, "foo_Bar\nbaz_Qux", string(b.Bytes()))
}

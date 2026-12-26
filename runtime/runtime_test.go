package config

import (
	"strings"
	"testing"

	"github.com/micro-editor/micro/v2/pkg/highlight"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAssetDir(t *testing.T) {
	t.Parallel()
	// Test AssetDir
	entries, err := AssetDir("syntax")
	assert.NoError(t, err)
	assert.Contains(t, entries, "go.yaml")
	assert.True(t, len(entries) > 5)
}

func TestDeckshSyntax(t *testing.T) {
	data, err := Asset("syntax/decksh.yaml")
	require.NoError(t, err)
	header, err := highlight.MakeHeaderYaml(data)
	require.NoError(t, err)
	assert.True(t, header.MatchFileName("slides.dsh"))
	assert.False(t, header.MatchFileName("slides.sh"))
	assert.False(t, header.MatchFileName("slides.dsh.bak"))

	file, err := highlight.ParseFile(data)
	require.NoError(t, err)
	def, err := highlight.ParseDef(file, header)
	require.NoError(t, err)
	line := `ctext "https://example.org" 12.5 50 4 // caption`
	lines := highlight.NewHighlighter(def).HighlightString("# slide\n" + line)
	assert.Equal(t, "comment", lines[0][0].String())
	matches := lines[1]
	assert.Equal(t, "statement", matches[0].String())
	assert.Equal(t, "constant.string", matches[strings.IndexByte(line, '"')].String())
	assert.Equal(t, "constant.number", matches[strings.Index(line, "12.5")].String())
	assert.Equal(t, "comment", matches[strings.Index(line, "// caption")].String())
}

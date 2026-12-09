package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOverwriteSettingsRemovesDeletedOptions(t *testing.T) {
	oldConfigDir, oldGlobal, oldParsed := ConfigDir, GlobalSettings, parsedSettings
	defer func() {
		ConfigDir, GlobalSettings, parsedSettings = oldConfigDir, oldGlobal, oldParsed
	}()

	ConfigDir = t.TempDir()
	filename := filepath.Join(ConfigDir, "settings.json")
	input := `{
    "foobar": 3,
    "ruler": false,
    "ft:go": {"tabsize": 8},
    "glob:*.txt": {"softwrap": true}
}`
	assert.NoError(t, os.WriteFile(filename, []byte(input), 0644))

	assert.NoError(t, ReadSettings())
	assert.NoError(t, InitGlobalSettings())

	// what `micro -clean` does with unused options
	delete(GlobalSettings, "foobar")
	assert.NoError(t, OverwriteSettings(filename))

	data, err := os.ReadFile(filename)
	assert.NoError(t, err)
	var written map[string]any
	assert.NoError(t, json.Unmarshal(data, &written))

	assert.Equal(t, map[string]any{
		"ruler":      false,
		"ft:go":      map[string]any{"tabsize": float64(8)},
		"glob:*.txt": map[string]any{"softwrap": true},
	}, written)
}

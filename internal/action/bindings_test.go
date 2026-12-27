package action

import (
	"testing"

	"github.com/micro-editor/micro/v2/internal/config"
)

func TestUnbindKeyRestoresEquivalentDefault(t *testing.T) {
	oldDir, oldBindings, oldTree := config.ConfigDir, config.Bindings["buffer"], BufBindings
	t.Cleanup(func() {
		config.ConfigDir, config.Bindings["buffer"], BufBindings = oldDir, oldBindings, oldTree
	})
	config.ConfigDir = t.TempDir()
	config.Bindings["buffer"] = make(map[string]string)
	BufBindings = NewKeyTree()

	for _, tc := range []struct{ original, alias string }{
		{"Ctrl-d", "Ctrl-D"},
		{"ShiftLeft", "Shift-Left"},
	} {
		key, err := findEvent(tc.original)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := TryBindKey(tc.original, "FindNext", true, true); err != nil {
			t.Fatal(err)
		}
		if err := UnbindKey(tc.alias); err != nil {
			t.Fatal(err)
		}
		if got, want := config.Bindings["buffer"][key.Name()], DefaultBindings("buffer")[tc.original]; got != want {
			t.Errorf("unbind %s: got %q, want %q", tc.alias, got, want)
		}
	}
}

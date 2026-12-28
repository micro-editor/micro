package display

import (
	"testing"

	"github.com/micro-editor/micro/v2/internal/config"
	"github.com/micro-editor/tcell/v2"
)

func TestGetSelectionStyle(t *testing.T) {
	origStyle, origScheme := config.DefStyle, config.Colorscheme
	defer func() {
		config.DefStyle, config.Colorscheme = origStyle, origScheme
	}()

	tests := []struct {
		name      string
		selection string // no group if empty
		char      string
		want      string
	}{
		{"no group", "", "red", "reverse white,black"},
		{"background only", ",blue", "red", "red,blue"},
		{"background only, default text", ",blue", "white", "white,blue"},
		{"background only, attributes of the text", ",blue", "bold red", "bold red,blue"},
		{"background only, attributes of the group", "underline ,blue", "bold red", "bold underline red,blue"},
		{"text in the color of the selection", ",blue", "blue", "white,blue"},
		{"text with its own background", ",blue", "black,yellow", "white,blue"},
		{"reversed text", ",blue", "reverse red", "white,blue"},
		{"foreground and background", "black,cyan", "red", "black,cyan"},
		{"foreground only", "blue", "red", "blue,black"},
		{"foreground and default background", "yellow,black", "red", "yellow,black"},
		{"reversed colors", "reverse red,blue", "green", "reverse red,blue"},
		{"reversed background", "reverse ,blue", "green", "reverse white,blue"},
		{"attributes only", "reverse", "red", "reverse white,black"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			config.DefStyle = tcell.StyleDefault
			config.DefStyle = config.StringToStyle("white,black")
			config.Colorscheme = map[string]tcell.Style{}
			if test.selection != "" {
				config.Colorscheme["selection"] = config.StringToStyle(test.selection)
			}

			got := getSelectionStyle(config.StringToStyle(test.char))
			if want := config.StringToStyle(test.want); got != want {
				t.Errorf("getSelectionStyle(%q) = %v, want %v", test.char, got, want)
			}
		})
	}
}

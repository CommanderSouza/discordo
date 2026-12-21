package config

import (
	"reflect"
	"testing"

	"github.com/ayn2op/discordo/internal/palette"
	"github.com/gdamore/tcell/v3"
)

// tokyoNight is a palette in the format Noctalia writes for Luciole.
const tokyoNight = `[colors]
primary = "#7aa2f7"
secondary = "#bb9af7"
tertiary = "#9ece6a"
error = "#f7768e"
surface = "#1a1b26"
on_surface = "#c0caf5"
on_surface_variant = "#9aa5ce"
surface_container_low = "#1f2131"
surface_container = "#24283b"
surface_container_high = "#2a2f47"
surface_container_highest = "#343a55"
outline_variant = "#3b4261"
`

// themeStyles returns every style of theme by its TOML path.
func themeStyles(theme ThemeConfig) map[string]tcell.Style {
	styles := map[string]tcell.Style{}
	var walk func(path string, v reflect.Value)
	walk = func(path string, v reflect.Value) {
		if v.Type() == reflect.TypeFor[Style]() {
			styles[path] = v.Interface().(Style).Style
			return
		}
		if v.Kind() != reflect.Struct {
			return
		}
		for i := range v.NumField() {
			field := v.Type().Field(i)
			if field.Anonymous {
				walk(path, v.Field(i))
			} else {
				walk(path+"."+field.Tag.Get("toml"), v.Field(i))
			}
		}
	}
	walk("theme", reflect.ValueOf(theme))
	return styles
}

// TestPaletteThemeUsesOnlyThePalette checks that every surface the palette theme paints is a 24-bit color of the
// palette: none is left to the terminal's ANSI colors or is a plain grey.
func TestPaletteThemeUsesOnlyThePalette(t *testing.T) {
	p, err := palette.Parse([]byte(tokyoNight))
	if err != nil {
		t.Fatal(err)
	}

	styles := themeStyles(paletteTheme(p))
	if len(styles) < 50 {
		t.Fatalf("found only %d styles", len(styles))
	}
	backgrounds := 0
	for path, style := range styles {
		if bg := style.GetBackground(); bg != tcell.ColorDefault {
			backgrounds++
			if !bg.IsRGB() {
				t.Errorf("%s: background %v is a terminal color, not one of the palette", path, bg)
			} else if r, g, b := bg.RGB(); r == g && g == b {
				t.Errorf("%s: background %s is grey", path, bg.CSS())
			}
		}
		// Idle has no Material role, so it keeps the terminal's yellow.
		if fg := style.GetForeground(); fg != tcell.ColorDefault && !fg.IsRGB() && path != "theme.guilds_tree.idle_style" && path != "theme.members_tree.idle_style" {
			t.Errorf("%s: foreground %v is a terminal color, not one of the palette", path, fg)
		}
	}
	if backgrounds < 10 {
		t.Fatalf("only %d styles have a background", backgrounds)
	}

	for _, test := range []struct {
		name string
		got  tcell.Color
		want uint32
	}{
		{"rail", styles["theme.guilds_tree.rail_style"].GetBackground(), p.SurfaceContainerLow},
		{"composer", styles["theme.composer.normal_style"].GetBackground(), p.SurfaceContainer},
		{"selected message", styles["theme.messages_list.selected_message_style"].GetBackground(), p.SurfaceContainerHigh},
		{"embed", styles["theme.messages_list.embeds.style"].GetBackground(), p.SurfaceContainerLow},
		{"cursor", styles["theme.guilds_tree.selected_style"].GetBackground(), p.SurfaceContainerHighest},
	} {
		if test.got != palette.Color(test.want) {
			t.Errorf("%s: background %s, want #%06x", test.name, test.got.CSS(), test.want)
		}
	}
}

// Package palette reads the colors Noctalia generates for Luciole, so Discordo follows the desktop's palette while it runs.
//
// Noctalia's Luciole template writes $XDG_CONFIG_HOME/luciole/colors.toml with a [colors] table of Material roles
// (surface, on_surface, primary, surface_container and so on) in the mode the desktop is in. The same file is read by
// the other Noctalia terminal apps, so they share one look. A palette file is optional: without one Discordo draws
// with the terminal's ANSI colors.
package palette

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
	"github.com/gdamore/tcell/v3"
)

// EnvPath names the environment variable that points to a palette file other than Noctalia's.
const EnvPath = "DISCORDO_PALETTE"

// Palette is a set of Material color roles, each a 0xRRGGBB value.
type Palette struct {
	Surface                 uint32
	OnSurface               uint32
	OnSurfaceVariant        uint32
	SurfaceContainerLow     uint32
	SurfaceContainer        uint32
	SurfaceContainerHigh    uint32
	SurfaceContainerHighest uint32
	OutlineVariant          uint32

	Primary            uint32
	OnPrimary          uint32
	PrimaryContainer   uint32
	OnPrimaryContainer uint32

	Secondary            uint32
	SecondaryContainer   uint32
	OnSecondaryContainer uint32

	Tertiary            uint32
	TertiaryContainer   uint32
	OnTertiaryContainer uint32

	Error            uint32
	OnError          uint32
	ErrorContainer   uint32
	OnErrorContainer uint32
}

// Color returns rgb as a true color.
func Color(rgb uint32) tcell.Color {
	return tcell.NewHexColor(int32(rgb & 0xFFFFFF))
}

// Mix returns a with t of b over it, t from 0 to 1.
func Mix(a, b uint32, t float64) uint32 {
	t = min(max(t, 0), 1)
	channel := func(shift uint) uint32 {
		x, y := float64(a>>shift&0xFF), float64(b>>shift&0xFF)
		return uint32(x+(y-x)*t+0.5) << shift
	}
	return channel(16) | channel(8) | channel(0)
}

// SetTerminal returns the escape sequences that make the terminal's default background, text and cursor those of p, so
// every cell Discordo leaves unpainted matches the surfaces it paints (a translucent or differently colored terminal
// background would otherwise show next to them), or that restore the terminal's own colors if p is nil.
func SetTerminal(p *Palette) string {
	if p == nil {
		return "\x1b]110\x1b\\\x1b]111\x1b\\\x1b]112\x1b\\"
	}
	return fmt.Sprintf("\x1b]10;#%06x\x1b\\\x1b]11;#%06x\x1b\\\x1b]12;#%06x\x1b\\", p.OnSurface, p.Surface, p.Primary)
}

// trueColorTerms are the terminals that draw 24-bit color whether or not COLORTERM says so. Kitty only sets COLORTERM
// for what it starts itself, so the desktop session, started by the launcher and run in dtach, goes without it.
var trueColorTerms = []string{"xterm-kitty", "xterm-ghostty", "foot", "foot-extra", "alacritty", "wezterm", "contour", "rio"}

// EnableTrueColor sets COLORTERM to truecolor if it is unset and TERM names a terminal that draws 24-bit color, before
// the screen is made. Without it tcell rounds every color to the nearest of the 256 of xterm, which turns the dark
// surfaces of the palette into plain greys. NO_COLOR and TCELL_TRUECOLOR=disable still win, as tcell reads them after.
func EnableTrueColor() {
	if os.Getenv("COLORTERM") == "" && slices.Contains(trueColorTerms, os.Getenv("TERM")) {
		_ = os.Setenv("COLORTERM", "truecolor")
	}
}

// Path returns the palette file to follow: the one named by DISCORDO_PALETTE, or Noctalia's Luciole palette.
func Path() string {
	if path := os.Getenv(EnvPath); path != "" {
		return path
	}

	config := os.Getenv("XDG_CONFIG_HOME")
	if config == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		config = filepath.Join(home, ".config")
	}
	return filepath.Join(config, "luciole", "colors.toml")
}

// ErrIncomplete is returned for a palette without the surface and on_surface roles, which the others are derived from.
var ErrIncomplete = errors.New("palette has no surface or on_surface color")

// Parse reads the [colors] table of a Luciole palette file. Roles it lacks are derived from those it has.
func Parse(data []byte) (*Palette, error) {
	var file struct {
		Colors map[string]string `toml:"colors"`
	}
	if _, err := toml.Decode(string(data), &file); err != nil {
		return nil, err
	}

	colors := make(map[string]uint32, len(file.Colors))
	for role, value := range file.Colors {
		rgb, err := parseHex(value)
		if err != nil {
			return nil, fmt.Errorf("color %s: %w", role, err)
		}
		colors[role] = rgb
	}

	surface, okSurface := colors["surface"]
	onSurface, okOnSurface := colors["on_surface"]
	if !okSurface || !okOnSurface {
		return nil, ErrIncomplete
	}

	get := func(role string, fallback uint32) uint32 {
		if rgb, ok := colors[role]; ok {
			return rgb
		}
		return fallback
	}

	p := &Palette{Surface: surface, OnSurface: onSurface}
	p.SurfaceContainer = get("surface_container", Mix(surface, onSurface, 0.08))
	p.SurfaceContainerLow = get("surface_container_low", Mix(surface, p.SurfaceContainer, 0.5))
	p.SurfaceContainerHigh = get("surface_container_high", Mix(p.SurfaceContainer, onSurface, 0.06))
	p.SurfaceContainerHighest = get("surface_container_highest", Mix(p.SurfaceContainer, onSurface, 0.12))
	p.OnSurfaceVariant = get("on_surface_variant", Mix(surface, onSurface, 0.7))
	p.OutlineVariant = get("outline_variant", Mix(surface, onSurface, 0.25))

	p.Primary = get("primary", Mix(surface, onSurface, 0.85))
	p.OnPrimary = get("on_primary", surface)
	p.PrimaryContainer = get("primary_container", Mix(surface, p.Primary, 0.3))
	p.OnPrimaryContainer = get("on_primary_container", p.Primary)

	p.Secondary = get("secondary", p.Primary)
	p.SecondaryContainer = get("secondary_container", Mix(surface, p.Secondary, 0.3))
	p.OnSecondaryContainer = get("on_secondary_container", p.Secondary)

	p.Tertiary = get("tertiary", p.Secondary)
	p.TertiaryContainer = get("tertiary_container", Mix(surface, p.Tertiary, 0.3))
	p.OnTertiaryContainer = get("on_tertiary_container", p.Tertiary)

	p.Error = get("error", 0xE5_48_5C)
	p.OnError = get("on_error", surface)
	p.ErrorContainer = get("error_container", Mix(surface, p.Error, 0.3))
	p.OnErrorContainer = get("on_error_container", p.Error)
	return p, nil
}

func parseHex(value string) (uint32, error) {
	hex, ok := strings.CutPrefix(strings.TrimSpace(value), "#")
	if !ok || (len(hex) != 6 && len(hex) != 8) {
		return 0, fmt.Errorf("%q is not a #RRGGBB color", value)
	}

	rgb, err := strconv.ParseUint(hex[:6], 16, 32)
	if err != nil {
		return 0, fmt.Errorf("%q is not a #RRGGBB color", value)
	}
	return uint32(rgb), nil
}

// Stamp identifies a version of a palette file, to notice when it is rewritten.
type Stamp struct {
	Path     string
	Modified time.Time
	Size     int64
}

// Load reads the palette at path. It returns a nil palette and no error if the file does not exist.
func Load(path string) (*Palette, Stamp, error) {
	stamp := Stamp{Path: path}
	if path == "" {
		return nil, stamp, nil
	}

	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, stamp, nil
	}
	if err != nil {
		return nil, stamp, err
	}
	stamp.Modified, stamp.Size = info.ModTime(), info.Size()

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, stamp, err
	}

	p, err := Parse(data)
	return p, stamp, err
}

// Changed reports whether the file of stamp was written, created or removed since stamp was taken.
func (s Stamp) Changed() bool {
	if s.Path == "" {
		return false
	}

	info, err := os.Stat(s.Path)
	if err != nil {
		return !s.Modified.IsZero()
	}
	return !info.ModTime().Equal(s.Modified) || info.Size() != s.Size
}

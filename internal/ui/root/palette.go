package root

import (
	"io"
	"log/slog"
	"time"

	"github.com/ayn2op/discordo/internal/palette"
	"github.com/ayn2op/discordo/internal/ui"
	"github.com/ayn2op/tview"
	"github.com/ayn2op/tview/cmd"
)

// paletteInterval is how often the palette file is checked for a new version, as Noctalia rewrites it when the
// wallpaper or the color scheme changes.
const paletteInterval = 2 * time.Second

// paletteMsg is a new version of the palette file: its colors, or nil once it is gone.
type paletteMsg struct {
	palette *palette.Palette
	stamp   palette.Stamp
}

// WatchPalette follows the palette file of stamp, which the configuration's theme was made from. The terminal's own
// colors are set to the palette's through terminal, if it is not nil, each time the palette changes.
func (m *Model) WatchPalette(stamp palette.Stamp, terminal io.Writer) {
	m.paletteStamp = stamp
	m.terminal = terminal
}

// watchPalette waits for the palette file to change and reads it again.
func (m Model) watchPalette() tview.Cmd {
	stamp := m.paletteStamp
	if stamp.Path == "" {
		return nil
	}

	return cmd.Task(func() tview.Msg {
		for !stamp.Changed() {
			time.Sleep(paletteInterval)
		}

		p, next, err := palette.Load(stamp.Path)
		if err != nil {
			// A file caught halfway through being written is read again on the next change, keeping the colors shown.
			slog.Warn("failed to load palette", "path", stamp.Path, "err", err)
			return paletteMsg{palette: m.cfg.Palette, stamp: next}
		}
		return paletteMsg{palette: p, stamp: next}
	})
}

// applyPalette redraws everything in the colors of msg.
func (m *Model) applyPalette(msg paletteMsg) tview.Cmd {
	m.paletteStamp = msg.stamp
	if err := m.cfg.ApplyPalette(msg.palette); err != nil {
		slog.Error("failed to apply palette", "err", err)
	}
	m.setTerminalColors()
	return cmd.Batch{m.updateScreen(ui.ThemeChangedMsg{}), m.watchPalette()}
}

// setTerminalColors makes the terminal's default colors those of the palette, or its own without one. A new Kitty window
// of the desktop session starts with its own colors, so they are set again each time one is attached.
func (m Model) setTerminalColors() {
	if m.terminal != nil {
		_, _ = io.WriteString(m.terminal, palette.SetTerminal(m.cfg.Palette))
	}
}

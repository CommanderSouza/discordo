package root

import (
	"bytes"
	"github.com/ayn2op/tview/cmd"
	"path/filepath"
	"testing"

	"github.com/ayn2op/discordo/internal/config"
	"github.com/ayn2op/discordo/internal/desktop"
	"github.com/ayn2op/discordo/internal/palette"
	"github.com/gdamore/tcell/v3"
)

func TestNewModel(t *testing.T) {
	cfg, err := config.Load(filepath.Join(t.TempDir(), "missing.toml"))
	if err != nil {
		t.Fatal(err)
	}

	t.Run("help enabled", func(t *testing.T) {
		cfg := *cfg
		cfg.Help.Enabled = true
		m := NewModel(&cfg)
		t.Run("shown", func(t *testing.T) {
			if !m.helpVisible {
				t.Fatal("help is hidden")
			}
		})
		t.Run("toggle full help", func(t *testing.T) {
			if m, _ = m.Update(tcell.NewEventKey(tcell.KeyRune, ".", tcell.ModCtrl)); !m.helpShowAll {
				t.Fatal("toggle_full_help did not enable full help")
			}
		})
		t.Run("toggle help hides it", func(t *testing.T) {
			if m, _ = m.Update(tcell.NewEventKey(tcell.KeyRune, ".", tcell.ModAlt)); m.helpVisible {
				t.Fatal("help is visible")
			}
		})
		t.Run("toggle help shows it again", func(t *testing.T) {
			if m, _ = m.Update(tcell.NewEventKey(tcell.KeyRune, ".", tcell.ModAlt)); !m.helpVisible {
				t.Fatal("help is hidden")
			}
		})
	})

	t.Run("help disabled", func(t *testing.T) {
		cfg := *cfg
		cfg.Help.Enabled = false
		m := NewModel(&cfg)
		t.Run("hidden", func(t *testing.T) {
			if m.helpVisible {
				t.Fatal("help is visible")
			}
		})
		t.Run("toggle full help does nothing", func(t *testing.T) {
			if m, _ = m.Update(tcell.NewEventKey(tcell.KeyRune, ".", tcell.ModCtrl)); m.helpShowAll {
				t.Fatal("toggle_full_help enabled full help")
			}
		})
		t.Run("toggle help does nothing", func(t *testing.T) {
			if m, _ = m.Update(tcell.NewEventKey(tcell.KeyRune, ".", tcell.ModAlt)); m.helpVisible {
				t.Fatal("help is visible")
			}
		})
	})
}

func TestModelQuit(t *testing.T) {
	cfg, err := config.Load(filepath.Join(t.TempDir(), "missing.toml"))
	if err != nil {
		t.Fatal(err)
	}
	m := NewModel(cfg)

	m, command := m.Update(tcell.NewEventKey(tcell.KeyCtrlC, "", tcell.ModCtrl))
	t.Run("asks", func(t *testing.T) {
		if command == nil {
			t.Fatal("quit did not ask")
		}
	})
	if task, ok := command.(cmd.Task); ok {
		m, _ = m.Update(task())
	}
	t.Run("confirmation", func(t *testing.T) {
		if m.dialog == nil || m.dialog.Text != "Are you sure you want to quit?" {
			t.Fatalf("dialog = %+v, want the quit confirmation", m.dialog)
		}
	})
	t.Run("no", func(t *testing.T) {
		if no, _ := m.Update(dialogDoneMsg(0)); no.dialog != nil {
			t.Fatal("No left the dialog open")
		}
	})
	t.Run("yes", func(t *testing.T) {
		if _, cmd := m.Update(dialogDoneMsg(1)); cmd == nil {
			t.Fatal("Yes did not quit")
		}
	})
}

func TestAttachSetsTheTerminalColorsAgain(t *testing.T) {
	cfg, err := config.Load(filepath.Join(t.TempDir(), "missing.toml"))
	if err != nil {
		t.Fatal(err)
	}
	p, err := palette.Parse([]byte("[colors]\nsurface = \"#1a1b26\"\non_surface = \"#c0caf5\"\nprimary = \"#7aa2f7\"\n"))
	if err != nil {
		t.Fatal(err)
	}
	if err := cfg.ApplyPalette(p); err != nil {
		t.Fatal(err)
	}

	m := NewModel(cfg)
	var terminal bytes.Buffer
	m.WatchPalette(palette.Stamp{}, &terminal)
	redrawn := false
	m.redrawTerminal = func() { redrawn = true }

	// A new Kitty window starts with its own colors, so the palette's are sent to it again.
	m.Update(desktop.Attached)
	if !redrawn {
		t.Fatal("the terminal was not redrawn")
	}
	if got, want := terminal.String(), palette.SetTerminal(p); got != want {
		t.Fatalf("terminal got %q, want %q", got, want)
	}

	terminal.Reset()
	m.Update(desktop.Detached)
	if terminal.Len() != 0 {
		t.Fatalf("a detach wrote %q to the terminal", terminal.String())
	}
}

package cmd

import (
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"

	"github.com/ayn2op/arikawa/v3/utils/ws"
	"github.com/ayn2op/discordo/internal/config"
	"github.com/ayn2op/discordo/internal/desktop"
	"github.com/ayn2op/discordo/internal/logger"
	"github.com/ayn2op/discordo/internal/palette"
	"github.com/ayn2op/discordo/internal/ui/root"
	"github.com/ayn2op/tview"
	"github.com/gdamore/tcell/v3"
)

func Run() error {
	if len(os.Args) > 1 && os.Args[1] == "desktop" {
		return desktop.Run(os.Args[2:])
	}
	configPath := flag.String("config-path", config.DefaultPath(), "path of the configuration file")
	logPath := flag.String("log-path", logger.DefaultPath(), "path of the log file")
	logLevel := flag.String("log-level", "info", "log level")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Printf("%s\n", buildVersion())
		return nil
	}

	var level slog.Level
	if err := level.UnmarshalText([]byte(*logLevel)); err != nil {
		return fmt.Errorf("invalid log level: %w", err)
	}
	ws.EnableRawEvents = level == slog.LevelDebug

	logFile, err := logger.Load(*logPath, level)
	if err != nil {
		return fmt.Errorf("failed to load logger: %w", err)
	}
	defer logFile.Close() //nolint:errcheck

	cfg, err := config.Load(*configPath)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// A palette that cannot be read leaves the ANSI theme, as the terminal's colors still apply.
	colors, colorsStamp, err := palette.Load(palette.Path())
	if err != nil {
		slog.Warn("failed to load palette", "path", colorsStamp.Path, "err", err)
	}
	if err := cfg.ApplyPalette(colors); err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	palette.EnableTrueColor()
	screen, err := tcell.NewScreen()
	if err != nil {
		return fmt.Errorf("failed to create screen: %w", err)
	}

	if err := screen.Init(); err != nil {
		return fmt.Errorf("failed to init screen: %w", err)
	}

	if cfg.Mouse {
		screen.EnableMouse()
	}
	screen.EnablePaste()
	managed := desktop.Managed()
	if cfg.Notifications.WhenUnfocused || managed {
		screen.EnableFocus()
	}

	model := root.NewModel(cfg)
	// The terminal's default colors follow the palette while Discordo runs, so the cells it leaves unpainted match
	// the surfaces it paints, as in WhatsTUI. They go back to the terminal's own on exit.
	_, _ = io.WriteString(os.Stdout, palette.SetTerminal(colors))
	defer func() { _, _ = io.WriteString(os.Stdout, palette.SetTerminal(nil)) }()
	model.WatchPalette(colorsStamp, os.Stdout)
	if managed {
		session, err := desktop.Start()
		if err != nil {
			screen.Fini()
			return err
		}
		defer session.Close()
		model.WithDesktop(session, func() {
			// A new Kitty window has none of the modes sent to the previous
			// display, even though tcell and the PTY stayed alive.
			if tty, ok := screen.Tty(); ok {
				_, _ = tty.Write([]byte("\x1b[?1049h"))
			}
			if cfg.Mouse {
				screen.EnableMouse()
			}
			screen.EnablePaste()
			screen.EnableFocus()
			screen.Sync()
		})
	}
	return tview.NewApplication(model, tview.WithScreen(screen)).Run()
}

package desktop

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

const managedEnv = "DISCORDO_DESKTOP_SESSION"

func Managed() bool { return os.Getenv(managedEnv) == "1" }

type paths struct {
	socket, startLock, windowLock string
}

func runtimePaths() (paths, error) {
	parent := os.Getenv("XDG_RUNTIME_DIR")
	if !filepath.IsAbs(parent) {
		return paths{}, errors.New("Discordo desktop requires XDG_RUNTIME_DIR")
	}
	dir := filepath.Join(parent, "discordo")
	if err := os.Mkdir(dir, 0o700); err != nil && !errors.Is(err, os.ErrExist) {
		return paths{}, err
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return paths{}, err
	}
	if !info.IsDir() || info.Mode().Perm()&0o077 != 0 {
		return paths{}, fmt.Errorf("desktop runtime directory must be private: %s", dir)
	}
	return paths{filepath.Join(dir, "term.sock"), filepath.Join(dir, "start.lock"), filepath.Join(dir, "window.lock")}, nil
}

func Run(args []string) error {
	p, err := runtimePaths()
	if err != nil {
		return err
	}
	switch {
	case slices.Equal(args, []string{"--attach"}):
		return p.attach()
	case slices.Equal(args, []string{"--quit"}):
		return quitSession()
	case len(args) == 0, slices.Equal(args, []string{"--background"}), slices.Equal(args, []string{"--toggle"}):
		if err := p.ensureRunning(); err != nil {
			return err
		}
		if len(args) == 0 {
			return p.show(false)
		}
		if args[0] == "--toggle" {
			return p.show(true)
		}
		return nil
	default:
		return errors.New("usage: discordo desktop [--background|--toggle|--quit]")
	}
}

func lock(path string, mode int) (*os.File, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := unix.Flock(int(file.Fd()), unix.LOCK_EX|mode); err != nil {
		file.Close()
		return nil, err
	}
	return file, nil
}

func (p paths) ensureRunning() error {
	file, err := lock(p.startLock, 0)
	if err != nil {
		return err
	}
	defer file.Close()

	// dtach can leave a socket after a crash. Only remove an unused socket,
	// never an arbitrary file or another process's live session.
	if info, err := os.Lstat(p.socket); err == nil {
		if info.Mode()&os.ModeSocket == 0 {
			return fmt.Errorf("unexpected file at desktop session socket: %s", p.socket)
		}
		conn, err := net.DialTimeout("unix", p.socket, time.Second)
		if err == nil {
			conn.Close()
			return nil
		}
		if !errors.Is(err, unix.ECONNREFUSED) && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		if err := os.Remove(p.socket); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	exe, err := executable()
	if err != nil {
		return err
	}
	command := exec.Command("dtach", "-n", p.socket, "-E", "-z", "-r", "winch", exe)
	// The session is shown in Kitty, which draws 24-bit color, but it is started by the launcher, which has no
	// COLORTERM to say so; without it the palette is rounded to 256 colors.
	command.Env = append(cleanEnv(), managedEnv+"=1", "TERM=xterm-kitty", "COLORTERM=truecolor")
	return command.Run()
}

func (p paths) show(toggle bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if id := windowID(ctx); id != "" {
		action := "window-focus"
		if toggle {
			action = "window-close"
		}
		return exec.CommandContext(ctx, "umbriel", "msg", action, id).Run()
	}
	if p.attachment() != "" {
		// The window is still opening, or Umbriel IPC is unavailable.
		return nil
	}
	exe, err := executable()
	if err != nil {
		return err
	}
	command := exec.Command("kitty", "--app-id", AppID, "--title", "Discordo", "--session", "none",
		"-o", "confirm_os_window_close=0", "--", exe, "desktop", "--attach")
	command.Env = cleanEnv()
	if err := command.Start(); err != nil {
		return err
	}
	go command.Wait()
	return nil
}

func (p paths) attach() error {
	file, err := lock(p.windowLock, unix.LOCK_NB)
	if errors.Is(err, unix.EWOULDBLOCK) {
		return nil
	}
	if err != nil {
		return err
	}
	defer file.Close()
	if err := file.Truncate(0); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(file, os.Getpid()); err != nil {
		return err
	}
	command := exec.Command("dtach", "-a", p.socket, "-E", "-z", "-r", "winch")
	command.Stdin, command.Stdout, command.Stderr = os.Stdin, os.Stdout, os.Stderr
	return command.Run()
}

func (p paths) attachment() string {
	// dtach sets owner-execute on the socket while a display is attached.
	info, err := os.Stat(p.socket)
	if err != nil || info.Mode().Perm()&0o100 == 0 {
		return ""
	}
	data, _ := os.ReadFile(p.windowLock)
	pid := strings.TrimSpace(string(data))
	// A window that crashed leaves its pid behind; only trust a live process.
	if n, err := strconv.Atoi(pid); err != nil || n <= 0 || unix.Kill(n, 0) != nil {
		return ""
	}
	return pid
}

// executable returns the installed binary path. After a package upgrade the
// running session's /proc/self/exe points at a deleted inode, so the kernel
// reports "<path> (deleted)"; the new binary lives at the same path.
func executable() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return strings.TrimSuffix(exe, " (deleted)"), nil
}

func windowID(ctx context.Context) string {
	output, err := exec.CommandContext(ctx, "umbriel", "windows", "--json").Output()
	if err != nil {
		return ""
	}
	var windows []struct {
		ID    string `json:"id"`
		AppID string `json:"app_id"`
	}
	if json.Unmarshal(output, &windows) != nil {
		return ""
	}
	for _, window := range windows {
		if window.AppID == AppID {
			return window.ID
		}
	}
	return ""
}

func cleanEnv() []string {
	env := os.Environ()
	return slices.DeleteFunc(env, func(entry string) bool {
		key, _, _ := strings.Cut(entry, "=")
		switch key {
		case "TMUX", "TMUX_PANE", "TERM_PROGRAM", "TERM_PROGRAM_VERSION", managedEnv:
			return true
		}
		return false
	})
}

func Start() (*Session, error) {
	p, err := runtimePaths()
	if err != nil {
		return nil, err
	}
	s := &Session{events: make(chan Event, 8), done: make(chan struct{}), update: make(chan struct{}, 1)}
	go s.watchWindow(p)
	go s.serveTray(p)
	return s, nil
}

func (s *Session) watchWindow(p paths) {
	tick := time.NewTicker(120 * time.Millisecond)
	defer tick.Stop()
	var previous string
	for {
		current := p.attachment()
		if current != previous {
			if current == "" {
				s.send(Detached)
			} else {
				s.send(Attached)
			}
			previous = current
		}
		select {
		case <-s.done:
			return
		case <-tick.C:
		}
	}
}

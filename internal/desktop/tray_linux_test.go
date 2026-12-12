package desktop

import (
	"bufio"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
)

type testWatcher struct{ registered chan string }

func (w testWatcher) RegisterStatusNotifierItem(name string) *dbus.Error {
	w.registered <- name
	return nil
}

func TestTrayRegistersWithLateWatcherAndChangesUnreadIcon(t *testing.T) {
	binary, err := exec.LookPath("dbus-daemon")
	if err != nil {
		t.Skip("test requires dbus-daemon")
	}
	daemon := exec.Command(binary, "--session", "--nofork", "--print-address=1")
	stdout, err := daemon.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := daemon.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { daemon.Process.Kill(); daemon.Wait() })
	address, err := bufio.NewReader(stdout).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", strings.TrimSpace(address))
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())

	session, err := Start()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(session.Close)
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	item := conn.Object(AppID, itemPath)
	status := func(want string) bool {
		value, err := item.GetProperty(itemInterface + ".Status")
		return err == nil && value.Value() == want
	}
	wait := func(want string) {
		t.Helper()
		deadline := time.Now().Add(3 * time.Second)
		for !status(want) {
			if time.Now().After(deadline) {
				t.Fatalf("tray never reported status %q", want)
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	wait("Active")
	normal, err := item.GetProperty(itemInterface + ".IconPixmap")
	if err != nil {
		t.Fatal(err)
	}

	registered := make(chan string, 2)
	if err := conn.Export(testWatcher{registered}, "/StatusNotifierWatcher", watcher); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.RequestName(watcher, dbus.NameFlagDoNotQueue); err != nil {
		t.Fatal(err)
	}
	select {
	case got := <-registered:
		if got != AppID {
			t.Fatalf("registered item %q, want %q", got, AppID)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("tray did not register when the watcher started")
	}

	session.SetUnread(2)
	wait("NeedsAttention")
	if icon, err := item.GetProperty(itemInterface + ".IconPixmap"); err != nil || icon.String() == normal.String() {
		t.Fatal("unread conversations did not change the tray icon")
	}
	if tooltip, err := item.GetProperty(itemInterface + ".ToolTip"); err != nil || !strings.Contains(tooltip.String(), "2 unread conversations") {
		t.Fatal("tray tooltip did not report the unread conversation count")
	}
	session.SetUnread(0)
	wait("Active")
}

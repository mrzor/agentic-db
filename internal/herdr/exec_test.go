package herdr

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"testing"
)

// fakeHerdr puts a `herdr` on PATH that records being run, then runs script.
func fakeHerdr(t *testing.T, script string) (ran func() bool) {
	t.Helper()
	dir := t.TempDir()
	marker := filepath.Join(dir, "ran")
	body := "#!/bin/sh\n: > '" + marker + "'\n" + script + "\n"
	if err := os.WriteFile(filepath.Join(dir, "herdr"), []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	t.Setenv("HERDR_BIN", "")
	return func() bool { _, err := os.Stat(marker); return err == nil }
}

func wantNotRunning(t *testing.T, err error) {
	t.Helper()
	var se *ServerError
	if !errors.As(err, &se) || !se.NotRunning() {
		t.Errorf("err = %v, want server_not_running", err)
	}
}

func TestListSpawnsNothingWhenNoServerListens(t *testing.T) {
	stale := filepath.Join(t.TempDir(), "herdr.sock")
	l, err := net.ListenUnix("unix", &net.UnixAddr{Name: stale, Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}
	l.SetUnlinkOnClose(false)
	l.Close()

	for name, sock := range map[string]string{
		"missing socket": filepath.Join(t.TempDir(), "herdr.sock"),
		"stale socket":   stale,
	} {
		t.Run(name, func(t *testing.T) {
			ran := fakeHerdr(t, `exit 0`)
			t.Setenv("HERDR_SOCKET_PATH", sock)
			_, err := List(context.Background())
			wantNotRunning(t, err)
			if ran() {
				t.Error("herdr was spawned with no server listening")
			}
		})
	}
}

func TestListAsksHerdrWhenServerListens(t *testing.T) {
	sock := filepath.Join(t.TempDir(), "herdr.sock")
	l, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	t.Setenv("HERDR_SOCKET_PATH", sock)

	ran := fakeHerdr(t, `echo '{"result":{"agents":[{"pane_id":"w1:p1"}]}}'`)
	if agents, err := List(context.Background()); err != nil || len(agents) != 1 || !ran() {
		t.Errorf("List = %v, %v (ran %v), want one agent", agents, err, ran())
	}

	fakeHerdr(t, `echo '{"error":{"code":"server_not_running"}}' >&2; exit 1`)
	_, err = List(context.Background())
	wantNotRunning(t, err)
}

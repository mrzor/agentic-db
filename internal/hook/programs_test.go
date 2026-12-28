package hook

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mrzor/claude-status/internal/db"
)

func fakePath(t *testing.T, names ...string) {
	t.Helper()
	dir := t.TempDir()
	for _, n := range names {
		if err := os.WriteFile(filepath.Join(dir, n), nil, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir)
}

func TestPrograms(t *testing.T) {
	fakePath(t, "curl", "jq", "id", "grep")
	for cmd, want := range map[string]string{
		`curl -s http://x | jq .`:                 "curl jq",
		"S=/tmp/x; mkdir y\ncurl a; curl b":       "curl",
		`S=x;curl a`:                              "curl",
		`for i in 1 2; do curl a; done`:           "curl",
		`if ! curl a; then jq .; fi`:              "curl jq",
		`P=$(curl a | grep b)`:                    "curl grep",
		`TOKEN=s3cret curl a`:                     "curl",
		`curl "http://x?a=1&id=3" -H "X: s3cret"`: "curl",
		"cat <<E\ns3cret\nE":                      "",
		`echo curl`:                               "",
	} {
		in, _ := json.Marshal(map[string]string{"command": cmd})
		if got := strings.Join(programs(in), " "); got != want {
			t.Errorf("programs(%q) = %q, want %q", cmd, got, want)
		}
	}
	for _, in := range []string{``, `null`, `[]`, `{"command":3}`, `{"url":"http://x"}`} {
		if got := programs(json.RawMessage(in)); got != nil {
			t.Errorf("programs(%s) = %v, want nil", in, got)
		}
	}
}

func TestPermissionRequestIsAuditOnly(t *testing.T) {
	fakePath(t, "curl")
	dbPath := tempDBPath(t)
	drive(t, dbPath, `{"session_id":"s1","hook_event_name":"UserPromptSubmit"}`)
	before, _ := getRow(t, dbPath, "s1")
	drive(t, dbPath, `{"session_id":"s1","hook_event_name":"PermissionRequest","tool_name":"Bash","tool_input":{"command":"curl -H 'Authorization: s3cret' http://x"}}`)
	if after, _ := getRow(t, dbPath, "s1"); after.State != before.State {
		t.Errorf("state = %q, want it unchanged from %q", after.State, before.State)
	}
	d, err := db.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	evs, err := d.RecentEvents(1, "s1")
	if err != nil || len(evs) != 1 {
		t.Fatalf("events = %v, %v", evs, err)
	}
	if e := evs[0]; e.Tool.String != "Bash" || e.Message.String != "curl" || e.NewState != "unchanged" {
		t.Errorf("audit row = %+v", e)
	}
}

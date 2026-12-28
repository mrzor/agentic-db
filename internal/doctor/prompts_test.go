package doctor

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mrzor/claude-status/internal/db"
)

func TestRunPrompts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "claude.sqlite")
	d, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	now := db.Now()
	str := func(s string) sql.NullString { return sql.NullString{String: s, Valid: s != ""} }
	for _, e := range []db.Event{
		{TS: now.UnixMilli(), Event: "PermissionRequest", Tool: str("Bash"), Message: str("curl jq")},
		{TS: now.UnixMilli(), Event: "PermissionRequest", Tool: str("Bash"), Message: str("curl")},
		{TS: now.UnixMilli(), Event: "PermissionRequest", Tool: str("WebFetch")},
		{TS: now.UnixMilli(), Event: "Notification", Message: str("Claude needs your permission")},
		{TS: now.AddDate(0, 0, -31).UnixMilli(), Event: "PermissionRequest", Tool: str("Bash"), Message: str("curl")},
	} {
		e.SessionID, e.NewState = "s1", "unchanged"
		if err := d.InsertEvent(e); err != nil {
			t.Fatal(err)
		}
	}
	d.Close()

	var b strings.Builder
	if err := runPrompts(&b, path, 30); err != nil {
		t.Fatal(err)
	}
	want := `permission prompts: 3 in the last 30 day(s)
(a command running several programs counts once under each)
PROMPTS  TOOL      PROGRAM
2        Bash      curl
1        Bash      jq
1        WebFetch  -
`
	if b.String() != want {
		t.Errorf("got:\n%s\nwant:\n%s", b.String(), want)
	}
}

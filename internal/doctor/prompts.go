package doctor

import (
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/mrzor/claude-status/internal/db"
)

// RunPrompts implements `claude-status prompts`: how often Claude asked for
// permission, by tool and program. It counts requests, not approvals.
func RunPrompts(args []string) error {
	fs := flag.NewFlagSet("prompts", flag.ContinueOnError)
	path := fs.String("db", db.DefaultDBPath(), "path to the SQLite database")
	days := fs.Int("days", 30, "how many days back to count")
	if err := fs.Parse(args); err != nil {
		return err
	}
	return runPrompts(os.Stdout, *path, *days)
}

func runPrompts(w io.Writer, path string, days int) error {
	d, err := db.Open(path)
	if err != nil {
		return fmt.Errorf("open db: %w", err)
	}
	defer d.Close()

	now := db.Now()
	events, err := d.EventsBetween(now.AddDate(0, 0, -days).UnixMilli(), now.UnixMilli())
	if err != nil {
		return fmt.Errorf("read events: %w", err)
	}
	type key struct{ tool, program string }
	counts := map[key]int{}
	total := 0
	for _, e := range events {
		if e.Event != "PermissionRequest" {
			continue
		}
		total++
		progs := strings.Fields(e.Message.String)
		if len(progs) == 0 {
			progs = []string{"-"}
		}
		for _, p := range progs {
			counts[key{e.Tool.String, p}]++
		}
	}
	fmt.Fprintf(w, "permission prompts: %d in the last %d day(s)\n", total, days)
	if total == 0 {
		return nil
	}
	fmt.Fprintln(w, "(a command running several programs counts once under each)")

	keys := make([]key, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		a, b := keys[i], keys[j]
		if counts[a] != counts[b] {
			return counts[a] > counts[b]
		}
		return a.tool+" "+a.program < b.tool+" "+b.program
	})
	tw := tabwriter.NewWriter(w, 0, 2, 2, ' ', 0)
	fmt.Fprintln(tw, "PROMPTS\tTOOL\tPROGRAM")
	for _, k := range keys {
		fmt.Fprintf(tw, "%d\t%s\t%s\n", counts[k], k.tool, k.program)
	}
	return tw.Flush()
}

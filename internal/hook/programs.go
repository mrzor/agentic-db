package hook

import (
	"encoding/json"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// commandWord captures the word in command position: at the start of a line or
// after a shell separator, past any keywords and VAR=value prefixes.
var commandWord = regexp.MustCompile("(?:^|[\\n;|&(){}`])\\s*" +
	`(?:(?:do|then|else|elif|if|while|until|time|exec|!)\s+|\w+=[^\s;|&()]*\s+)*` +
	`([\w./+-]+)`)

// programs lists the distinct programs a Bash tool input runs, in order. It
// returns nil for tools that carry no command.
//
// Only words that resolve to a real executable are kept. Commands can contain
// tokens, and this is what keeps them out of the database.
//
// shortcut: no real shell parsing, so a heredoc line that starts with a program
// name counts; use a shell parser if the counts mislead.
func programs(toolInput json.RawMessage) []string {
	var in struct {
		Command string `json:"command"`
	}
	if json.Unmarshal(toolInput, &in) != nil {
		return nil
	}
	var out []string
	seen := map[string]bool{}
	for _, m := range commandWord.FindAllStringSubmatchIndex(in.Command, -1) {
		word, rest := in.Command[m[2]:m[3]], in.Command[m[3]:]
		if seen[word] || (rest != "" && !strings.ContainsAny(rest[:1], " \t\r\n;|&()<>`")) {
			continue
		}
		seen[word] = true
		if _, err := exec.LookPath(word); err != nil {
			continue
		}
		if name := filepath.Base(word); !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	return out
}

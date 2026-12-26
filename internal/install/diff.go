package install

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/pmezard/go-difflib/difflib"
)

// Buffer the complete preview so a late read error never prints a partial diff.
func (s Service) renderDiff(writes []plannedWrite) (string, []CommandError) {
	sort.Slice(writes, func(i, j int) bool { return writes[i].path < writes[j].path })
	var text, emptyFiles strings.Builder
	for _, write := range writes {
		if write.kind == ActionNoop {
			continue
		}
		path := pathLabel(s.Workdir, write.path)
		before := write.before
		from, to := "a/"+path, "b/"+path
		switch write.kind {
		case ActionCreate:
			from = "/dev/null"
		case ActionDelete:
			// Stale skill files only need to be read for a text preview.
			if before == nil {
				data, err := readManagedFile(write.path)
				if err != nil {
					return "", []CommandError{{Path: path, Message: err.Error()}}
				}
				before = data
			}
			if len(before) == 0 {
				// An empty file has no unified hunk. Put Git's mode-only
				// deletions last so they cannot consume the next --- header.
				info, err := os.Stat(write.path)
				if err != nil {
					return "", []CommandError{{Path: path, Message: err.Error()}}
				}
				mode := "100644"
				if info.Mode()&0o100 != 0 {
					mode = "100755"
				}
				fmt.Fprintf(&emptyFiles, "diff --git %s %s\ndeleted file mode %s\n", from, to, mode)
				continue
			}
			to = "/dev/null"
		}
		fmt.Fprintf(&text, "--- %s\n+++ %s\n", from, to)
		writeHunks(&text, diffLines(before), diffLines(write.content))
	}
	return text.String() + emptyFiles.String(), nil
}

// Keep repeated lines eligible for matching. Otherwise removing a managed
// block can show hundreds of unchanged user notes as removed and re-added.
func writeHunks(out *strings.Builder, old, next []string) {
	matcher := difflib.NewMatcherWithJunk(old, next, false, nil)
	for _, group := range matcher.GetGroupedOpCodes(3) {
		first, last := group[0], group[len(group)-1]
		fmt.Fprintf(out, "@@ -%s +%s @@\n", hunkRange(first.I1, last.I2), hunkRange(first.J1, last.J2))
		for _, op := range group {
			if op.Tag == 'e' {
				for _, line := range old[op.I1:op.I2] {
					out.WriteString(" " + line)
				}
				continue
			}
			for _, line := range old[op.I1:op.I2] {
				out.WriteString("-" + line)
			}
			for _, line := range next[op.J1:op.J2] {
				out.WriteString("+" + line)
			}
		}
	}
}

func hunkRange(start, end int) string {
	if start == end {
		return fmt.Sprintf("%d,0", start)
	}
	return fmt.Sprintf("%d,%d", start+1, end-start)
}

func diffLines(content []byte) []string {
	lines := strings.SplitAfter(string(content), "\n")
	last := len(lines) - 1
	if lines[last] == "" {
		return lines[:last]
	}
	// Keep the marker with its line so it does not count toward the hunk size.
	lines[last] += "\n\\ No newline at end of file\n"
	return lines
}

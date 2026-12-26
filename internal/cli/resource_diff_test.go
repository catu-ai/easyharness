package cli_test

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/catu-ai/easyharness/internal/cli"
	"github.com/catu-ai/easyharness/internal/install"
)

func runResource(t *testing.T, root string, wantExit int, args ...string) string {
	t.Helper()
	var stdout, stderr bytes.Buffer
	app := cli.New(&stdout, &stderr)
	app.Getwd = func() (string, error) { return root, nil }
	if got := app.Run(append([]string{"repo"}, args...)); got != wantExit {
		t.Fatalf("repo %v exited %d, want %d: %s%s", args, got, wantExit, &stderr, &stdout)
	}
	if wantExit == 2 || args[len(args)-1] == "--help" {
		if stdout.Len() != 0 {
			t.Fatalf("expected no stdout for usage, got %s", &stdout)
		}
		return stderr.String()
	}
	if stderr.Len() != 0 {
		t.Fatalf("unexpected stderr for %v: %s", args, &stderr)
	}
	if wantExit == 1 || args[len(args)-1] == "--dry-run" {
		var result install.Result
		if err := json.Unmarshal(stdout.Bytes(), &result); err != nil || result.OK != (wantExit == 0) || result.Mode != "dry_run" {
			t.Fatalf("expected a structured preview result, got %s", &stdout)
		}
	}
	return stdout.String()
}

// Apply the preview with Git to an independent copy. The real command must
// produce the same files, including final newlines, without help from Git.
func checkPreview(t *testing.T, root string, args ...string) string {
	t.Helper()
	copyRoot := t.TempDir()
	if err := os.CopyFS(copyRoot, os.DirFS(root)); err != nil {
		t.Fatal(err)
	}
	text := runResource(t, root, 0, append(args, "--diff")...)
	if text == "" || text != runResource(t, root, 0, append(args, "--diff")...) {
		t.Fatalf("expected a nonempty, deterministic preview for %v", args)
	}
	runGit(t, root, "diff", "--no-index", "--exit-code", copyRoot, root)
	cmd := exec.Command("git", "apply", "--whitespace=nowarn", "-")
	cmd.Dir = copyRoot
	cmd.Env = append(os.Environ(), "GIT_CEILING_DIRECTORIES="+filepath.Dir(copyRoot))
	cmd.Stdin = strings.NewReader(text)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("apply preview: %v\n%s\n%s", err, output, text)
	}
	runResource(t, root, 0, args...)
	runGit(t, root, "diff", "--no-index", "--exit-code", copyRoot, root)
	if noop := runResource(t, root, 0, append(args, "--diff")...); noop != "" {
		t.Fatalf("expected empty diff after %v, got %s", args, noop)
	}
	return text
}

func TestManagedInstructionsDiffMatchesApply(t *testing.T) {
	root := t.TempDir()
	checkPreview(t, root, "instructions", "install")
	checkPreview(t, root, "instructions", "uninstall")

	const file = "custom.md"
	args := []string{"instructions", "install", "--agent", "custom", "--file", file, "--dir", "custom-skills"}
	runResource(t, root, 0, args...)
	path := filepath.Join(root, file)
	current, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := strings.Replace(string(current), "## Harness Working Agreement", "## Old agreement", 1)
	text = strings.Repeat("user notes before\n", 230) + "\n" + text + "\n" + strings.Repeat("user notes after\n", 230)
	if err := os.WriteFile(path, []byte(strings.ReplaceAll(text, "\n", "\r\n")), 0o644); err != nil {
		t.Fatal(err)
	}
	diff := checkPreview(t, root, args...)
	if !strings.Contains(diff, "-## Old agreement\r\n") || !strings.Contains(diff, "+## Harness Working Agreement\r\n") || strings.Count(diff, "\n") > 12 {
		t.Fatalf("expected a focused CRLF edit in a long file, got %s", diff)
	}
	// A second edit at EOF should not turn unrelated notes into a rewrite.
	if err := os.WriteFile(path, []byte(strings.TrimSuffix(text, "\n")), 0o644); err != nil {
		t.Fatal(err)
	}
	diff = checkPreview(t, root, args...)
	if strings.Count(diff, "\n@@ ") != 2 || strings.Count(diff, "\n") > 22 {
		t.Fatalf("expected separate edits to the managed block and final newline, got %s", diff)
	}
	diff = checkPreview(t, root, "instructions", "uninstall", "--file", file)
	if strings.Contains(diff, "-user notes") || strings.Contains(diff, "+user notes") {
		t.Fatalf("unexpected edits to unchanged user text: %s", diff)
	}
}

func TestManagedSkillsDiffMatchesApply(t *testing.T) {
	root := t.TempDir()
	checkPreview(t, root, "skills", "install")
	skills := filepath.Join(root, ".agents", "skills")
	skill := filepath.Join(skills, "harness-reviewer")
	if err := os.WriteFile(filepath.Join(skill, "stale.md"), []byte("old notes"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skill, "empty file"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(skills, "harness-explain"), filepath.Join(skills, "harness-land")); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(filepath.Join(skill, "SKILL.md"), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString("obsolete\n"); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	diff := checkPreview(t, root, "skills", "install")
	for _, want := range []string{
		"--- /dev/null\n+++ b/.agents/skills/harness-explain/",
		"--- a/.agents/skills/harness-land/SKILL.md\n+++ /dev/null",
		"b/.agents/skills/harness-reviewer/empty file\ndeleted file mode 100644",
		"-old notes\n\\ No newline at end of file",
		"-obsolete",
	} {
		if !strings.Contains(diff, want) {
			t.Fatalf("expected %q in %s", want, diff)
		}
	}
	checkPreview(t, root, "skills", "uninstall")
}

func TestManagedResourcePreviewModes(t *testing.T) {
	for _, resource := range []string{"skills", "instructions"} {
		for _, operation := range []string{"install", "uninstall"} {
			root := t.TempDir()
			help := runResource(t, root, 0, resource, operation, "--help")
			if !strings.Contains(help, "--dry-run | --diff") || !strings.Contains(help, "unified diff") {
				t.Fatalf("preview modes missing in help: %s", help)
			}
			if msg := runResource(t, root, 2, resource, operation, "--diff", "--dry-run"); !strings.Contains(msg, "mutually exclusive") {
				t.Fatalf("expected a flag conflict, got %s", msg)
			}
			if text := runResource(t, root, 0, resource, operation, "--dry-run"); strings.Contains(text, "+++ ") || !strings.Contains(text, `"actions"`) {
				t.Fatalf("expected actions only, got %s", text)
			}
			runResource(t, root, 0, resource, operation, "--diff")
			if entries, err := os.ReadDir(root); err != nil || len(entries) != 0 {
				t.Fatalf("preview wrote to %s: %v, %v", root, entries, err)
			}
			if err := os.WriteFile(filepath.Join(root, "blocked"), []byte("obstruction"), 0o644); err != nil {
				t.Fatal(err)
			}
			flag := "--dir"
			if resource == "instructions" {
				flag = "--file"
			}
			runResource(t, root, 1, resource, operation, flag, "blocked/target", "--diff")
		}
	}
}

func TestSkillsLeaveUserOwnedLinksAlone(t *testing.T) {
	root := t.TempDir()
	skills := filepath.Join(root, ".agents", "skills")
	external := filepath.Join(skills, "external", "SKILL.md")
	if err := os.MkdirAll(filepath.Dir(external), 0o755); err != nil {
		t.Fatal(err)
	}
	const content = "---\nname: external\ndescription: private notes\n---\n"
	target := filepath.Join(root, "user.md")
	if err := os.WriteFile(target, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	relative, err := filepath.Rel(filepath.Dir(external), target)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(relative, external); err != nil {
		t.Fatal(err)
	}
	// User-scope profiles may link their entire skills directory to repo skills.
	home := t.TempDir()
	t.Setenv("CODEX_HOME", home)
	if err := os.Symlink(skills, filepath.Join(home, "skills")); err != nil {
		t.Fatal(err)
	}
	for _, operation := range []string{"install", "uninstall"} {
		for _, flag := range []string{"--dry-run", "--diff"} {
			text := runResource(t, root, 0, "skills", operation, flag)
			if text == "" || strings.Contains(text, "/external/") || strings.Contains(text, "private notes") {
				t.Fatalf("expected a preview of managed skills only, got %s", text)
			}
		}
		runResource(t, root, 0, "skills", operation, "--scope", "user")
		if got, err := os.Readlink(external); err != nil || got != relative {
			t.Fatalf("user link changed: %q, %v", got, err)
		}
		if got, err := os.ReadFile(target); err != nil || string(got) != content {
			t.Fatalf("linked user file changed: %q, %v", got, err)
		}
	}
}

func TestManagedDiffRejectsObstructionsWithoutPartialOutput(t *testing.T) {
	root := t.TempDir()
	runResource(t, root, 0, "skills", "install")
	skills := filepath.Join(root, ".agents", "skills")
	target := filepath.Join(root, "private.md")
	if err := os.WriteFile(target, []byte("private contents"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(skills, "harness-reviewer", "stale.md")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "AGENTS.md"), []byte("<!-- easyharness:end -->\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, operation := range []string{"install", "uninstall"} {
		runResource(t, root, 1, "instructions", operation, "--diff")
		text := runResource(t, root, 1, "skills", operation, "--diff")
		if strings.Contains(text, "private contents") {
			t.Fatalf("preview followed a symlink: %s", text)
		}
		if _, err := os.Stat(filepath.Join(skills, "harness-discovery", "SKILL.md")); err != nil {
			t.Fatalf("lost a managed skill after failed preview: %v", err)
		}
	}
}

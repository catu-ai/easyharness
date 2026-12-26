package support

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

type CommandResult struct {
	Stdout   string
	Stderr   string
	ExitCode int
}

const DefaultCommandTimeout = 5 * time.Minute

func (r CommandResult) CombinedOutput() string {
	return r.Stdout + r.Stderr
}

func RunCommand(t *testing.T, workdir string, env []string, argv ...string) CommandResult {
	t.Helper()

	return RunCommandWithTimeout(t, DefaultCommandTimeout, workdir, env, argv...)
}

func RunCommandWithTimeout(t *testing.T, timeout time.Duration, workdir string, env []string, argv ...string) CommandResult {
	t.Helper()

	var (
		cmd    *exec.Cmd
		cancel func()
		ctx    context.Context
	)
	if timeout == 0 {
		timeout = DefaultCommandTimeout
	}
	if timeout > 0 {
		ctx, cancel = context.WithTimeout(context.Background(), timeout)
		defer cancel()
		cmd = exec.CommandContext(ctx, argv[0], argv[1:]...)
	} else {
		cmd = exec.Command(argv[0], argv[1:]...)
	}

	cmd.Dir = workdir
	cmd.Env = env

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	result := CommandResult{
		Stdout: stdout.String(),
		Stderr: stderr.String(),
	}
	if err == nil {
		return result
	}

	if ctx != nil && errors.Is(ctx.Err(), context.DeadlineExceeded) {
		t.Fatalf("run command %v timed out after %s\nstdout:\n%s\nstderr:\n%s", argv, timeout, stdout.String(), stderr.String())
	}

	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		if errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("run command %v timed out after %s\nstdout:\n%s\nstderr:\n%s", argv, timeout, stdout.String(), stderr.String())
		}
		t.Fatalf("run command %v: %v", argv, err)
	}
	result.ExitCode = exitErr.ExitCode()
	return result
}

func CopyInstallerFixture(t *testing.T) string {
	t.Helper()

	root := t.TempDir()
	sourceRoot := RepoRoot(t)
	for _, rel := range []string{
		"VERSION",
		"go.mod",
		"go.sum",
		"assets",
		"cmd",
		"internal",
		"scripts/install-dev-harness",
	} {
		CopyPath(t, filepath.Join(sourceRoot, rel), filepath.Join(root, rel))
	}
	return root
}

func EnvWithOverrides(t *testing.T, overrides map[string]string) []string {
	t.Helper()

	env := os.Environ()
	for key, value := range overrides {
		prefix := key + "="
		replaced := false
		for i, entry := range env {
			if strings.HasPrefix(entry, prefix) {
				env[i] = prefix + value
				replaced = true
				break
			}
		}
		if !replaced {
			env = append(env, prefix+value)
		}
	}
	return env
}

func InstallerEnv(t *testing.T, overrides map[string]string) []string {
	t.Helper()
	InitializeInstallerCaches(t)

	if overrides == nil {
		overrides = map[string]string{}
	}
	if _, ok := overrides["GOCACHE"]; !ok {
		overrides["GOCACHE"] = installerGoCache
	}
	// The fixture's temporary HOME would otherwise hide the modules we just downloaded.
	if _, ok := overrides["GOMODCACHE"]; !ok {
		overrides["GOMODCACHE"] = installerModuleCache
	}
	return EnvWithOverrides(t, overrides)
}

func InitializeInstallerCaches(t *testing.T) {
	t.Helper()

	if testing.Short() {
		t.Skip("install-dev-harness smoke test skipped in short mode")
	}

	initializeSharedInstallerCaches()
	if installerCacheErr != nil {
		t.Fatalf("initialize shared installer caches: %v", installerCacheErr)
	}
}

func InstallerPath(t *testing.T, extraDirs ...string) string {
	t.Helper()
	InitializeInstallerCaches(t)

	return smokePath(os.Getenv("PATH"), extraDirs)
}

func ReleaseSmokePath(t *testing.T, extraToolPaths ...string) string {
	t.Helper()

	goPath, err := exec.LookPath("go")
	if err != nil {
		t.Fatalf("find go on PATH: %v", err)
	}
	toolPaths := []string{goPath}
	toolPaths = append(toolPaths, extraToolPaths...)

	return ReleaseSmokePathFromToolPaths(os.Getenv("PATH"), toolPaths...)
}

func ReleaseSmokePathFromToolPaths(currentPath string, toolPaths ...string) string {
	dirs := make([]string, 0, len(toolPaths))
	for _, toolPath := range toolPaths {
		dirs = append(dirs, filepath.Dir(toolPath))
	}
	return smokePath(currentPath, dirs)
}

func smokePath(currentPath string, extraDirs []string) string {
	var dirs []string
	seen := make(map[string]bool)
	addDir := func(dir string) {
		if dir == "" || seen[dir] {
			return
		}
		seen[dir] = true
		dirs = append(dirs, dir)
	}

	for _, dir := range extraDirs {
		addDir(dir)
	}
	for _, dir := range filepath.SplitList(currentPath) {
		addDir(dir)
	}
	addDir("/usr/bin")
	addDir("/bin")
	addDir("/usr/sbin")
	addDir("/sbin")

	return strings.Join(dirs, string(os.PathListSeparator))
}

func GitHeadCommit(t *testing.T, repoRoot string) string {
	t.Helper()

	commit, err := repoHeadCommit(repoRoot)
	if err != nil {
		t.Fatalf("%v", err)
	}
	return commit
}

func RequireVersionField(t *testing.T, output, field string) string {
	t.Helper()

	var payload map[string]any
	if err := json.Unmarshal([]byte(output), &payload); err != nil {
		t.Fatalf("expected JSON version output: %v\noutput:\n%s", err, output)
	}
	value, ok := payload[field]
	if !ok {
		t.Fatalf("expected version field %q in output:\n%s", field, output)
	}
	switch typed := value.(type) {
	case string:
		if typed == "" {
			t.Fatalf("expected version field %q to be non-empty\noutput:\n%s", field, output)
		}
		return typed
	case bool:
		return fmt.Sprintf("%t", typed)
	default:
		return fmt.Sprint(typed)
	}
}

func RequireSubstringOrder(t *testing.T, haystack, first, second string) {
	t.Helper()
	firstIndex := strings.Index(haystack, first)
	if firstIndex < 0 {
		t.Fatalf("expected workflow to contain %q", first)
	}
	secondIndex := strings.Index(haystack, second)
	if secondIndex < 0 {
		t.Fatalf("expected workflow to contain %q", second)
	}
	if firstIndex > secondIndex {
		t.Fatalf("expected %q to appear before %q", first, second)
	}
}

var (
	installerCacheOnce   sync.Once
	installerGoCache     string
	installerModuleCache string
	installerCacheErr    error
)

func initializeSharedInstallerCaches() {
	installerCacheOnce.Do(func() {
		installerGoCache, installerCacheErr = os.MkdirTemp("", "easyharness-install-smoke-cache-*")
		if installerCacheErr != nil {
			return
		}
		cache, err := runOutputWithTimeout(repoRoot(), "go", "env", "GOMODCACHE")
		if err != nil {
			installerCacheErr = fmt.Errorf("locate Go module cache: %w", err)
			return
		}
		installerModuleCache = strings.TrimSpace(cache)
		if _, err := runOutputWithTimeout(repoRoot(), "go", "mod", "download"); err != nil {
			installerCacheErr = fmt.Errorf("warm installer Go module cache: %w", err)
		}
	})
}

func WriteFixtureFile(t *testing.T, path, contents string, mode os.FileMode) {
	t.Helper()
	if err := os.WriteFile(path, []byte(contents), mode); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func CopyPath(t *testing.T, src, dst string) {
	t.Helper()

	info, err := os.Stat(src)
	if err != nil {
		t.Fatalf("stat %s: %v", src, err)
	}

	if info.IsDir() {
		if err := os.MkdirAll(dst, info.Mode().Perm()); err != nil {
			t.Fatalf("mkdir %s: %v", dst, err)
		}
		entries, err := os.ReadDir(src)
		if err != nil {
			t.Fatalf("read dir %s: %v", src, err)
		}
		for _, entry := range entries {
			CopyPath(t, filepath.Join(src, entry.Name()), filepath.Join(dst, entry.Name()))
		}
		return
	}

	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		t.Fatalf("mkdir parent for %s: %v", dst, err)
	}

	in, err := os.Open(src)
	if err != nil {
		t.Fatalf("open %s: %v", src, err)
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, info.Mode().Perm())
	if err != nil {
		t.Fatalf("create %s: %v", dst, err)
	}
	defer out.Close()

	if _, err := out.ReadFrom(in); err != nil {
		t.Fatalf("copy %s to %s: %v", src, dst, err)
	}
}

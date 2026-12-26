package support

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestFixtureEnvIsolatesGitHubUnlessExplicitlyRequested(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires a POSIX shell")
	}
	bin := t.TempDir()
	WriteFixtureFile(t, filepath.Join(bin, "gh"), "#!/bin/sh\necho fixture-gh\n", 0o755)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	// Use a shell so command lookup happens on the child's PATH.
	offline := RunCommand(t, bin, fixtureEnv(t, nil), "/bin/sh", "-c", "gh --version")
	if offline.ExitCode == 0 || offline.Stdout != "" {
		t.Fatalf("fixture used the ambient gh: %+v", offline)
	}
	explicit := RunCommand(t, bin, fixtureEnv(t, []string{"PATH=" + bin}), "/bin/sh", "-c", "gh --version")
	if explicit.ExitCode != 0 || explicit.Stdout != "fixture-gh\n" {
		t.Fatalf("fixture ignored the explicit gh: %+v", explicit)
	}
}

package install

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/catu-ai/easyharness/internal/repoconfig"
	versioninfo "github.com/catu-ai/easyharness/internal/version"
)

func testService(root string) Service {
	return Service{
		Workdir: root,
		Version: versioninfo.Info{Version: "v9.9.9", Mode: "release"},
		LookupEnv: func(key string) (string, bool) {
			return "", false
		},
		UserHomeDir: func() (string, error) {
			return filepath.Join(root, "home"), nil
		},
	}
}

func TestInitCreatesManagedInstructionsAndSkills(t *testing.T) {
	root := t.TempDir()

	result := testService(root).Init(Options{})
	if !result.OK {
		t.Fatalf("expected init success, got %#v", result)
	}

	agentsPath := filepath.Join(root, "AGENTS.md")
	agentsData, err := os.ReadFile(agentsPath)
	if err != nil {
		t.Fatalf("read AGENTS.md: %v", err)
	}
	agentsBody := string(agentsData)
	if !strings.Contains(agentsBody, `<!-- easyharness:begin version="v9.9.9" -->`) {
		t.Fatalf("expected versioned managed marker, got:\n%s", agentsBody)
	}
	if !strings.Contains(agentsBody, ".agents/skills") {
		t.Fatalf("expected default repo skills path in managed block, got:\n%s", agentsBody)
	}

	skillData, err := os.ReadFile(filepath.Join(root, ".agents/skills/harness-discovery/SKILL.md"))
	if err != nil {
		t.Fatalf("read managed skill: %v", err)
	}
	skillBody := string(skillData)
	if !strings.Contains(skillBody, "easyharness-managed: \"true\"") {
		t.Fatalf("expected managed metadata in skill frontmatter, got:\n%s", skillBody)
	}
	if !strings.Contains(skillBody, "easyharness-version: v9.9.9") {
		t.Fatalf("expected version metadata in skill frontmatter, got:\n%s", skillBody)
	}

	configData, err := os.ReadFile(filepath.Join(root, ".harness/config.yaml"))
	if err != nil {
		t.Fatalf("read repo config: %v", err)
	}
	if string(configData) != repoconfig.DefaultContent {
		t.Fatalf("expected canonical repo config, got:\n%s", configData)
	}
}

func TestInitPreservesExistingRepoConfigAndWarnsWhenInvalid(t *testing.T) {
	root := t.TempDir()
	configPath := filepath.Join(root, ".harness/config.yaml")
	if err := os.MkdirAll(filepath.Dir(configPath), 0o755); err != nil {
		t.Fatalf("mkdir config dir: %v", err)
	}
	if err := os.WriteFile(configPath, []byte("version: 2\n"), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	result := testService(root).Init(Options{})
	if !result.OK {
		t.Fatalf("expected init success despite invalid config, got %#v", result)
	}
	if len(result.Warnings) == 0 || !strings.Contains(strings.Join(result.Warnings, "\n"), "unsupported version 2") {
		t.Fatalf("expected invalid-config warning, got %#v", result.Warnings)
	}
	configData, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("read config: %v", err)
	}
	if string(configData) != "version: 2\n" {
		t.Fatalf("expected existing config to be preserved, got:\n%s", configData)
	}
}

func TestInitConfigCreatesCanonicalConfig(t *testing.T) {
	root := t.TempDir()

	result := testService(root).InitConfig(Options{})
	if !result.OK {
		t.Fatalf("expected config init success, got %#v", result)
	}
	if result.Command != "repo config init" || result.Resource != ResourceConfig {
		t.Fatalf("unexpected config init payload: %#v", result)
	}
	configData, err := os.ReadFile(filepath.Join(root, ".harness/config.yaml"))
	if err != nil {
		t.Fatalf("read repo config: %v", err)
	}
	if string(configData) != repoconfig.DefaultContent {
		t.Fatalf("expected canonical repo config, got:\n%s", configData)
	}
}

func TestRefreshConfigCreatesMissingConfig(t *testing.T) {
	root := t.TempDir()

	result := testService(root).RefreshConfig(Options{})
	if !result.OK {
		t.Fatalf("expected config refresh success, got %#v", result)
	}
	if result.Command != "repo config refresh" || result.Resource != ResourceConfig || result.Operation != OperationRefresh {
		t.Fatalf("unexpected config refresh payload: %#v", result)
	}
	if len(result.Actions) != 1 || result.Actions[0].Kind != ActionCreate {
		t.Fatalf("expected create action, got %#v", result.Actions)
	}
	configData, err := os.ReadFile(filepath.Join(root, ".harness/config.yaml"))
	if err != nil {
		t.Fatalf("read repo config: %v", err)
	}
	if string(configData) != repoconfig.DefaultContent {
		t.Fatalf("expected canonical repo config, got:\n%s", configData)
	}
}

func TestRefreshConfigUpdatesOldDefaultConfig(t *testing.T) {
	root := t.TempDir()
	configPath := filepath.Join(root, ".harness/config.yaml")
	if err := os.MkdirAll(filepath.Dir(configPath), 0o755); err != nil {
		t.Fatalf("mkdir config dir: %v", err)
	}
	if err := os.WriteFile(configPath, []byte("version: 1\n"), 0o644); err != nil {
		t.Fatalf("write old config: %v", err)
	}

	result := testService(root).RefreshConfig(Options{})
	if !result.OK {
		t.Fatalf("expected config refresh success, got %#v", result)
	}
	if len(result.Actions) != 1 || result.Actions[0].Kind != ActionUpdate {
		t.Fatalf("expected update action, got %#v", result.Actions)
	}
	configData, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("read repo config: %v", err)
	}
	if string(configData) != repoconfig.DefaultContent {
		t.Fatalf("expected refreshed canonical repo config, got:\n%s", configData)
	}
}

func TestRefreshConfigPreservesCustomPathRoots(t *testing.T) {
	root := t.TempDir()
	configPath := filepath.Join(root, ".harness/config.yaml")
	if err := os.MkdirAll(filepath.Dir(configPath), 0o755); err != nil {
		t.Fatalf("mkdir config dir: %v", err)
	}
	if err := os.WriteFile(configPath, []byte(`version: 1
paths:
  plans:
    active: workflow/plans/open
  local_runtime: tmp/harness-runtime
`), 0o644); err != nil {
		t.Fatalf("write custom config: %v", err)
	}

	result := testService(root).RefreshConfig(Options{})
	if !result.OK {
		t.Fatalf("expected config refresh success, got %#v", result)
	}
	if len(result.Actions) != 1 || result.Actions[0].Kind != ActionUpdate {
		t.Fatalf("expected update action, got %#v", result.Actions)
	}
	configData, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("read repo config: %v", err)
	}
	want := `version: 1
paths:
  plans:
    active: workflow/plans/open
    archived: docs/plans/archived
  local_runtime: tmp/harness-runtime
`
	if string(configData) != want {
		t.Fatalf("expected custom repo config values preserved, got:\n%s", configData)
	}
}

func TestRefreshConfigNoopsWhenAlreadyCanonical(t *testing.T) {
	root := t.TempDir()
	configPath := filepath.Join(root, ".harness/config.yaml")
	if err := os.MkdirAll(filepath.Dir(configPath), 0o755); err != nil {
		t.Fatalf("mkdir config dir: %v", err)
	}
	if err := os.WriteFile(configPath, []byte(repoconfig.DefaultContent), 0o644); err != nil {
		t.Fatalf("write canonical config: %v", err)
	}

	result := testService(root).RefreshConfig(Options{})
	if !result.OK {
		t.Fatalf("expected config refresh success, got %#v", result)
	}
	if len(result.Actions) != 1 || result.Actions[0].Kind != ActionNoop {
		t.Fatalf("expected noop action, got %#v", result.Actions)
	}
}

func TestRefreshConfigRejectsInvalidConfigWithoutOverwrite(t *testing.T) {
	root := t.TempDir()
	configPath := filepath.Join(root, ".harness/config.yaml")
	if err := os.MkdirAll(filepath.Dir(configPath), 0o755); err != nil {
		t.Fatalf("mkdir config dir: %v", err)
	}
	if err := os.WriteFile(configPath, []byte("version: 2\n"), 0o644); err != nil {
		t.Fatalf("write invalid config: %v", err)
	}

	result := testService(root).RefreshConfig(Options{})
	if result.OK {
		t.Fatalf("expected config refresh failure, got %#v", result)
	}
	if len(result.Errors) == 0 || !strings.Contains(result.Errors[0].Message, "unsupported version 2") {
		t.Fatalf("expected unsupported version error, got %#v", result.Errors)
	}
	configData, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("read repo config: %v", err)
	}
	if string(configData) != "version: 2\n" {
		t.Fatalf("expected invalid config to remain untouched, got:\n%s", configData)
	}
}

func TestPlanConfigRefreshDiffUpdatesCommentedOutOfOrderConfigWithoutWriting(t *testing.T) {
	root := t.TempDir()
	configPath := filepath.Join(root, ".harness/config.yaml")
	if err := os.MkdirAll(filepath.Dir(configPath), 0o755); err != nil {
		t.Fatalf("mkdir config dir: %v", err)
	}
	original := `# keep my local note
paths:
  local_runtime: tmp/harness-runtime
  plans:
    archived: workflow/plans/done
    active: workflow/plans/open
version: 1
`
	if err := os.WriteFile(configPath, []byte(original), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	diff, errs := testService(root).PlanConfigRefreshDiff()
	if len(errs) != 0 {
		t.Fatalf("expected diff planning success, got %#v", errs)
	}
	for _, want := range []string{
		"--- a/.harness/config.yaml",
		"+++ b/.harness/config.yaml",
		"-# keep my local note",
		"-    archived: workflow/plans/done",
		"+    active: workflow/plans/open",
		"+    archived: workflow/plans/done",
		"\n   local_runtime: tmp/harness-runtime\n",
	} {
		if !strings.Contains(diff, want) {
			t.Fatalf("expected diff to contain %q, got:\n%s", want, diff)
		}
	}
	configData, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("read config: %v", err)
	}
	if string(configData) != original {
		t.Fatalf("expected diff preview to leave config untouched, got:\n%s", configData)
	}
}

func TestPlanConfigRefreshDiffCreatesMissingConfigWithoutWriting(t *testing.T) {
	root := t.TempDir()
	configPath := filepath.Join(root, ".harness/config.yaml")

	diff, errs := testService(root).PlanConfigRefreshDiff()
	if len(errs) != 0 {
		t.Fatalf("expected diff planning success, got %#v", errs)
	}
	for _, want := range []string{
		"--- /dev/null",
		"+++ b/.harness/config.yaml",
		"+version: 1",
		"+# Optional path roots. Omit this block to use the built-in defaults.",
	} {
		if !strings.Contains(diff, want) {
			t.Fatalf("expected diff to contain %q, got:\n%s", want, diff)
		}
	}
	if _, err := os.Stat(configPath); !os.IsNotExist(err) {
		t.Fatalf("expected diff preview to leave config absent, got err=%v", err)
	}
}

func TestPlanConfigRefreshDiffNoopsWhenAlreadyCanonical(t *testing.T) {
	root := t.TempDir()
	configPath := filepath.Join(root, ".harness/config.yaml")
	if err := os.MkdirAll(filepath.Dir(configPath), 0o755); err != nil {
		t.Fatalf("mkdir config dir: %v", err)
	}
	if err := os.WriteFile(configPath, []byte(repoconfig.DefaultContent), 0o644); err != nil {
		t.Fatalf("write canonical config: %v", err)
	}

	diff, errs := testService(root).PlanConfigRefreshDiff()
	if len(errs) != 0 {
		t.Fatalf("expected diff planning success, got %#v", errs)
	}
	if diff != "" {
		t.Fatalf("expected empty diff for canonical config, got:\n%s", diff)
	}
}

func TestPlanConfigRefreshDiffRejectsInvalidConfigWithoutOverwrite(t *testing.T) {
	root := t.TempDir()
	configPath := filepath.Join(root, ".harness/config.yaml")
	if err := os.MkdirAll(filepath.Dir(configPath), 0o755); err != nil {
		t.Fatalf("mkdir config dir: %v", err)
	}
	if err := os.WriteFile(configPath, []byte("version: 2\n"), 0o644); err != nil {
		t.Fatalf("write invalid config: %v", err)
	}

	diff, errs := testService(root).PlanConfigRefreshDiff()
	if diff != "" {
		t.Fatalf("expected no diff for invalid config, got:\n%s", diff)
	}
	if len(errs) == 0 || !strings.Contains(errs[0].Message, "unsupported version 2") {
		t.Fatalf("expected unsupported version error, got %#v", errs)
	}
	configData, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("read config: %v", err)
	}
	if string(configData) != "version: 2\n" {
		t.Fatalf("expected invalid config to remain untouched, got:\n%s", configData)
	}
}

func TestInitConfigDryRunDoesNotWrite(t *testing.T) {
	root := t.TempDir()

	result := testService(root).InitConfig(Options{DryRun: true})
	if !result.OK {
		t.Fatalf("expected config init dry-run success, got %#v", result)
	}
	if _, err := os.Stat(filepath.Join(root, ".harness/config.yaml")); !os.IsNotExist(err) {
		t.Fatalf("expected dry-run to leave config absent, got err=%v", err)
	}
}

func TestInitConfigRejectsObstructedHarnessDirectory(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, ".harness"), []byte("not a directory"), 0o644); err != nil {
		t.Fatalf("write obstructing .harness file: %v", err)
	}

	result := testService(root).InitConfig(Options{})
	if result.OK {
		t.Fatalf("expected obstructed config init to fail, got %#v", result)
	}
	if len(result.Errors) == 0 || !strings.Contains(result.Errors[0].Message, "inspect repo config target") {
		t.Fatalf("expected inspect error, got %#v", result.Errors)
	}
}

func TestInitConfigRejectsConfigDirectory(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".harness/config.yaml"), 0o755); err != nil {
		t.Fatalf("mkdir config directory: %v", err)
	}

	result := testService(root).InitConfig(Options{})
	if result.OK {
		t.Fatalf("expected config directory init to fail, got %#v", result)
	}
	if len(result.Errors) == 0 || !strings.Contains(result.Errors[0].Message, "repo config target is a directory") {
		t.Fatalf("expected directory error, got %#v", result.Errors)
	}
}

func TestRepoSkillsAndInstructionsSurfaceInvalidConfigWarnings(t *testing.T) {
	root := t.TempDir()
	configPath := filepath.Join(root, ".harness/config.yaml")
	if err := os.MkdirAll(filepath.Dir(configPath), 0o755); err != nil {
		t.Fatalf("mkdir config dir: %v", err)
	}
	if err := os.WriteFile(configPath, []byte("version: 2\n"), 0o644); err != nil {
		t.Fatalf("write invalid config: %v", err)
	}
	svc := testService(root)

	skills, _ := svc.Manage(ResourceSkills, OperationInstall, Options{DryRun: true}, false)
	if !skills.OK {
		t.Fatalf("expected skills install dry-run success, got %#v", skills)
	}
	if len(skills.Warnings) == 0 || !strings.Contains(strings.Join(skills.Warnings, "\n"), "unsupported version 2") {
		t.Fatalf("expected skills invalid-config warning, got %#v", skills.Warnings)
	}

	instructions, _ := svc.Manage(ResourceInstructions, OperationInstall, Options{DryRun: true}, false)
	if !instructions.OK {
		t.Fatalf("expected instructions install dry-run success, got %#v", instructions)
	}
	if len(instructions.Warnings) == 0 || !strings.Contains(strings.Join(instructions.Warnings, "\n"), "unsupported version 2") {
		t.Fatalf("expected instructions invalid-config warning, got %#v", instructions.Warnings)
	}
}

func TestUserScopeSkillsAndInstructionsIgnoreRepoConfigWarnings(t *testing.T) {
	root := t.TempDir()
	configPath := filepath.Join(root, ".harness/config.yaml")
	if err := os.MkdirAll(filepath.Dir(configPath), 0o755); err != nil {
		t.Fatalf("mkdir config dir: %v", err)
	}
	if err := os.WriteFile(configPath, []byte("version: 2\n"), 0o644); err != nil {
		t.Fatalf("write invalid config: %v", err)
	}
	svc := testService(root)

	skills, _ := svc.Manage(ResourceSkills, OperationInstall, Options{Scope: ScopeUser, DryRun: true}, false)
	if !skills.OK {
		t.Fatalf("expected user-scope skills install dry-run success, got %#v", skills)
	}
	if len(skills.Warnings) != 0 {
		t.Fatalf("expected user-scope skills to ignore repo config warnings, got %#v", skills.Warnings)
	}

	instructions, _ := svc.Manage(ResourceInstructions, OperationInstall, Options{Scope: ScopeUser, DryRun: true}, false)
	if !instructions.OK {
		t.Fatalf("expected user-scope instructions install dry-run success, got %#v", instructions)
	}
	if len(instructions.Warnings) != 0 {
		t.Fatalf("expected user-scope instructions to ignore repo config warnings, got %#v", instructions.Warnings)
	}
}

func TestInitRefreshesManagedBlockWithoutTouchingUserContent(t *testing.T) {
	root := t.TempDir()
	original := strings.Join([]string{
		"# AGENTS.md",
		"",
		"User-owned intro.",
		"",
		"<!-- easyharness:begin -->",
		"old managed content",
		"<!-- easyharness:end -->",
		"",
		"User-owned footer.",
		"",
	}, "\n")
	if err := os.WriteFile(filepath.Join(root, "AGENTS.md"), []byte(original), 0o644); err != nil {
		t.Fatalf("write AGENTS.md: %v", err)
	}

	result := testService(root).Init(Options{})
	if !result.OK {
		t.Fatalf("expected init success, got %#v", result)
	}

	data, err := os.ReadFile(filepath.Join(root, "AGENTS.md"))
	if err != nil {
		t.Fatalf("read AGENTS.md: %v", err)
	}
	rendered := string(data)
	if !strings.Contains(rendered, "User-owned intro.") || !strings.Contains(rendered, "User-owned footer.") {
		t.Fatalf("expected user content to survive, got:\n%s", rendered)
	}
	if strings.Contains(rendered, "old managed content") {
		t.Fatalf("expected managed block refresh, got:\n%s", rendered)
	}
	if strings.Count(rendered, "<!-- easyharness:begin") != 1 || strings.Count(rendered, "<!-- easyharness:end -->") != 1 {
		t.Fatalf("expected exactly one managed block, got:\n%s", rendered)
	}
}

func TestInspectRepoBootstrapDriftIgnoresAbsentManagedAssets(t *testing.T) {
	root := t.TempDir()

	drift, err := testService(root).InspectRepoBootstrapDrift("codex")
	if err != nil {
		t.Fatalf("InspectRepoBootstrapDrift: %v", err)
	}
	if drift.ManagedAssetsPresent {
		t.Fatalf("expected absent repo bootstrap assets to stay untracked, got %#v", drift)
	}
	if drift.Stale() {
		t.Fatalf("expected absent repo bootstrap assets to avoid stale drift, got %#v", drift)
	}
}

func TestInspectRepoBootstrapDriftReportsManagedAssetsAsFreshAfterInit(t *testing.T) {
	root := t.TempDir()
	svc := testService(root)
	if result := svc.Init(Options{}); !result.OK {
		t.Fatalf("init failed: %#v", result)
	}

	drift, err := svc.InspectRepoBootstrapDrift("codex")
	if err != nil {
		t.Fatalf("InspectRepoBootstrapDrift: %v", err)
	}
	if !drift.ManagedAssetsPresent {
		t.Fatalf("expected init-installed assets to count as managed, got %#v", drift)
	}
	if drift.Stale() {
		t.Fatalf("expected init-installed assets to be fresh, got %#v", drift)
	}
}

func TestInspectRepoBootstrapDriftReportsStaleManagedInstructionsAndSkills(t *testing.T) {
	root := t.TempDir()
	svc := testService(root)
	if result := svc.Init(Options{}); !result.OK {
		t.Fatalf("init failed: %#v", result)
	}

	agentsPath := filepath.Join(root, "AGENTS.md")
	agentsData, err := os.ReadFile(agentsPath)
	if err != nil {
		t.Fatalf("read AGENTS.md: %v", err)
	}
	staleAgents := strings.Replace(string(agentsData), `<!-- easyharness:begin version="`, `<!-- easyharness:begin version="stale-`, 1)
	if err := os.WriteFile(agentsPath, []byte(staleAgents), 0o644); err != nil {
		t.Fatalf("write stale AGENTS.md: %v", err)
	}

	skillPath := filepath.Join(root, ".agents/skills/harness-discovery/SKILL.md")
	skillData, err := os.ReadFile(skillPath)
	if err != nil {
		t.Fatalf("read skill: %v", err)
	}
	staleSkill := strings.Replace(string(skillData), "easyharness-version:", "easyharness-version: stale-", 1)
	if err := os.WriteFile(skillPath, []byte(staleSkill), 0o644); err != nil {
		t.Fatalf("write stale skill: %v", err)
	}

	drift, err := svc.InspectRepoBootstrapDrift("codex")
	if err != nil {
		t.Fatalf("InspectRepoBootstrapDrift: %v", err)
	}
	if !drift.ManagedAssetsPresent {
		t.Fatalf("expected stale managed assets to still count as present, got %#v", drift)
	}
	if !drift.InstructionsStale {
		t.Fatalf("expected stale managed block to be reported, got %#v", drift)
	}
	if len(drift.StaleManagedSkillPackages) != 1 || drift.StaleManagedSkillPackages[0] != "harness-discovery" {
		t.Fatalf("expected stale harness-discovery package, got %#v", drift)
	}
}

func TestInspectRepoBootstrapDriftReportsUnexpectedManagedSkillPackages(t *testing.T) {
	root := t.TempDir()
	svc := testService(root)
	if result, _ := svc.Manage(ResourceSkills, OperationInstall, Options{}, false); !result.OK {
		t.Fatalf("install skills failed: %#v", result)
	}

	extraRoot := filepath.Join(root, ".agents/skills/custom-managed")
	if err := os.MkdirAll(extraRoot, 0o755); err != nil {
		t.Fatalf("mkdir extra managed skill: %v", err)
	}
	extraBody := strings.Join([]string{
		"---",
		"name: custom-managed",
		"description: Unexpected managed skill for drift detection.",
		"metadata:",
		"  easyharness-managed: \"true\"",
		"  easyharness-version: v9.9.9",
		"---",
		"",
		"# Custom",
		"",
	}, "\n")
	if err := os.WriteFile(filepath.Join(extraRoot, "SKILL.md"), []byte(extraBody), 0o644); err != nil {
		t.Fatalf("write extra managed skill: %v", err)
	}

	drift, err := svc.InspectRepoBootstrapDrift("codex")
	if err != nil {
		t.Fatalf("InspectRepoBootstrapDrift: %v", err)
	}
	if len(drift.ExtraManagedSkillPackages) != 1 || drift.ExtraManagedSkillPackages[0] != "custom-managed" {
		t.Fatalf("expected unexpected managed skill package to surface, got %#v", drift)
	}
}

func TestInspectRepoBootstrapDriftReportsMissingPackageFromInstalledManagedSet(t *testing.T) {
	root := t.TempDir()
	svc := testService(root)
	if result, _ := svc.Manage(ResourceSkills, OperationInstall, Options{}, false); !result.OK {
		t.Fatalf("install skills failed: %#v", result)
	}
	if err := os.RemoveAll(filepath.Join(root, ".agents/skills/harness-plan")); err != nil {
		t.Fatalf("remove managed package: %v", err)
	}

	drift, err := svc.InspectRepoBootstrapDrift("codex")
	if err != nil {
		t.Fatalf("InspectRepoBootstrapDrift: %v", err)
	}
	if len(drift.MissingManagedSkillPackages) != 1 || drift.MissingManagedSkillPackages[0] != "harness-plan" {
		t.Fatalf("expected missing harness-plan package, got %#v", drift)
	}
}

func TestInstallSkillsRejectsNonManagedConflicts(t *testing.T) {
	root := t.TempDir()
	conflictPath := filepath.Join(root, ".agents/skills/harness-discovery/SKILL.md")
	if err := os.MkdirAll(filepath.Dir(conflictPath), 0o755); err != nil {
		t.Fatalf("mkdir conflict skill dir: %v", err)
	}
	conflictBody := strings.Join([]string{
		"---",
		"name: harness-discovery",
		"description: Custom user-owned skill.",
		"---",
		"",
		"# Custom",
		"",
	}, "\n")
	if err := os.WriteFile(conflictPath, []byte(conflictBody), 0o644); err != nil {
		t.Fatalf("write conflict skill: %v", err)
	}

	result, _ := testService(root).Manage(ResourceSkills, OperationInstall, Options{}, false)
	if result.OK {
		t.Fatalf("expected managed conflict failure, got %#v", result)
	}
	if len(result.Errors) == 0 {
		t.Fatalf("expected conflict errors, got %#v", result)
	}
}

func TestUninstallSkillsRemovesManagedPackagesButLeavesCustomOnes(t *testing.T) {
	root := t.TempDir()
	svc := testService(root)
	if result, _ := svc.Manage(ResourceSkills, OperationInstall, Options{}, false); !result.OK {
		t.Fatalf("install skills failed: %#v", result)
	}

	customPath := filepath.Join(root, ".agents/skills/custom/SKILL.md")
	if err := os.MkdirAll(filepath.Dir(customPath), 0o755); err != nil {
		t.Fatalf("mkdir custom skill dir: %v", err)
	}
	customBody := strings.Join([]string{
		"---",
		"name: custom",
		"description: User-owned custom skill.",
		"---",
		"",
		"# Custom",
		"",
	}, "\n")
	if err := os.WriteFile(customPath, []byte(customBody), 0o644); err != nil {
		t.Fatalf("write custom skill: %v", err)
	}

	result, _ := svc.Manage(ResourceSkills, OperationUninstall, Options{}, false)
	if !result.OK {
		t.Fatalf("expected uninstall success, got %#v", result)
	}

	if _, err := os.Stat(filepath.Join(root, ".agents/skills/harness-discovery/SKILL.md")); !os.IsNotExist(err) {
		t.Fatalf("expected managed skill removal, err=%v", err)
	}
	if _, err := os.Stat(customPath); err != nil {
		t.Fatalf("expected custom skill to survive, err=%v", err)
	}
}

func TestUninstallInstructionsDeletesFileWhenOnlyManagedContentRemains(t *testing.T) {
	root := t.TempDir()
	svc := testService(root)
	if result, _ := svc.Manage(ResourceInstructions, OperationInstall, Options{}, false); !result.OK {
		t.Fatalf("install instructions failed: %#v", result)
	}

	result, _ := svc.Manage(ResourceInstructions, OperationUninstall, Options{}, false)
	if !result.OK {
		t.Fatalf("expected uninstall instructions success, got %#v", result)
	}
	if _, err := os.Stat(filepath.Join(root, "AGENTS.md")); !os.IsNotExist(err) {
		t.Fatalf("expected AGENTS.md deletion, err=%v", err)
	}
	if info, err := os.Stat(root); err != nil || !info.IsDir() {
		t.Fatalf("expected containing directory to survive, err=%v info=%v", err, info)
	}
}

func TestUninstallInstructionsPreservesUserContentAroundManagedBlock(t *testing.T) {
	root := t.TempDir()
	svc := testService(root)
	if result, _ := svc.Manage(ResourceInstructions, OperationInstall, Options{}, false); !result.OK {
		t.Fatalf("install instructions failed: %#v", result)
	}

	agentsPath := filepath.Join(root, "AGENTS.md")
	installed, err := os.ReadFile(agentsPath)
	if err != nil {
		t.Fatalf("read installed AGENTS.md: %v", err)
	}
	customized := strings.Join([]string{
		"# AGENTS.md",
		"",
		"User-owned intro.",
		"",
		strings.TrimSpace(string(installed)),
		"",
		"User-owned footer.",
		"",
	}, "\n")
	if err := os.WriteFile(agentsPath, []byte(customized), 0o644); err != nil {
		t.Fatalf("write mixed-content AGENTS.md: %v", err)
	}

	result, _ := svc.Manage(ResourceInstructions, OperationUninstall, Options{}, false)
	if !result.OK {
		t.Fatalf("expected uninstall instructions success, got %#v", result)
	}

	rendered, err := os.ReadFile(agentsPath)
	if err != nil {
		t.Fatalf("read preserved AGENTS.md: %v", err)
	}
	body := string(rendered)
	if !strings.Contains(body, "User-owned intro.") || !strings.Contains(body, "User-owned footer.") {
		t.Fatalf("expected user content to survive, got:\n%s", body)
	}
	if strings.Contains(body, "<!-- easyharness:begin") || strings.Contains(body, "<!-- easyharness:end -->") {
		t.Fatalf("expected managed block removal, got:\n%s", body)
	}
}

func TestInstallInstructionsDryRunDoesNotWrite(t *testing.T) {
	root := t.TempDir()

	result, _ := testService(root).Manage(ResourceInstructions, OperationInstall, Options{DryRun: true}, false)
	if !result.OK {
		t.Fatalf("expected dry-run success, got %#v", result)
	}
	if result.Mode != "dry_run" {
		t.Fatalf("expected dry_run mode, got %#v", result)
	}
	if _, err := os.Stat(filepath.Join(root, "AGENTS.md")); !os.IsNotExist(err) {
		t.Fatalf("expected dry-run to avoid writing AGENTS.md, err=%v", err)
	}
}

func TestInstallSkillsRejectsExistingUnmanagedDirectoryWithoutSkillFile(t *testing.T) {
	root := t.TempDir()
	conflictFile := filepath.Join(root, ".agents/skills/harness-discovery/custom.txt")
	if err := os.MkdirAll(filepath.Dir(conflictFile), 0o755); err != nil {
		t.Fatalf("mkdir unmanaged dir: %v", err)
	}
	if err := os.WriteFile(conflictFile, []byte("custom"), 0o644); err != nil {
		t.Fatalf("write unmanaged file: %v", err)
	}

	result, _ := testService(root).Manage(ResourceSkills, OperationInstall, Options{}, false)
	if result.OK {
		t.Fatalf("expected unmanaged-directory conflict, got %#v", result)
	}
}

func TestSkillsUserScopeUsesCodexHomeAndUninstallsManagedPackages(t *testing.T) {
	root := t.TempDir()
	svc := testService(root)

	installResult, _ := svc.Manage(ResourceSkills, OperationInstall, Options{Scope: ScopeUser}, false)
	if !installResult.OK {
		t.Fatalf("user-scope install failed: %#v", installResult)
	}
	userSkill := filepath.Join(root, "home/.codex/skills/harness-discovery/SKILL.md")
	if _, err := os.Stat(userSkill); err != nil {
		t.Fatalf("expected user-scope skill install, err=%v", err)
	}

	uninstallResult, _ := svc.Manage(ResourceSkills, OperationUninstall, Options{Scope: ScopeUser}, false)
	if !uninstallResult.OK {
		t.Fatalf("user-scope uninstall failed: %#v", uninstallResult)
	}
	if _, err := os.Stat(userSkill); !os.IsNotExist(err) {
		t.Fatalf("expected managed user-scope skill removal, err=%v", err)
	}
}

func TestSkillsUserScopeRejectsNonManagedConflicts(t *testing.T) {
	root := t.TempDir()
	conflictPath := filepath.Join(root, "home/.codex/skills/harness-discovery/SKILL.md")
	if err := os.MkdirAll(filepath.Dir(conflictPath), 0o755); err != nil {
		t.Fatalf("mkdir user-scope conflict skill dir: %v", err)
	}
	conflictBody := strings.Join([]string{
		"---",
		"name: harness-discovery",
		"description: User-owned user-scope skill.",
		"---",
		"",
		"# Custom",
		"",
	}, "\n")
	if err := os.WriteFile(conflictPath, []byte(conflictBody), 0o644); err != nil {
		t.Fatalf("write user-scope conflict skill: %v", err)
	}

	result, _ := testService(root).Manage(ResourceSkills, OperationInstall, Options{Scope: ScopeUser}, false)
	if result.OK {
		t.Fatalf("expected user-scope conflict failure, got %#v", result)
	}
}

func TestInstructionsUserScopeUsesCodexHomeAndUninstallsManagedBlock(t *testing.T) {
	root := t.TempDir()
	svc := testService(root)

	installResult, _ := svc.Manage(ResourceInstructions, OperationInstall, Options{Scope: ScopeUser}, false)
	if !installResult.OK {
		t.Fatalf("user-scope instructions install failed: %#v", installResult)
	}
	userAgents := filepath.Join(root, "home/.codex/AGENTS.md")
	data, err := os.ReadFile(userAgents)
	if err != nil {
		t.Fatalf("read user-scope AGENTS.md: %v", err)
	}
	if !strings.Contains(string(data), `<!-- easyharness:begin version="v9.9.9" -->`) {
		t.Fatalf("expected versioned managed block, got:\n%s", data)
	}

	uninstallResult, _ := svc.Manage(ResourceInstructions, OperationUninstall, Options{Scope: ScopeUser}, false)
	if !uninstallResult.OK {
		t.Fatalf("user-scope instructions uninstall failed: %#v", uninstallResult)
	}
	if _, err := os.Stat(userAgents); !os.IsNotExist(err) {
		t.Fatalf("expected managed user-scope instructions removal, err=%v", err)
	}
	if info, err := os.Stat(filepath.Join(root, "home/.codex")); err != nil || !info.IsDir() {
		t.Fatalf("expected CODEX_HOME directory to survive, err=%v info=%v", err, info)
	}
}

func TestInstructionsUserScopePreservesUserOwnedContent(t *testing.T) {
	root := t.TempDir()
	svc := testService(root)
	userAgents := filepath.Join(root, "home/.codex/AGENTS.md")
	if err := os.MkdirAll(filepath.Dir(userAgents), 0o755); err != nil {
		t.Fatalf("mkdir user-scope AGENTS parent: %v", err)
	}
	initial := strings.Join([]string{
		"# AGENTS.md",
		"",
		"User-owned intro.",
		"",
		"User-owned footer.",
		"",
	}, "\n")
	if err := os.WriteFile(userAgents, []byte(initial), 0o644); err != nil {
		t.Fatalf("write user-owned AGENTS.md: %v", err)
	}

	installResult, _ := svc.Manage(ResourceInstructions, OperationInstall, Options{Scope: ScopeUser}, false)
	if !installResult.OK {
		t.Fatalf("user-scope instructions install failed: %#v", installResult)
	}
	uninstallResult, _ := svc.Manage(ResourceInstructions, OperationUninstall, Options{Scope: ScopeUser}, false)
	if !uninstallResult.OK {
		t.Fatalf("user-scope instructions uninstall failed: %#v", uninstallResult)
	}

	rendered, err := os.ReadFile(userAgents)
	if err != nil {
		t.Fatalf("read preserved user-scope AGENTS.md: %v", err)
	}
	body := string(rendered)
	if !strings.Contains(body, "User-owned intro.") || !strings.Contains(body, "User-owned footer.") {
		t.Fatalf("expected user-owned instructions to survive, got:\n%s", body)
	}
	if strings.Contains(body, "<!-- easyharness:begin") || strings.Contains(body, "<!-- easyharness:end -->") {
		t.Fatalf("expected managed block removal, got:\n%s", body)
	}
}

func TestInstallSkillsRefreshesLegacyManagedSkillWithCRLFLineEndings(t *testing.T) {
	root := t.TempDir()
	svc := testService(root)
	if result, _ := svc.Manage(ResourceSkills, OperationInstall, Options{}, false); !result.OK {
		t.Fatalf("initial install failed: %#v", result)
	}

	skillPath := filepath.Join(root, ".agents/skills/harness-discovery/SKILL.md")
	managed, err := os.ReadFile(skillPath)
	if err != nil {
		t.Fatalf("read managed skill: %v", err)
	}
	legacy, err := stripManagedSkillMetadata(string(managed))
	if err != nil {
		t.Fatalf("strip managed metadata: %v", err)
	}
	legacy = strings.ReplaceAll(legacy, "\n", "\r\n")
	if err := os.WriteFile(skillPath, []byte(legacy), 0o644); err != nil {
		t.Fatalf("write CRLF legacy skill: %v", err)
	}

	result, _ := svc.Manage(ResourceSkills, OperationInstall, Options{}, false)
	if !result.OK {
		t.Fatalf("refresh install failed: %#v", result)
	}

	refreshed, err := os.ReadFile(skillPath)
	if err != nil {
		t.Fatalf("read refreshed skill: %v", err)
	}
	if !strings.Contains(string(refreshed), "easyharness-managed: \"true\"") {
		t.Fatalf("expected refreshed managed metadata, got:\n%s", refreshed)
	}
}

func TestCustomAgentErrorsNameFlagsAcceptedByTheCommand(t *testing.T) {
	svc := testService(t.TempDir())
	opts := Options{Agent: "claude", DryRun: true}
	check := func(result Result, flag string) {
		t.Helper()
		if result.OK || len(result.Errors) != 1 || !strings.Contains(result.Errors[0].Message, " "+flag+" ") {
			t.Fatalf("expected guidance for %s, got %#v", flag, result)
		}
	}
	check(svc.Init(opts), "--instructions-file")
	instructions, _ := svc.Manage(ResourceInstructions, OperationInstall, opts, false)
	check(instructions, "--file")
	opts.InstructionsFile = "CLAUDE.md"
	check(svc.Init(opts), "--skills-dir")
	instructions, _ = svc.Manage(ResourceInstructions, OperationInstall, opts, false)
	check(instructions, "--dir")
	skills, _ := svc.Manage(ResourceSkills, OperationInstall, opts, false)
	check(skills, "--dir")
}

func TestInitSupportsExplicitOverrideTargetsForUnknownAgents(t *testing.T) {
	root := t.TempDir()
	result := testService(root).Init(Options{
		Agent:            "claude",
		SkillsDir:        ".claude/skills",
		InstructionsFile: "CLAUDE.md",
	})
	if !result.OK {
		t.Fatalf("expected explicit override init success, got %#v", result)
	}
	if _, err := os.Stat(filepath.Join(root, "CLAUDE.md")); err != nil {
		t.Fatalf("expected explicit instructions file, err=%v", err)
	}
	if _, err := os.Stat(filepath.Join(root, ".claude/skills/harness-discovery/SKILL.md")); err != nil {
		t.Fatalf("expected explicit skills dir install, err=%v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "AGENTS.md")); !os.IsNotExist(err) {
		t.Fatalf("expected default repo instructions target to remain untouched, err=%v", err)
	}
	if _, err := os.Stat(filepath.Join(root, ".agents/skills")); !os.IsNotExist(err) {
		t.Fatalf("expected default repo skills target to remain untouched, err=%v", err)
	}
}

func TestInitRefreshesVersionMarkersAcrossVersionChanges(t *testing.T) {
	root := t.TempDir()
	first := testService(root)
	if result := first.Init(Options{}); !result.OK {
		t.Fatalf("initial init failed: %#v", result)
	}

	second := testService(root)
	second.Version = versioninfo.Info{Version: "v10.0.0", Mode: "release"}
	if result := second.Init(Options{}); !result.OK {
		t.Fatalf("refresh init failed: %#v", result)
	}

	agentsData, err := os.ReadFile(filepath.Join(root, "AGENTS.md"))
	if err != nil {
		t.Fatalf("read AGENTS.md after refresh: %v", err)
	}
	if !strings.Contains(string(agentsData), `<!-- easyharness:begin version="v10.0.0" -->`) {
		t.Fatalf("expected refreshed block version marker, got:\n%s", agentsData)
	}

	skillData, err := os.ReadFile(filepath.Join(root, ".agents/skills/harness-discovery/SKILL.md"))
	if err != nil {
		t.Fatalf("read skill after refresh: %v", err)
	}
	if !strings.Contains(string(skillData), "easyharness-version: v10.0.0") {
		t.Fatalf("expected refreshed skill metadata version, got:\n%s", skillData)
	}
}

func TestInitUsesStableDevVersionMarkerAcrossCommitChanges(t *testing.T) {
	root := t.TempDir()

	first := testService(root)
	first.Version = versioninfo.Info{Mode: "dev", Commit: "abc123"}
	if result := first.Init(Options{}); !result.OK {
		t.Fatalf("initial dev init failed: %#v", result)
	}

	second := testService(root)
	second.Version = versioninfo.Info{Mode: "dev", Commit: "def456"}
	result := second.Init(Options{})
	if !result.OK {
		t.Fatalf("repeat dev init failed: %#v", result)
	}
	for _, action := range result.Actions {
		if action.Kind != ActionNoop {
			t.Fatalf("expected stable dev marker to avoid churn, got %#v", result.Actions)
		}
	}

	agentsData, err := os.ReadFile(filepath.Join(root, "AGENTS.md"))
	if err != nil {
		t.Fatalf("read AGENTS.md after dev init: %v", err)
	}
	if !strings.Contains(string(agentsData), `<!-- easyharness:begin version="dev" -->`) {
		t.Fatalf("expected stable dev instructions marker, got:\n%s", agentsData)
	}

	skillData, err := os.ReadFile(filepath.Join(root, ".agents/skills/harness-discovery/SKILL.md"))
	if err != nil {
		t.Fatalf("read skill after dev init: %v", err)
	}
	if !strings.Contains(string(skillData), "easyharness-version: dev") {
		t.Fatalf("expected stable dev skill marker, got:\n%s", skillData)
	}
}

func TestInitUsesStableDevVersionMarkerWhenDevBuildHasVersion(t *testing.T) {
	root := t.TempDir()

	first := testService(root)
	first.Version = versioninfo.Info{Mode: "dev", Commit: "before"}
	if result := first.Init(Options{}); !result.OK {
		t.Fatalf("initial dev init failed: %#v", result)
	}

	second := testService(root)
	second.Version = versioninfo.Info{Version: "v0.2.5-dev", Mode: "dev", Commit: "abc123"}
	result := second.Init(Options{})
	if !result.OK {
		t.Fatalf("repeat dev init failed: %#v", result)
	}
	for _, action := range result.Actions {
		if action.Kind != ActionNoop {
			t.Fatalf("expected dev build version to avoid marker churn, got %#v", result.Actions)
		}
	}

	agentsData, err := os.ReadFile(filepath.Join(root, "AGENTS.md"))
	if err != nil {
		t.Fatalf("read AGENTS.md after dev init: %v", err)
	}
	if strings.Contains(string(agentsData), `version="v0.2.5-dev"`) {
		t.Fatalf("expected dev instructions marker to stay stable, got:\n%s", agentsData)
	}
	if !strings.Contains(string(agentsData), `<!-- easyharness:begin version="dev" -->`) {
		t.Fatalf("expected dev instructions marker, got:\n%s", agentsData)
	}

	skillData, err := os.ReadFile(filepath.Join(root, ".agents/skills/harness-discovery/SKILL.md"))
	if err != nil {
		t.Fatalf("read skill after dev init: %v", err)
	}
	if strings.Contains(string(skillData), "easyharness-version: v0.2.5-dev") {
		t.Fatalf("expected dev skill marker to stay stable, got:\n%s", skillData)
	}
	if !strings.Contains(string(skillData), "easyharness-version: dev") {
		t.Fatalf("expected dev skill marker, got:\n%s", skillData)
	}
}

func TestDiffRejectsDanglingParent(t *testing.T) {
	root := t.TempDir()
	if err := os.Symlink("absent", filepath.Join(root, "linked")); err != nil {
		t.Fatal(err)
	}
	opts := Options{InstructionsFile: "linked/sub/AGENTS.md", SkillsDir: "linked/sub/skills"}
	for _, resource := range []string{ResourceInstructions, ResourceSkills} {
		result, diff := testService(root).Manage(resource, OperationInstall, opts, true)
		if result.OK || diff != "" || result.Mode != "dry_run" {
			t.Fatalf("expected failed preview under a dangling link, got %#v and %q", result, diff)
		}
	}
}

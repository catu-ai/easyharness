package install

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInitRejectsBlockedTargetsBeforeWriting(t *testing.T) {
	for _, tc := range []struct {
		link, resource string
		opts           Options
	}{
		{".agents/skills", ResourceSkills, Options{}},
		{"shared", ResourceSkills, Options{SkillsDir: "shared/sub/skills"}},
		{"notes", ResourceInstructions, Options{InstructionsFile: "notes/sub/AGENTS.md"}},
		{".harness", ResourceConfig, Options{}},
		{".harness/config.yaml", ResourceConfig, Options{}},
	} {
		t.Run(tc.link, func(t *testing.T) {
			root := t.TempDir()
			service := testService(root)
			link := filepath.Join(root, tc.link)
			if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink("missing", link); err != nil {
				t.Fatal(err)
			}
			agents := filepath.Join(root, "AGENTS.md")
			if err := os.WriteFile(agents, []byte("user notes"), 0o644); err != nil {
				t.Fatal(err)
			}

			for _, dryRun := range []bool{true, false} {
				opts := tc.opts
				opts.DryRun = dryRun
				var single Result
				if tc.resource == ResourceConfig {
					single = service.InitConfig(opts)
				} else {
					single, _ = service.Manage(tc.resource, OperationInstall, opts, false)
				}
				combined := service.Init(opts)
				for _, result := range []Result{single, combined} {
					if result.OK || len(result.Actions) != 0 || len(result.Errors) != 1 || result.Errors[0].Path == "" {
						t.Fatalf("expected a target error and no actions: %+v", result)
					}
				}
				if single.Errors[0] != combined.Errors[0] {
					t.Fatalf("different target errors: %v and %v", single.Errors, combined.Errors)
				}
			}
			if tc.resource == ResourceConfig {
				if diff, errs := service.PlanConfigRefreshDiff(); diff != "" || len(errs) == 0 {
					t.Fatalf("unexpected config preview: %q, %v", diff, errs)
				}
				if result := service.RefreshConfig(Options{}); result.OK || len(result.Actions) != 0 {
					t.Fatalf("expected refresh failure: %+v", result)
				}
			}
			if data, err := os.ReadFile(agents); err != nil || string(data) != "user notes" {
				t.Fatalf("changed instructions: %q, %v", data, err)
			}
			for _, path := range []string{".agents/skills/harness-plan/SKILL.md", ".harness/config.yaml", filepath.Join(filepath.Dir(tc.link), "missing")} {
				if _, err := os.Stat(filepath.Join(root, path)); !os.IsNotExist(err) {
					t.Fatalf("unexpected write to %s: %v", path, err)
				}
			}
		})
	}
}

func TestInitRejectsConflictingOverrides(t *testing.T) {
	for _, opts := range []Options{
		{InstructionsFile: ".agents/skills"},
		{InstructionsFile: ".agents/skills/harness-plan/SKILL.md"},
		{InstructionsFile: ".agents/skills/harness-plan/AGENTS.md"},
		{InstructionsFile: ".harness/config.yaml"},
		{SkillsDir: ".harness/config.yaml/sub"},
	} {
		root := t.TempDir()
		for _, dryRun := range []bool{true, false} {
			opts.DryRun = dryRun
			result := testService(root).Init(opts)
			if result.OK || len(result.Errors) == 0 || len(result.Actions) != 0 {
				t.Fatalf("expected conflict for %+v, got %+v", opts, result)
			}
		}
		if entries, err := os.ReadDir(root); err != nil || len(entries) != 0 {
			t.Fatalf("expected empty root, got %v, %v", entries, err)
		}
	}
}

func TestInitRejectsLinkedConfigOverlappingInstructions(t *testing.T) {
	root := t.TempDir()
	config := filepath.Join(root, ".harness", "config.yaml")
	if err := os.Mkdir(filepath.Dir(config), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../AGENTS.md", config); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "AGENTS.md"), []byte("version: 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, dryRun := range []bool{true, false} {
		result := testService(root).Init(Options{DryRun: dryRun})
		if result.OK || len(result.Actions) != 0 || len(result.Errors) == 0 {
			t.Fatalf("expected config conflict: %+v", result)
		}
	}
	if data, err := os.ReadFile(config); err != nil || string(data) != "version: 1\n" {
		t.Fatalf("changed linked config: %q, %v", data, err)
	}
}

func TestInitUsesSharedSkillsDirectory(t *testing.T) {
	root, shared := t.TempDir(), t.TempDir()
	link := filepath.Join(root, ".agents", "skills")
	if err := os.Mkdir(filepath.Dir(link), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(shared, link); err != nil {
		t.Fatal(err)
	}
	notes := filepath.Join(shared, "notes")
	if err := os.WriteFile(notes, []byte("private"), 0o644); err != nil {
		t.Fatal(err)
	}

	service := testService(root)
	for _, target := range []string{"harness-plan", "harness-plan/SKILL.md", "harness-plan/AGENTS.md"} {
		for _, dryRun := range []bool{true, false} {
			result := service.Init(Options{InstructionsFile: filepath.Join(shared, target), DryRun: dryRun})
			if result.OK || len(result.Actions) != 0 || len(result.Errors) == 0 {
				t.Fatalf("expected conflict for %s through shared root: %+v", target, result)
			}
		}
	}
	if entries, err := os.ReadDir(shared); err != nil || len(entries) != 1 {
		t.Fatalf("unexpected writes under shared root: %v, %v", entries, err)
	}
	if preview := service.Init(Options{DryRun: true}); !preview.OK || len(preview.Actions) == 0 {
		t.Fatalf("preview: %+v", preview)
	}
	skill := filepath.Join(shared, "harness-plan", "SKILL.md")
	if _, err := os.Stat(skill); !os.IsNotExist(err) {
		t.Fatalf("preview wrote to shared directory: %v", err)
	}
	if result := service.Init(Options{}); !result.OK {
		t.Fatalf("apply: %+v", result)
	}
	if _, err := os.Stat(skill); err != nil {
		t.Fatal(err)
	}
	again := service.Init(Options{})
	if !again.OK || len(again.Actions) == 0 {
		t.Fatalf("second init: %+v", again)
	}
	for _, action := range again.Actions {
		if action.Kind != ActionNoop {
			t.Fatalf("unexpected change on second init: %+v", action)
		}
	}
	if got, err := os.Readlink(link); err != nil || got != shared {
		t.Fatalf("changed shared link: %q, %v", got, err)
	}
	if data, err := os.ReadFile(notes); err != nil || string(data) != "private" {
		t.Fatalf("changed shared notes: %q, %v", data, err)
	}
}

func TestWriteFailureReportsOnlyCompletedChanges(t *testing.T) {
	root := t.TempDir()
	service := testService(root)
	// A directory appears at the second file after planning.
	first, blocked, last := filepath.Join(root, "first"), filepath.Join(root, "blocked"), filepath.Join(root, "last")
	writes := []plannedWrite{
		{path: first, kind: ActionCreate, content: []byte("saved")},
		{path: filepath.Join(root, "unchanged"), kind: ActionNoop},
		{path: filepath.Join(root, "vanished"), kind: ActionDelete, pruneTo: root},
		{path: blocked, kind: ActionCreate},
		{path: last, kind: ActionCreate},
	}
	if err := os.Mkdir(blocked, 0o755); err != nil {
		t.Fatal(err)
	}
	result := service.runWrites("repo init", ResourceBootstrap, OperationInstall, ScopeRepo, defaultAgent, false, writes, nil)
	if result.OK || len(result.Errors) != 1 || result.Errors[0].Path != "blocked" {
		t.Fatalf("expected failure at blocked: %+v", result)
	}
	if len(result.Actions) != 1 || result.Actions[0].Path != "first" || result.Actions[0].Kind != ActionCreate {
		t.Fatalf("unexpected completed actions: %+v", result.Actions)
	}
	if data, err := os.ReadFile(first); err != nil || string(data) != "saved" {
		t.Fatalf("missing completed write: %q, %v", data, err)
	}
	if _, err := os.Stat(last); !os.IsNotExist(err) {
		t.Fatalf("unexpected write after failure: %v", err)
	}
}

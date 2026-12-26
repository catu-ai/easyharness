package e2e_test

import (
	"os"
	"strings"
	"testing"

	"github.com/catu-ai/easyharness/tests/support"
)

func TestPublishedReviewCoverageWithBuiltBinary(t *testing.T) {
	for _, scenario := range []string{"remote change", "replacement PR", "missing head", "missing base", "base sync", "overlap"} {
		t.Run(scenario, func(t *testing.T) {
			w := support.NewWorkspace(t)
			git := func(args ...string) string { return runReviewGit(t, w.Root, args...) }
			base := w.CommitAll(t, "base")
			git("checkout", "-qb", "feature")
			const plan = "docs/plans/active/2026-03-23-published-coverage.md"
			support.RequireSuccess(t, support.Run(t, w.Root, "plan", "template", "--title", publishHandoffPlanTitle, "--output", plan))
			support.RewritePlanPreservingFrontmatter(t, w.Path(plan), publishHandoffPlanTitle, publishHandoffPlanBody())
			w.WriteFile(t, "feature.txt", []byte("reviewed\n"))
			drivePlanToArchivedPublishNode(t, w, w.Path(plan), publishStepOneTitle, publishStepTwoTitle)
			head := w.CommitAll(t, "archive")
			pr := "https://github.com/org/repo/pull/99"
			publish := func() {
				submitEvidence(t, w, "publish", "tmp/publish.json", map[string]any{
					"status": "recorded", "pr_url": pr, "commit": head,
				})
			}
			publish()
			bin := t.TempDir()
			support.WriteFixtureFile(t, bin+"/gh", `#!/bin/sh
case "$1 $2" in
"pr view") echo "{\"url\":\"$3\",\"state\":\"OPEN\",\"mergeStateStatus\":\"CLEAN\",\"mergeable\":\"MERGEABLE\",\"headRefName\":\"feature\",\"headRefOid\":\"$PR_HEAD\",\"baseRefName\":\"main\",\"baseRefOid\":\"$PR_BASE\"}";;
"pr checks") if [ "$CI_MODE" = manual ]; then echo 'no checks reported' >&2; exit 1; fi
             echo '[{"name":"build","bucket":"pass","state":"SUCCESS"}]';;
"api "*) [ "$COMPARE" = unavailable ] && exit 1
         echo '{"behind_by":0}';;
*) exit 2;;
esac
`, 0o755)
			ci, comparison := "hosted", "available"
			if scenario == "base sync" {
				ci = "manual"
				submitEvidence(t, w, "ci", "tmp/ci.json", map[string]any{"status": "success", "provider": "manual"})
			}
			run := func(args ...string) support.Result {
				t.Helper()
				r := support.RunWithOptions(t, support.RunOptions{Workdir: w.Root, Args: args, Env: []string{
					"PATH=" + bin + ":" + os.Getenv("PATH"), "PR_HEAD=" + head, "PR_BASE=" + base, "CI_MODE=" + ci, "COMPARE=" + comparison,
				}})
				support.RequireSuccess(t, r)
				return r
			}
			run("evidence", "refresh")
			assertNode(t, runStatus(t, w.Root), "execution/finalize/await_merge")

			wantPath, wantDetail := "review.coverage", "product.go"
			switch scenario {
			case "remote change":
				git("checkout", "-qb", "other")
				w.WriteFile(t, "product.go", []byte("package product\n"))
				head = w.CommitAll(t, "remote-only product change")
				git("checkout", "-q", "feature")
				comparison = "unavailable"
				assertHandoffAdvice(t, run("status"), "harness evidence submit --kind sync")
				comparison = "available"
			case "replacement PR":
				pr = "https://github.com/org/repo/pull/100"
				publish()
				wantPath, wantDetail = "evidence.sync", "PR URL"
			case "missing head":
				head = strings.Repeat("f", 40)
				wantPath, wantDetail = "review.commit", head
			case "missing base":
				base = strings.Repeat("e", 40)
				wantPath, wantDetail = "review.commit", base
			case "base sync", "overlap":
				git("checkout", "-qb", "upstream", base)
				if scenario == "overlap" {
					w.WriteFile(t, "feature.txt", []byte("reviewed\n"))
					wantDetail = "feature.txt"
				} else {
					w.WriteFile(t, "README", []byte("unrelated\n"))
				}
				base = w.CommitAll(t, "advance base")
				git("checkout", "-q", "feature")
				git("merge", "--no-edit", "upstream")
				head = git("rev-parse", "HEAD")
			}

			before := run("status")
			assertHandoffAdvice(t, before, "harness evidence refresh")
			if scenario == "remote change" {
				assertNode(t, support.RequireJSONResult[statusResult](t, before), "execution/finalize/await_merge")
			}
			if scenario != "replacement PR" {
				support.RequireFileMissing(t, w.Path(".local/harness/plans/2026-03-23-published-coverage/evidence/sync/sync-002.json"))
				support.RequireFileMissing(t, w.Path(".local/harness/plans/2026-03-23-published-coverage/evidence/ci/ci-002.json"))
				run("evidence", "refresh")
			}
			after := run("status")
			snap := support.RequireJSONResult[statusResult](t, after)
			land := support.Run(t, w.Root, "land", "--pr", pr, "--commit", head)
			if scenario == "base sync" {
				assertNode(t, snap, "execution/finalize/await_merge")
				support.RequireContains(t, after.Stdout, "Verify separate human authorization")
				support.RequireSuccess(t, land)
				return
			}
			assertNode(t, snap, "execution/finalize/publish")
			if len(snap.Blockers) != 1 || snap.Blockers[0].Path != wantPath {
				t.Fatalf("unexpected blockers: %#v", snap.Blockers)
			}
			support.RequireContains(t, snap.Blockers[0].Message, wantDetail)
			support.RequireExitCode(t, land, 1)
			failure := support.RequireJSONResult[struct{ Errors []commandError }](t, land)
			if len(failure.Errors) != 1 || failure.Errors[0] != snap.Blockers[0] {
				t.Fatalf("land disagrees with status: %v vs %v", failure.Errors, snap.Blockers)
			}
			if wantPath == "review.commit" {
				assertHandoffAdvice(t, after, "fetch")
			} else if wantPath == "review.coverage" {
				assertHandoffAdvice(t, after, "harness reopen --mode finalize-fix")
			}
		})
	}
}

func assertHandoffAdvice(t *testing.T, r support.Result, want string) {
	t.Helper()
	support.RequireContains(t, r.Stdout, want)
	for _, cue := range []string{"ready for a merge decision", "Verify separate human authorization", "harness land --pr", "harness reopen"} {
		if strings.Contains(r.Stdout, cue) && !strings.Contains(want, cue) {
			t.Fatalf("unexpected %q with %q guidance: %s", cue, want, r.Stdout)
		}
	}
}

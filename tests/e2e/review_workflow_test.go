package e2e_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/catu-ai/easyharness/tests/support"
)

const (
	reviewWorkflowTitle = "Review Workflow Plan"
	stepOneTitle        = "Build the candidate"
	stepTwoTitle        = "Validate the integrated workflow"
)

func TestReviewWorkflowWithBuiltBinary(t *testing.T) {
	workspace, _, planStem := prepareFinalizeReviewFixture(t)

	preReview := runStatus(t, workspace.Root)
	assertNode(t, preReview, "execution/finalize/review")
	if preReview.Facts.StepCompleted != 2 || preReview.Facts.StepTotal != 2 || preReview.Facts.AcceptanceCompleted != 2 || preReview.Facts.AcceptanceTotal != 2 {
		t.Fatalf("expected compact plan progress facts, got %#v", preReview.Facts)
	}

	full := startReviewRound(t, workspace, false)
	if !strings.HasSuffix(full.Artifacts.RoundID, "-full") {
		t.Fatalf("expected mandatory initial full review, got %#v", full)
	}
	if full.Artifacts.Reviewer.ReviewFocus == "" {
		t.Fatalf("expected plan-scoped Review Focus in reviewer handoff, got %#v", full.Artifacts.Reviewer)
	}
	manifest := support.ReadJSONFile[reviewManifest](t, reviewRoundArtifactPath(workspace.Root, planStem, full.Artifacts.RoundID, "manifest.json"))
	if manifest.Kind != "full" || manifest.ReviewedHeadSHA != full.Artifacts.ReviewedHeadSHA || manifest.ReviewFocus == "" {
		t.Fatalf("unexpected full review manifest: %#v", manifest)
	}
	generatedSubmissionPath := full.Artifacts.Reviewer.SubmissionPath
	generatedSubmission := support.ReadJSONFile[map[string]any](t, generatedSubmissionPath)
	generatedSubmission["summary"] = "One candidate defect remains."
	generatedSubmission["findings"] = []map[string]any{{
		"area": "review-lifecycle", "severity": "important", "title": "Repair the candidate", "details": "The complete candidate needs a narrow repair.",
	}}
	editedSubmission, err := json.MarshalIndent(generatedSubmission, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	editedSubmission = append(editedSubmission, '\n')
	if err := os.WriteFile(generatedSubmissionPath, editedSubmission, 0o644); err != nil {
		t.Fatal(err)
	}

	blockedCommand := support.Run(t, workspace.Root, "review", "submit", "--round", full.Artifacts.RoundID, "--by", "integrated-reviewer", "--input", generatedSubmissionPath)
	support.RequireSuccess(t, blockedCommand)
	blocked := support.RequireJSONResult[submitResult](t, blockedCommand)
	if blocked.Review.Decision != "changes_requested" || len(blocked.Review.BlockingFindings) != 1 {
		t.Fatalf("expected blocking submission to decide the round immediately, got %#v", blocked)
	}
	assertNode(t, runStatus(t, workspace.Root), "execution/finalize/fix")

	workspace.WriteFile(t, "candidate/narrow-fix.txt", []byte("fixed\n"))
	delta := startReviewRound(t, workspace, false)
	if !strings.HasSuffix(delta.Artifacts.RoundID, "-delta") {
		t.Fatalf("expected inferred linked delta after a narrow repair, got %#v", delta)
	}
	if delta.Artifacts.AnchorSHA != full.Artifacts.ReviewedHeadSHA || delta.Artifacts.ParentRoundID != full.Artifacts.RoundID {
		t.Fatalf("expected delta handoff anchored to the full review, got %#v", delta.Artifacts)
	}
	findings := delta.Artifacts.UnresolvedBlockingFindings
	if len(findings) != 1 || findings[0].FindingID != blocked.Review.BlockingFindings[0].FindingID || findings[0].Details != "The complete candidate needs a narrow repair." {
		t.Fatalf("expected outstanding finding details in the delta handoff, got %#v", findings)
	}

	passing := submitReview(t, workspace, delta, "integrated-reviewer", "The narrow repair closes the finding.", nil, []map[string]any{{
		"finding_id": findings[0].FindingID, "status": "resolved", "details": "The committed repair removes the defect.",
	}})
	if passing.Review.Decision != "pass" || len(passing.Review.UnresolvedFindingIDs) != 0 {
		t.Fatalf("expected linked repair submission to complete coverage, got %#v", passing)
	}
	assertNode(t, runStatus(t, workspace.Root), "execution/finalize/archive")
}

func TestReviewHandoffRejectsMatchingRoundInAnotherWorktree(t *testing.T) {
	other, _, stem := prepareFinalizeReviewFixture(t)
	otherRound := startReviewRound(t, other, false)
	root := filepath.Join(t.TempDir(), "reviewer's worktree")
	runReviewGit(t, other.Root, "worktree", "add", "--detach", root, "HEAD")
	support.RequireSuccess(t, support.Run(t, root, "execute", "start"))
	assigned := startReviewRound(t, &support.Workspace{Root: root}, false)
	if assigned.Artifacts.RoundID != otherRound.Artifacts.RoundID || assigned.Artifacts.ReviewedHeadSHA != otherRound.Artifacts.ReviewedHeadSHA {
		t.Fatal("fixture must have matching round IDs and commits")
	}

	path := assigned.Artifacts.Reviewer.SubmissionPath
	support.WriteFixtureFile(t, path, `{"summary":"Ready for archive."}`, 0o644)
	status := runStatus(t, root)
	if status.Artifacts.ReviewSubmissionPath != path || len(status.NextAction) == 0 || status.NextAction[0].Command == nil {
		t.Fatalf("missing handoff in status: %#v", status)
	}
	command := *status.NextAction[0].Command
	support.RequireContains(t, assigned.Artifacts.Reviewer.Instructions, command)
	submit := func(dir string) (string, error) {
		cmd := exec.Command("sh", "-c", command)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "PATH="+filepath.Dir(support.BuildBinary(t))+string(os.PathListSeparator)+os.Getenv("PATH"))
		output, err := cmd.CombinedOutput()
		return string(output), err
	}

	// Both the edited input and the untouched local skeleton must survive.
	snapshot := map[string]string{}
	for _, round := range []reviewStartResult{assigned, otherRound} {
		dir := round.Artifacts.ProjectRoot
		for _, file := range []string{round.Artifacts.Reviewer.SubmissionPath, reviewRoundArtifactPath(dir, stem, round.Artifacts.RoundID, "ledger.json")} {
			data, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			snapshot[file] = string(data)
		}
	}
	output, err := submit(other.Root)
	if err == nil {
		t.Fatalf("accepted a misplaced submission: %s", output)
	}
	support.RequireContains(t, output, "worktree")
	support.RequireContains(t, output, "project_root")
	for file, before := range snapshot {
		if data, err := os.ReadFile(file); err != nil || string(data) != before {
			t.Fatalf("misplaced submission altered %s: %v", file, err)
		}
	}
	for _, dir := range []string{root, other.Root} {
		if runStatus(t, dir).Facts.ReviewStatus != "in_progress" {
			t.Fatalf("review no longer pending in %s", dir)
		}
		support.RequireFileMissing(t, reviewRoundArtifactPath(dir, stem, assigned.Artifacts.RoundID, "aggregate.json"))
	}
	if output, err := submit(root); err != nil {
		t.Fatalf("unchanged retry in assigned worktree failed: %v %s", err, output)
	}
	assertNode(t, runStatus(t, root), "execution/finalize/archive")
	if runStatus(t, other.Root).Facts.ReviewStatus != "in_progress" {
		t.Fatal("retry affected the other worktree")
	}
}

func TestReviewFullResetAndCandidateBoundaryWithBuiltBinary(t *testing.T) {
	workspace, _, _ := prepareFinalizeReviewFixture(t)

	workspace.WriteFile(t, "candidate/dirty.txt", []byte("dirty\n"))
	dirty := support.Run(t, workspace.Root, "review", "start")
	support.RequireExitCode(t, dirty, 1)
	os.Remove(workspace.Path("candidate/dirty.txt"))

	full := startReviewRound(t, workspace, false)
	blocked := submitReview(t, workspace, full, "integrated-reviewer", "Broad design work remains.", []map[string]any{{
		"area": "candidate-design", "severity": "blocker", "title": "Reset the design", "details": "The repair changes the candidate design broadly.",
	}}, nil)
	if blocked.Review.Decision != "changes_requested" {
		t.Fatalf("expected blocking full review, got %#v", blocked)
	}

	workspace.WriteFile(t, "candidate/broad-redesign.txt", []byte("redesigned\n"))
	reset := startReviewRound(t, workspace, true)
	if !strings.HasSuffix(reset.Artifacts.RoundID, "-full") {
		t.Fatalf("expected explicit --full to reset broad repair coverage, got %#v", reset)
	}

	workspace.WriteFile(t, "candidate/moved-after-review.txt", []byte("changed\n"))
	workspace.CommitAll(t, "move candidate after review start")
	path := reset.Artifacts.Reviewer.SubmissionPath
	support.WriteFixtureFile(t, path, `{"summary":"This stale judgment must not persist.","findings":[]}`, 0o644)
	changed := support.Run(t, workspace.Root, "review", "submit", "--round", reset.Artifacts.RoundID, "--by", "integrated-reviewer", "--input", path)
	support.RequireContains(t, changed.Stdout, "review.reviewed_head_sha")
	support.RequireExitCode(t, changed, 1)
}

func TestReviewRewrittenAncestryFallsBackToFullWithBuiltBinary(t *testing.T) {
	workspace, _, planStem := prepareFinalizeReviewFixture(t)
	workspace.CommitAll(t, "base fixture")
	workspace.WriteFile(t, "candidate/product.txt", []byte("candidate\n"))
	workspace.CommitAll(t, "candidate under review")

	full := startReviewRound(t, workspace, false)
	passing := submitReview(t, workspace, full, "integrated-reviewer", "The candidate passes.", nil, nil)
	if passing.Review.Decision != "pass" {
		t.Fatalf("expected initial full review to pass, got %#v", passing)
	}
	reviewedHead := full.Artifacts.ReviewedHeadSHA
	base := runReviewGit(t, workspace.Root, "rev-parse", reviewedHead+"^")
	runReviewGit(t, workspace.Root, "branch", "candidate", reviewedHead)
	runReviewGit(t, workspace.Root, "checkout", "-qb", "upstream", base)
	workspace.WriteFile(t, "upstream.txt", []byte("upstream\n"))
	runReviewGit(t, workspace.Root, "add", "upstream.txt")
	runReviewGit(t, workspace.Root, "commit", "-qm", "advance upstream")
	runReviewGit(t, workspace.Root, "checkout", "-q", "candidate")
	runReviewGit(t, workspace.Root, "rebase", "upstream")
	if runReviewGitExitCode(t, workspace.Root, "merge-base", "--is-ancestor", reviewedHead, "HEAD") == 0 {
		t.Fatal("test setup expected rebase to rewrite reviewed ancestry")
	}

	replacement := startReviewRound(t, workspace, false)
	if !strings.HasSuffix(replacement.Artifacts.RoundID, "-full") {
		t.Fatalf("expected rewritten ancestry to establish a full root, got %#v", replacement)
	}
	manifest := support.ReadJSONFile[reviewManifest](t, reviewRoundArtifactPath(workspace.Root, planStem, replacement.Artifacts.RoundID, "manifest.json"))
	if manifest.Kind != "full" || manifest.AnchorSHA != "" {
		t.Fatalf("unexpected replacement review manifest: %#v", manifest)
	}
}

func TestReviewAbortRecoveryWithBuiltBinary(t *testing.T) {
	workspace, _, planStem := prepareFinalizeReviewFixture(t)
	active := startReviewRound(t, workspace, false)

	abortCommand := support.Run(t, workspace.Root, "review", "abort", "--round", active.Artifacts.RoundID)
	support.RequireSuccess(t, abortCommand)
	support.RequireNoStderr(t, abortCommand)
	aborted := support.RequireJSONResult[struct {
		OK        bool              `json:"ok"`
		Command   string            `json:"command"`
		Artifacts map[string]string `json:"artifacts"`
	}](t, abortCommand)
	if !aborted.OK || aborted.Command != "review abort" ||
		aborted.Artifacts["round_id"] != active.Artifacts.RoundID ||
		aborted.Artifacts["project_root"] != active.Artifacts.ProjectRoot ||
		aborted.Artifacts["plan_path"] != active.Artifacts.PlanPath {
		t.Fatalf("unexpected abort result: %#v", aborted)
	}
	if _, present := aborted.Artifacts["ledger_path"]; present {
		t.Fatalf("unexpected internal ledger path in abort artifacts: %#v", aborted.Artifacts)
	}

	ledger := support.ReadJSONFile[struct {
		Assignments []struct {
			Status    string `json:"status"`
			AbortedAt string `json:"aborted_at"`
		} `json:"assignments"`
	}](t, reviewRoundArtifactPath(workspace.Root, planStem, active.Artifacts.RoundID, "ledger.json"))
	if len(ledger.Assignments) != 1 || ledger.Assignments[0].Status != "aborted" || ledger.Assignments[0].AbortedAt == "" {
		t.Fatalf("expected preserved aborted assignment history, got %#v", ledger)
	}

	status := runStatus(t, workspace.Root)
	assertNode(t, status, "execution/finalize/review")
	if status.Facts.ReviewStatus != "" {
		t.Fatalf("aborted round must not remain active, got %#v", status.Facts)
	}
	replacement := startReviewRound(t, workspace, false)
	if replacement.Artifacts.RoundID == active.Artifacts.RoundID || !strings.HasSuffix(replacement.Artifacts.RoundID, "-full") {
		t.Fatalf("expected a new full replacement round, got %#v", replacement)
	}

	completedAbort := support.Run(t, workspace.Root, "review", "abort", "--round", active.Artifacts.RoundID)
	support.RequireExitCode(t, completedAbort, 1)
}

func runReviewGit(t *testing.T, root string, args ...string) string {
	t.Helper()
	command := exec.Command("git", append([]string{"-C", root}, args...)...)
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, output)
	}
	return strings.TrimSpace(string(output))
}

func runReviewGitExitCode(t *testing.T, root string, args ...string) int {
	t.Helper()
	command := exec.Command("git", append([]string{"-C", root}, args...)...)
	err := command.Run()
	if err == nil {
		return 0
	}
	exit, ok := err.(*exec.ExitError)
	if !ok {
		t.Fatalf("git %s: %v", strings.Join(args, " "), err)
	}
	return exit.ExitCode()
}

func prepareFinalizeReviewFixture(t *testing.T) (*support.Workspace, string, string) {
	t.Helper()
	workspace := support.NewWorkspace(t)
	planRelPath := "docs/plans/active/2026-03-22-review-workflow.md"
	planPath := workspace.Path(planRelPath)
	template := support.Run(t, workspace.Root, "plan", "template", "--title", reviewWorkflowTitle, "--timestamp", "2026-03-22T00:00:00Z", "--source-type", "issue", "--source-ref", "#6", "--output", planRelPath)
	support.RequireSuccess(t, template)
	support.RewritePlanPreservingFrontmatter(t, planPath, reviewWorkflowTitle, reviewWorkflowPlanBody())
	support.ApprovePlan(t, planPath, "2026-03-22T00:05:00Z")
	support.RequireSuccess(t, support.Run(t, workspace.Root, "execute", "start"))
	support.CompleteStep(t, planPath, 1)
	support.CompleteStep(t, planPath, 2)
	support.CheckAllAcceptanceCriteria(t, planPath)
	return workspace, planPath, "2026-03-22-review-workflow"
}

func reviewWorkflowPlanBody() string {
	return compactPlanFixture(stepOneTitle, stepTwoTitle)
}

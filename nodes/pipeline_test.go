package main

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// fake records what each station was asked to do and answers from scripts.
type fake struct {
	plans   []Plan     // answered in order by Plan
	gates   []Decision // answered in order by Gate
	reviews []Review   // answered in order by Review
	merges  []error    // answered in order by Merge; nil once the list runs out
	noPR    bool       // Write opens no pull request

	planFeedback []string
	writes       []WriteReq
	gateCalls    int
	reviewCalls  int
	mergeCalls   int
}

func (f *fake) Plan(_ context.Context, _ Job, feedback string) (Plan, error) {
	f.planFeedback = append(f.planFeedback, feedback)
	p := f.plans[0]
	if len(f.plans) > 1 {
		f.plans = f.plans[1:]
	}
	return p, nil
}

func (f *fake) Gate(_ context.Context, _ Job, _ Plan) (Decision, error) {
	d := f.gates[f.gateCalls]
	f.gateCalls++
	return d, nil
}

func (f *fake) Write(_ context.Context, _ Job, w WriteReq) (Change, error) {
	f.writes = append(f.writes, w)
	if f.noPR {
		return Change{Summary: "could not do it"}, nil
	}
	return Change{PR: 7, URL: "https://github.com/o/r/pull/7"}, nil
}

func (f *fake) Review(_ context.Context, _ Job, _ Change, _ *Plan) (Review, error) {
	r := f.reviews[f.reviewCalls]
	f.reviewCalls++
	return r, nil
}

func (f *fake) Merge(_ context.Context, _ Job, _ Change) error {
	f.mergeCalls++
	if len(f.merges) >= f.mergeCalls {
		return f.merges[f.mergeCalls-1]
	}
	return nil
}

var job = Job{Repo: "o/r", Issue: 3}

func run(t *testing.T, p Pipeline, f *fake) Outcome {
	t.Helper()
	out, err := p.Run(context.Background(), f, job)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestSolveWritesThenMerges(t *testing.T) {
	f := &fake{}
	out := run(t, Solve, f)
	if !out.Merged || len(f.writes) != 1 || f.mergeCalls != 1 || f.reviewCalls != 0 || len(f.planFeedback) != 0 {
		t.Fatalf("got %+v, writes=%d merges=%d reviews=%d plans=%d", out, len(f.writes), f.mergeCalls, f.reviewCalls, len(f.planFeedback))
	}
}

func TestReviewChangesGoBackToTheSamePullRequest(t *testing.T) {
	f := &fake{reviews: []Review{{Approve: false, MustFix: []string{"handle empty input"}}, {Approve: true}}}
	out := run(t, SolveReviewed, f)
	if !out.Merged || len(f.writes) != 2 || len(out.Reviews) != 2 {
		t.Fatalf("got %+v, writes=%d", out, len(f.writes))
	}
	second := f.writes[1]
	if second.PR != 7 || !strings.Contains(second.Feedback, "handle empty input") {
		t.Fatalf("second write should fix PR 7 with the review, got %+v", second)
	}
}

func TestReviewerThatNeverApprovesStopsWithoutMerging(t *testing.T) {
	no := Review{Approve: false, MustFix: []string{"wrong"}}
	f := &fake{reviews: []Review{no, no, no}}
	out := run(t, SolveReviewed, f)
	if out.Merged || f.mergeCalls != 0 || out.Stage != "review" || len(f.writes) != SolveReviewed.Rounds {
		t.Fatalf("got %+v, writes=%d merges=%d", out, len(f.writes), f.mergeCalls)
	}
}

func TestCoderWithoutPullRequestStopsBeforeReview(t *testing.T) {
	f := &fake{noPR: true}
	out := run(t, SolveReviewed, f)
	if out.Merged || out.Stage != "write" || f.reviewCalls != 0 {
		t.Fatalf("got %+v", out)
	}
}

func TestPlanIsHandedToCoderAndReviewer(t *testing.T) {
	f := &fake{plans: []Plan{{Size: "small", Steps: []string{"add flag"}}}, reviews: []Review{{Approve: true}}}
	out := run(t, PlanBuild, f)
	if !out.Merged || f.writes[0].Plan == nil || f.writes[0].Plan.Steps[0] != "add flag" || f.gateCalls != 0 {
		t.Fatalf("got %+v writes=%+v gates=%d", out, f.writes, f.gateCalls)
	}
}

func TestGateAsksOnlyWhenThePlanIsBigOrRisky(t *testing.T) {
	f := &fake{plans: []Plan{{Size: "small"}}, reviews: []Review{{Approve: true}}}
	run(t, PlanGateBuild, f)
	if f.gateCalls != 0 {
		t.Fatalf("small safe plan should not ask a person, asked %d times", f.gateCalls)
	}

	f = &fake{plans: []Plan{{Size: "small", Risky: true}}, gates: []Decision{{Approved: true}}, reviews: []Review{{Approve: true}}}
	out := run(t, PlanGateBuild, f)
	if f.gateCalls != 1 || !out.Merged {
		t.Fatalf("risky plan should ask once and ship, asked %d, %+v", f.gateCalls, out)
	}
}

func TestGateAlwaysAsks(t *testing.T) {
	p := PlanGateBuild
	p.Gate = GateAlways
	f := &fake{plans: []Plan{{Size: "small"}}, gates: []Decision{{Approved: true}}, reviews: []Review{{Approve: true}}}
	run(t, p, f)
	if f.gateCalls != 1 {
		t.Fatalf("asked %d times", f.gateCalls)
	}
}

func TestRequestedChangesReplanWithTheFeedback(t *testing.T) {
	f := &fake{
		plans:   []Plan{{Size: "big"}, {Size: "big", Steps: []string{"smaller"}}},
		gates:   []Decision{{Feedback: "split the parser out"}, {Approved: true}},
		reviews: []Review{{Approve: true}},
	}
	out := run(t, PlanGateBuild, f)
	if !out.Merged || len(f.planFeedback) != 2 || f.planFeedback[1] != "split the parser out" {
		t.Fatalf("got %+v feedback=%q", out, f.planFeedback)
	}
	if f.writes[0].Plan.Steps[0] != "smaller" {
		t.Fatalf("coder should get the revised plan, got %+v", f.writes[0].Plan)
	}
}

func TestRejectedPlanWritesNothing(t *testing.T) {
	f := &fake{plans: []Plan{{Size: "big"}}, gates: []Decision{{Rejected: true, Feedback: "not now"}}}
	out := run(t, PlanGateBuild, f)
	if out.Merged || len(f.writes) != 0 || out.Stage != "plan" {
		t.Fatalf("got %+v writes=%d", out, len(f.writes))
	}
}

func TestFailedMergeAsksCoderToRebaseOnce(t *testing.T) {
	f := &fake{merges: []error{errors.New("not mergeable: the base branch was modified")}}
	out := run(t, Solve, f)
	if !out.Merged || f.mergeCalls != 2 || len(f.writes) != 2 || !strings.Contains(f.writes[1].Feedback, "Rebase") {
		t.Fatalf("got %+v merges=%d writes=%+v", out, f.mergeCalls, f.writes)
	}
}

func TestMergeThatKeepsFailingStops(t *testing.T) {
	e := errors.New("conflict")
	f := &fake{merges: []error{e, e}}
	out := run(t, Solve, f)
	if out.Merged || out.Stage != "merge" || f.mergeCalls != 2 {
		t.Fatalf("got %+v merges=%d", out, f.mergeCalls)
	}
}

func TestRepoAcceptsNameOrURL(t *testing.T) {
	for in, want := range map[string]string{
		"o/r":                        "o/r",
		"https://github.com/o/r":     "o/r",
		"https://github.com/o/r.git": "o/r",
		"https://github.com/o/r/":    "o/r",
	} {
		if got := repoName(map[string]any{"repo_url": in}); got != want {
			t.Errorf("repoName(%q) = %q, want %q", in, got, want)
		}
	}
	if got := repoName(map[string]any{"repo": "a/b", "repo_url": "https://github.com/o/r"}); got != "a/b" {
		t.Errorf("repo wins over repo_url, got %q", got)
	}
}

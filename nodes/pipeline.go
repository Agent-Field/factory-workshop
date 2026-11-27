package main

import (
	"context"
	"fmt"
	"strings"
)

// A Pipeline is the shape of the factory: which stations an issue passes
// through on its way to a merged pull request. Each level of the workshop is
// one Pipeline value; the stations themselves never change.
type Pipeline struct {
	Name   string
	Plan   bool   // a planner writes the plan before any code
	Gate   string // when a person approves the plan: "" never, GateRisky, GateAlways
	Review bool   // a separate reviewer must approve the pull request
	Rounds int    // coder/reviewer rounds before giving up
}

const (
	GateRisky  = "risky"  // ask only when the planner says big or risky
	GateAlways = "always" // ask for every plan
)

// The four levels.
var (
	Solve         = Pipeline{Name: "solve"}
	SolveReviewed = Pipeline{Name: "solve_reviewed", Review: true, Rounds: 2}
	PlanBuild     = Pipeline{Name: "plan_build", Plan: true, Review: true, Rounds: 2}
	PlanGateBuild = Pipeline{Name: "plan_gate_build", Plan: true, Gate: GateRisky, Review: true, Rounds: 2}
)

// Job is one GitHub issue.
type Job struct {
	Repo  string `json:"repo"`
	Issue int    `json:"issue_number"`
	Title string `json:"title,omitempty"`
	Body  string `json:"body,omitempty"`
}

// Plan is what the planner hands the coder, the reviewer and (sometimes) a person.
type Plan struct {
	Size       string   `json:"size" description:"small (one focused change) or big (several files or concerns)"`
	Summary    string   `json:"summary" description:"two or three sentences: the approach"`
	Steps      []string `json:"steps" description:"ordered steps a coder follows"`
	Files      []string `json:"files" description:"files to create or change"`
	Acceptance []string `json:"acceptance" description:"checks that prove it works, each one testable"`
	Risky      bool     `json:"risky" description:"true if it touches security, data deletion, migrations, CI, dependencies or public APIs"`
	RiskReason string   `json:"risk_reason" description:"why it is risky, empty if not"`
}

// WriteReq is one coder assignment: a fresh pull request, or fixes to an open one.
type WriteReq struct {
	Plan     *Plan  `json:"plan,omitempty"`
	PR       int    `json:"pr,omitempty"`
	Feedback string `json:"feedback,omitempty"`
}

// Change is the coder's pull request.
type Change struct {
	PR        int    `json:"pr" description:"the pull request number, 0 if none was opened"`
	URL       string `json:"pr_url" description:"the pull request URL, empty if none"`
	Summary   string `json:"summary" description:"one or two sentences on what changed, or why nothing could be done"`
	TestsPass bool   `json:"tests_pass" description:"true if the full test suite passed on the final commit"`
}

// Review is the reviewer's verdict on a pull request.
type Review struct {
	Approve bool     `json:"approve" description:"true only if the change resolves the issue, follows the plan and the tests pass"`
	Summary string   `json:"summary" description:"one or two sentences"`
	MustFix []string `json:"must_fix" description:"each concrete change required before merging; empty when approving"`
}

// Decision is a person's answer at the plan gate.
type Decision struct {
	Approved bool
	Rejected bool
	Feedback string
}

// Outcome is what a pipeline run reports.
type Outcome struct {
	Pipeline string   `json:"pipeline"`
	Merged   bool     `json:"merged"`
	Stage    string   `json:"stage"` // where it stopped: plan, write, review, merge, done
	PR       int      `json:"pr,omitempty"`
	PRURL    string   `json:"pr_url,omitempty"`
	Summary  string   `json:"summary"`
	Plan     *Plan    `json:"plan,omitempty"`
	Reviews  []Review `json:"reviews,omitempty"`
}

// Stations is everything a pipeline can ask for. In the running factory each
// method is a call to another AgentField node.
type Stations interface {
	Plan(ctx context.Context, j Job, feedback string) (Plan, error)
	Gate(ctx context.Context, j Job, p Plan) (Decision, error)
	Write(ctx context.Context, j Job, w WriteReq) (Change, error)
	Review(ctx context.Context, j Job, c Change, p *Plan) (Review, error)
	Merge(ctx context.Context, j Job, c Change) error
}

// maxReplans bounds how often a person can send a plan back.
const maxReplans = 2

// Run moves one issue through the pipeline. An error means a station could not
// run at all; a station that ran and said no is an Outcome with Merged false.
func (p Pipeline) Run(ctx context.Context, s Stations, j Job) (Outcome, error) {
	out := Outcome{Pipeline: p.Name}

	var plan *Plan
	if p.Plan {
		pl, err := s.Plan(ctx, j, "")
		if err != nil {
			return out, fmt.Errorf("plan: %w", err)
		}
		for replans := 0; p.asks(pl); replans++ {
			d, err := s.Gate(ctx, j, pl)
			if err != nil {
				return out, fmt.Errorf("gate: %w", err)
			}
			if d.Approved {
				break
			}
			if d.Rejected || replans >= maxReplans {
				out.Plan, out.Stage = &pl, "plan"
				out.Summary = "plan not approved: " + d.Feedback
				return out, nil
			}
			if pl, err = s.Plan(ctx, j, d.Feedback); err != nil {
				return out, fmt.Errorf("replan: %w", err)
			}
		}
		plan = &pl
		out.Plan = plan
	}

	ch, err := s.Write(ctx, j, WriteReq{Plan: plan})
	if err != nil {
		return out, fmt.Errorf("write: %w", err)
	}
	if ch.PR == 0 {
		out.Stage, out.Summary = "write", ch.Summary
		return out, nil
	}
	out.PR, out.PRURL = ch.PR, ch.URL

	if p.Review {
		for round := 1; ; round++ {
			r, err := s.Review(ctx, j, ch, plan)
			if err != nil {
				return out, fmt.Errorf("review: %w", err)
			}
			out.Reviews = append(out.Reviews, r)
			if r.Approve {
				break
			}
			if round >= p.Rounds {
				out.Stage = "review"
				out.Summary = fmt.Sprintf("reviewer still asks for changes after %d rounds: %s", round, strings.Join(r.MustFix, "; "))
				return out, nil
			}
			fix := "The reviewer asked for these changes:\n- " + strings.Join(r.MustFix, "\n- ")
			if ch, err = s.Write(ctx, j, WriteReq{Plan: plan, PR: ch.PR, Feedback: fix}); err != nil {
				return out, fmt.Errorf("write round %d: %w", round+1, err)
			}
		}
	}

	if err := s.Merge(ctx, j, ch); err != nil {
		// Usually main moved under a parallel job. One rebase, then give up.
		rebase := fmt.Sprintf("Merging failed: %v. Rebase on the default branch, resolve any conflict keeping both sides, run the tests, push.", err)
		if ch, err = s.Write(ctx, j, WriteReq{Plan: plan, PR: ch.PR, Feedback: rebase}); err != nil {
			return out, fmt.Errorf("rebase: %w", err)
		}
		if err := s.Merge(ctx, j, ch); err != nil {
			out.Stage, out.Summary = "merge", "could not merge: "+err.Error()
			return out, nil
		}
	}
	out.Merged, out.Stage, out.Summary = true, "done", ch.Summary
	return out, nil
}

func (p Pipeline) asks(pl Plan) bool {
	switch p.Gate {
	case GateAlways:
		return true
	case GateRisky:
		return pl.Risky || pl.Size == "big"
	}
	return false
}

// repoName accepts "owner/name" or a GitHub URL (WorkAF sends repo_url).
func repoName(in map[string]any) string {
	r, _ := in["repo"].(string)
	if r == "" {
		r, _ = in["repo_url"].(string)
	}
	r = strings.TrimSuffix(strings.TrimPrefix(r, "https://github.com/"), "/")
	return strings.TrimSuffix(r, ".git")
}

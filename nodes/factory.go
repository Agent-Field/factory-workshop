package main

import (
	"context"
	"fmt"
	"log"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/Agent-Field/agentfield/sdk/go/agent"
)

// registerFactory exposes one reasoner per level. Each is the same stations
// in a different Pipeline; WorkAF picks the level with one line in the
// repository's .codeaf/factory.yaml (prompt: factory.<level>).
func registerFactory(app *agent.Agent) {
	levels := []struct {
		p    Pipeline
		desc string
	}{
		{Solve, "Level 1: one coder writes the pull request and it merges."},
		{SolveReviewed, "Level 2: a coder writes it, a separate reviewer must approve, then it merges."},
		{PlanBuild, "Level 3: a planner plans it, the coder follows the plan, the reviewer checks it against the plan."},
		{PlanGateBuild, "Level 4: as level 3, and a person approves the plan when it is big or risky (input gate: always asks every time)."},
	}
	for _, l := range levels {
		level := l.p
		app.RegisterReasoner(level.Name, func(ctx context.Context, in map[string]any) (any, error) {
			p := level // per run: an input gate must not stick to later runs
			if g, _ := in["gate"].(string); g != "" && p.Gate != "" {
				p.Gate = g
			}
			return runJob(ctx, app, p, in)
		}, agent.WithDescription(l.desc))
	}
	// Older pipelines call factory.solve_issue.
	app.RegisterReasoner("solve_issue", func(ctx context.Context, in map[string]any) (any, error) {
		return runJob(ctx, app, Solve, in)
	}, agent.WithDescription("Same as factory.solve."))
}

func runJob(ctx context.Context, app *agent.Agent, p Pipeline, in map[string]any) (any, error) {
	j, err := jobFrom(in)
	if err != nil {
		return nil, err
	}
	label(j, "factory:working", "factory:failed")
	out, err := p.Run(ctx, remote{app}, j)
	unlabel(j, "factory:working")
	if err != nil || !out.Merged {
		label(j, "factory:failed")
	}
	if err != nil {
		return nil, err
	}
	if !out.Merged {
		comment(j, fmt.Sprintf("The factory (%s) stopped at **%s**: %s", p.Name, out.Stage, out.Summary))
	}
	return out, nil
}

// remote runs each station on its own AgentField node.
type remote struct{ app *agent.Agent }

func (r remote) call(ctx context.Context, target string, j Job, extra map[string]any, dest any) error {
	in := map[string]any{"repo": j.Repo, "issue_number": j.Issue, "title": j.Title, "body": j.Body}
	for k, v := range extra {
		in[k] = v
	}
	res, err := r.app.Call(ctx, target, in)
	if err != nil {
		return err
	}
	return decode(res, dest)
}

func (r remote) Plan(ctx context.Context, j Job, feedback string) (Plan, error) {
	var p Plan
	return p, r.call(ctx, "planner.plan", j, map[string]any{"feedback": feedback}, &p)
}

func (r remote) Write(ctx context.Context, j Job, w WriteReq) (Change, error) {
	var c Change
	return c, r.call(ctx, "coder.write", j, map[string]any{"plan": w.Plan, "pr": w.PR, "feedback": w.Feedback}, &c)
}

func (r remote) Review(ctx context.Context, j Job, c Change, p *Plan) (Review, error) {
	var rv Review
	return rv, r.call(ctx, "reviewer.review", j, map[string]any{"pr": c.PR, "plan": p}, &rv)
}

// Gate pauses this run until a person answers. The request shows in WorkAF's
// inbox and in the AgentField dashboard.
func (r remote) Gate(ctx context.Context, j Job, p Plan) (Decision, error) {
	res, err := r.app.Pause(ctx, agent.PauseOptions{
		Kind:           "plan_review",
		Question:       fmt.Sprintf("Approve the plan for %s#%d: %s?", j.Repo, j.Issue, j.Title),
		Body:           p.markdown(),
		ExpiresInHours: 24,
	})
	if err != nil {
		return Decision{}, err
	}
	if res.Feedback == "" {
		if fb, ok := res.RawResponse["feedback"].(string); ok {
			res.Feedback = fb
		}
	}
	log.Printf("gate %s#%d: %s %q", j.Repo, j.Issue, res.Decision, res.Feedback)
	switch {
	case res.Approved():
		return Decision{Approved: true, Feedback: res.Feedback}, nil
	case res.ChangesRequested():
		return Decision{Feedback: res.Feedback}, nil
	default: // rejected, expired, cancelled
		return Decision{Rejected: true, Feedback: strings.TrimSpace(res.Decision + " " + res.Feedback)}, nil
	}
}

func (r remote) Merge(ctx context.Context, j Job, c Change) error {
	out, err := gh(ctx, "pr", "merge", strconv.Itoa(c.PR), "-R", j.Repo, "--squash", "--delete-branch")
	if err != nil {
		return fmt.Errorf("%v: %s", err, out)
	}
	return nil
}

// ---- GitHub housekeeping -------------------------------------------------
// Labels and comments are how people and crews read a job's state, so they
// are written even when the run's own context has ended.

func gh(ctx context.Context, args ...string) (string, error) {
	out, err := exec.CommandContext(ctx, "gh", args...).CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

func housekeeping(args ...string) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	_, _ = gh(ctx, args...)
}

func label(j Job, add string, remove ...string) {
	args := []string{"issue", "edit", strconv.Itoa(j.Issue), "-R", j.Repo, "--add-label", add}
	for _, r := range remove {
		args = append(args, "--remove-label", r)
	}
	housekeeping(args...)
}

func unlabel(j Job, name string) {
	housekeeping("issue", "edit", strconv.Itoa(j.Issue), "-R", j.Repo, "--remove-label", name)
}

func comment(j Job, body string) {
	housekeeping("issue", "comment", strconv.Itoa(j.Issue), "-R", j.Repo, "--body", body)
}

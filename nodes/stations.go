package main

import (
	"context"
	"fmt"
	"log"

	"github.com/Agent-Field/agentfield/sdk/go/agent"
)

// ---- coder ---------------------------------------------------------------

const coderNew = `You are the coder in a software factory. Resolve GitHub issue #%[1]d in %[2]s.
The repository is cloned in the current directory and gh is signed in.

1. Read the issue: gh issue view %[1]d --comments
2. %[3]s
3. Add or update tests for the new behaviour. Run the project's tests until they pass.
4. git checkout -b factory/issue-%[1]d and commit.
5. git fetch origin && git rebase origin/{base}, run the tests again, then git push -u origin HEAD
   (use --force-with-lease if the branch already exists).
6. gh pr create --base {base} --title "<short title>" --body "Closes #%[1]d" plus a short description.

Do not merge. Report the pull request number.
If you cannot resolve it, open no pull request and explain why: gh issue comment %[1]d --body "..."`

const coderFix = `You are the coder in a software factory. Pull request #%[1]d in %[2]s (for issue #%[3]d) needs more work.
The repository is cloned in the current directory and gh is signed in.

1. gh pr checkout %[1]d
2. Do this:
%[4]s
%[5]s
3. Run the project's tests until they pass.
4. git fetch origin && git rebase origin/{base}, resolve any conflict keeping both sides, run the tests again,
   then git push --force-with-lease
5. gh pr comment %[1]d --body "<what you changed>"

Do not merge and do not open another pull request. Report pull request number %[1]d.`

func registerCoder(app *agent.Agent) {
	app.RegisterReasoner("write", func(ctx context.Context, in map[string]any) (any, error) {
		j, err := jobFrom(in)
		if err != nil {
			return nil, err
		}
		var w WriteReq
		if err := decode(in, &w); err != nil {
			return nil, err
		}
		var prompt string
		if w.PR == 0 {
			task := "Make the smallest change that resolves it."
			if w.Plan != nil {
				task = "Follow this plan from the planner:\n\n" + w.Plan.markdown()
			}
			prompt = fmt.Sprintf(coderNew, j.Issue, j.Repo, task)
		} else {
			plan := ""
			if w.Plan != nil {
				plan = "\nThe plan this pull request follows:\n\n" + w.Plan.markdown()
			}
			prompt = fmt.Sprintf(coderFix, w.PR, j.Repo, j.Issue, w.Feedback, plan)
		}
		var c Change
		if err := work(ctx, app, j.Repo, prompt, &c, 60); err != nil {
			return nil, err
		}
		if w.PR != 0 && c.PR == 0 {
			c.PR = w.PR // a fix keeps the same pull request
		}
		return c, nil
	}, agent.WithDescription("Write a pull request for an issue (optionally following a plan), or fix an open one. Never merges."))
}

// ---- reviewer ------------------------------------------------------------

const reviewerPrompt = `You are the reviewer in a software factory. You did not write this change; judge it.
Pull request #%[1]d in %[2]s says it resolves issue #%[3]d.
The repository is cloned in the current directory and gh is signed in.

1. gh issue view %[3]d --comments
2. gh pr view %[1]d --comments && gh pr checkout %[1]d && git diff origin/{base}...HEAD
%[4]s
3. Run the project's tests.
4. Approve only if all hold: it resolves the issue%[5]s, the tests pass, and the new behaviour has a test.
   Do not ask for style changes. Each must-fix item is one concrete change.
5. Post your verdict: gh pr comment %[1]d --body "Review: APPROVE" or "Review: CHANGES" followed by the must-fix list.

Never edit files, commit, push or merge.`

func registerReviewer(app *agent.Agent) {
	app.RegisterReasoner("review", func(ctx context.Context, in map[string]any) (any, error) {
		j, err := jobFrom(in)
		if err != nil {
			return nil, err
		}
		var req struct {
			PR   int   `json:"pr"`
			Plan *Plan `json:"plan"`
		}
		if err := decode(in, &req); err != nil {
			return nil, err
		}
		if req.PR == 0 {
			return nil, fmt.Errorf("need pr")
		}
		plan, follows := "", ""
		if req.Plan != nil {
			plan = "\nThe plan it must follow:\n\n" + req.Plan.markdown()
			follows = ", it follows the plan"
		}
		var r Review
		err = work(ctx, app, j.Repo, fmt.Sprintf(reviewerPrompt, req.PR, j.Repo, j.Issue, plan, follows), &r, 40)
		return r, err
	}, agent.WithDescription("Review a pull request against its issue (and plan), run the tests, approve or list must-fix changes. Never edits code."))
}

// ---- planner -------------------------------------------------------------

const plannerPrompt = `You are the planner in a software factory. Plan GitHub issue #%[1]d in %[2]s.
The repository is cloned in the current directory and gh is signed in. Do not change any file.

1. gh issue view %[1]d --comments, then read the code the issue touches.
%[3]s
2. Write a plan another engineer can follow without asking you anything:
   the approach, ordered steps, the files to create or change, and acceptance checks that are each a test.
3. Size is small for one focused change, big otherwise. It is risky if it touches security, auth,
   deleting data, migrations, CI, dependencies or a public API.
4. Post the plan on the issue: gh issue comment %[1]d --body "<the plan as markdown>"`

func registerPlanner(app *agent.Agent) {
	app.RegisterReasoner("plan", func(ctx context.Context, in map[string]any) (any, error) {
		j, err := jobFrom(in)
		if err != nil {
			return nil, err
		}
		revise := ""
		if fb, _ := in["feedback"].(string); fb != "" {
			revise = "\nA person read your earlier plan and sent it back with this feedback:\n\n> " + fb +
				"\n\nThe feedback overrides the issue wherever they disagree. Revise the plan so it does exactly what the feedback asks, and say in the summary how you changed it.\n"
			log.Printf("replanning %s#%d with feedback %q", j.Repo, j.Issue, fb)
		}
		var p Plan
		err = work(ctx, app, j.Repo, fmt.Sprintf(plannerPrompt, j.Issue, j.Repo, revise), &p, 40)
		return p, err
	}, agent.WithDescription("Turn an issue into a plan: steps, files, acceptance checks, size and risk. Posts it on the issue."))
}

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"github.com/Agent-Field/agentfield/sdk/go/agent"
	"github.com/Agent-Field/agentfield/sdk/go/harness"
)

// work clones repo into a fresh directory and runs one coding-agent call in it.
// The agent's structured answer is decoded into dest.
func work(ctx context.Context, app *agent.Agent, repo, prompt string, dest any, maxTurns int) error {
	dir, err := os.MkdirTemp("", "station-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	if out, err := exec.CommandContext(ctx, "gh", "repo", "clone", repo, dir).CombinedOutput(); err != nil {
		return fmt.Errorf("clone %s: %v: %s", repo, err, out)
	}
	prompt = strings.ReplaceAll(prompt, "{base}", defaultBranch(dir))

	schema, err := harness.StructToJSONSchema(dest)
	if err != nil {
		return err
	}
	// AgentField SDK v0.1.147-rc.11 runs a watched harness call (WorkAF
	// watches the runs it starts) as `codeaf chat --json`, which the CodeAF
	// v0.8.2 it pins rejects. Running the harness outside the execution
	// context keeps it on `codeaf exec`; cancelling the run still stops it.
	// Remove once the SDK pins a CodeAF release whose chat takes --json.
	hctx, stop := context.WithCancel(context.Background())
	defer stop()
	context.AfterFunc(ctx, stop)

	res, err := app.Harness(hctx, prompt, schema, dest, harness.Options{Cwd: dir, ProjectDir: dir, MaxTurns: maxTurns})
	if err != nil {
		return err
	}
	if res.IsError {
		return fmt.Errorf("coding agent failed (%s): %s; it said: %.600s", res.FailureType, res.ErrorMessage, res.Result)
	}
	return nil
}

// defaultBranch reads the clone's default branch, falling back to main.
func defaultBranch(dir string) string {
	out, err := exec.Command("git", "-C", dir, "symbolic-ref", "--short", "refs/remotes/origin/HEAD").Output()
	if err != nil {
		return "main"
	}
	return strings.TrimPrefix(strings.TrimSpace(string(out)), "origin/")
}

// decode turns a reasoner's input (or a cross-node call's result) into a struct.
func decode(in map[string]any, dest any) error {
	b, err := json.Marshal(in)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, dest)
}

// jobFrom reads an issue from what WorkAF (or curl) sends.
func jobFrom(in map[string]any) (Job, error) {
	j := Job{Repo: repoName(in)}
	j.Issue, _ = strconv.Atoi(fmt.Sprint(in["issue_number"]))
	j.Title, _ = in["title"].(string)
	j.Body, _ = in["body"].(string)
	if j.Repo == "" || j.Issue == 0 {
		return j, fmt.Errorf("need repo (or repo_url) and issue_number, got %v", in)
	}
	return j, nil
}

// markdown renders a plan for people and for the next station.
func (p Plan) markdown() string {
	var b strings.Builder
	fmt.Fprintf(&b, "**Plan** (%s", p.Size)
	if p.Risky {
		fmt.Fprintf(&b, ", risky: %s", p.RiskReason)
	}
	fmt.Fprintf(&b, ")\n\n%s\n", p.Summary)
	list := func(title string, items []string, numbered bool) {
		if len(items) == 0 {
			return
		}
		fmt.Fprintf(&b, "\n**%s**\n", title)
		for i, s := range items {
			if numbered {
				fmt.Fprintf(&b, "%d. %s\n", i+1, s)
			} else {
				fmt.Fprintf(&b, "- %s\n", s)
			}
		}
	}
	list("Steps", p.Steps, true)
	list("Files", p.Files, false)
	list("Acceptance", p.Acceptance, false)
	return b.String()
}

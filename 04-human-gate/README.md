# 04 · A person, only where it matters

As level 3, with one checkpoint: when the planner says a plan is **big** or
**risky**, the run pauses until a person approves it. A person can approve the
plan, send it back with feedback (the planner revises it), or reject it.
Small, safe plans go straight through.

```mermaid
flowchart LR
  I([issue]) --> P[planner.plan] --> Q{big or risky?}
  Q -- no --> W[coder.write]
  Q -- yes --> G[[person approves<br/>the plan]]
  G -- approve --> W
  G -- send back + feedback --> P
  G -- reject --> X([stopped, nothing written])
  W --> RV[reviewer.review] -- approve --> M{merge} --> D([merged])
  RV -- must fix --> W
```

![A risky plan pauses; the person approves it in WorkAF; AgentField shows the approval and the run continues](../docs/media/04-human-gate.gif)

[MP4 for slides](../docs/media/04-human-gate.mp4)

```sh
scripts/level.sh 4 <you>/my-floor     # prompt: factory.plan_gate_build
```

## Where the person answers

The pause is an AgentField approval (`Pause` with kind `plan_review` in
[`factory.go`](../nodes/factory.go)). It shows up in WorkAF's inbox and on the
run in the AgentField dashboard, with the plan to read.

![A run paused for plan approval](../docs/img/04-waiting.png)

Without WorkAF, answer it with curl:

```sh
curl -X POST localhost:8080/api/v1/executions/<execution_id>/approval-response \
  -H 'Content-Type: application/json' \
  -d '{"decision": "request_changes", "response": {"feedback": "Leave wc out for now."}}'
# decision: approved | request_changes | rejected
```

Put the feedback inside `response`. Control plane v0.1.146 drops a top-level
`feedback` field, and the planner then replans without it. The dashboard's
Approve and Reject buttons send no feedback at all.

## Where to put a person

The rule in [`pipeline.go`](../nodes/pipeline.go) is three lines:

```go
case GateRisky:
    return pl.Risky || pl.Size == "big"
```

A person is expensive and slow, so the factory asks for one only where a
mistake is expensive to undo or hard to see later: a big design, security,
deleting data, migrations, CI, dependencies, public APIs. To see the gate on
every plan, add `gate: always` to the step's `input` in `.codeaf/factory.yaml`.

## What to notice

- The person reviews a plan (one screen, before any code), not a diff after
  the fact.
- The gate is a policy you can read and change, not a habit.
- A sent-back plan costs one planner call. A rejected one costs nothing more.

**Next:** [05 · Hand it to a crew](../05-crew)

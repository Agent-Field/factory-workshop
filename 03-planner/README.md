# 03 · A planner

Before any code, a planner reads the issue and the code and posts a plan on
the issue: the approach, ordered steps, files and acceptance checks, plus a
size (small or big) and whether it is risky. The coder follows the plan. The
reviewer checks the change against the same plan.

```mermaid
flowchart LR
  I([issue]) --> P[planner.plan] --> W[coder.write]
  W --> RV[reviewer.review]
  RV -- approve --> M{merge} --> D([merged])
  RV -- must fix --> W
  P -. plan .-> W
  P -. plan .-> RV
```

![factory.plan_build: plan, write, review, merged](../docs/media/03-planner.gif)

[MP4 for slides](../docs/media/03-planner.mp4)

```sh
scripts/level.sh 3 <you>/my-floor     # prompt: factory.plan_build
```

## What runs

| Step | Node | Code |
|---|---|---|
| plan, post it on the issue | `planner.plan` | `plannerPrompt` in [`stations.go`](../nodes/stations.go) |
| write, following the plan | `coder.write` | `coderNew` gets the plan |
| review against the plan | `reviewer.review` | `reviewerPrompt` gets the plan |

```go
PlanBuild = Pipeline{Name: "plan_build", Plan: true, Review: true, Rounds: 2}
```

The plan is a typed value (`Plan` in [`pipeline.go`](../nodes/pipeline.go)),
not just text, so the next level can make decisions on it.

![Level 3 run: plan, write, review, then a rebase and merge](../docs/img/03-run.png)

## What to notice

- The plan is a contract between two agents that never talk to each other.
  The reviewer can now say "this does not follow step 3".
- The plan is on the issue, where a person can read it. But nobody has to
  read it, and nothing waits for anyone.
- `size` and `risky` are there. Nothing uses them yet.

**Next:** [04 · A person, only where it matters](../04-human-gate)

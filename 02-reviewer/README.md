# 02 · A reviewer

A second agent, which did not write the change, must approve it before it
merges. If it asks for changes, the coder fixes the same pull request and the
reviewer looks again, for up to 2 rounds.

```mermaid
flowchart LR
  I([issue]) --> W[coder.write] --> RV[reviewer.review]
  RV -- approve --> M{merge} --> D([merged])
  RV -- must fix --> W2[coder.write<br/>same PR] --> RV
  RV -- still no after 2 rounds --> X([factory:failed])
```

![factory.solve_reviewed: coder writes, reviewer approves, merged](../docs/media/02-reviewer.gif)

[MP4 for slides](../docs/media/02-reviewer.mp4)

```sh
scripts/level.sh 2 <you>/my-floor     # prompt: factory.solve_reviewed
```

## What runs

| Step | Node | Code |
|---|---|---|
| write the pull request | `coder.write` | `coderNew` in [`stations.go`](../nodes/stations.go) |
| check out the PR, read the issue and diff, run the tests, approve or list must-fix items, comment on the PR | `reviewer.review` | `reviewerPrompt` |
| fix the same PR with the must-fix list | `coder.write` | `coderFix` |

```go
SolveReviewed = Pipeline{Name: "solve_reviewed", Review: true, Rounds: 2}
```

The reviewer never edits code. Its verdict is a comment on the pull request
(`Review: APPROVE` or `Review: CHANGES` plus the list), and the run's output
carries every review.

![Level 2 run: write, review, merge](../docs/img/02-run.png)

## Make the reviewer independent

The reviewer only adds something if it can disagree with the coder. Give it a
different model:

```sh
# .env
REVIEWER_MODEL=<another OpenRouter model>
```

```sh
docker compose up -d reviewer
```

## What to notice

- An issue now costs at least two agent calls. A rejected round costs two more.
- `Rounds` is a budget. When the reviewer still says no after it, the issue
  stops with `factory:failed` and a comment saying why. Nothing merges.
- Big issues still go wrong: the coder improvises the design, and the reviewer
  can only judge it after the fact.

**Next:** [03 · A planner](../03-planner)

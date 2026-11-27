# 01 · One coder

The smallest factory: one coding agent per issue. It reads the issue, changes
the code, runs the tests and opens a pull request. Then the factory merges it.

```mermaid
flowchart LR
  I([issue]) --> W[coder.write] --> M{merge}
  M -- ok --> D([merged])
  M -- main moved --> RB[coder.write<br/>rebase] --> M2{merge} --> D
```

![An issue labelled factory becomes a WorkAF job, AgentField runs factory.solve, the pull request merges](../docs/media/01-one-coder.gif)

[MP4 for slides](../docs/media/01-one-coder.mp4)

```sh
scripts/level.sh 1 <you>/my-floor     # prompt: factory.solve
```

## What runs

| Step | Node | Code |
|---|---|---|
| write the pull request | `coder.write` | [`stations.go`](../nodes/stations.go), `coderNew` |
| merge | `factory` | [`factory.go`](../nodes/factory.go), `Merge` |
| if main moved: rebase once, merge again | `coder.write` | [`pipeline.go`](../nodes/pipeline.go), end of `Run` |

The whole level is one line in [`pipeline.go`](../nodes/pipeline.go):

```go
Solve = Pipeline{Name: "solve"}
```

## Try it

File three issues at once, each labelled `factory`. They run in parallel.
When two of them change the same file, the second merge fails, its coder
rebases, and it merges anyway.

![Level 1 run in AgentField: write, then merge](../docs/img/01-run.png)

## What to notice

- **Fast and cheap.** One agent call per issue: a minute or two on a small one.
- **Nobody checks the work.** The coder decides on its own that it is done,
  and its own tests are the only evidence. A wrong change with passing tests
  still merges.

That second point is the next step.

**Next:** [02 · A reviewer](../02-reviewer)

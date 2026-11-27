# 06 · Add your own station

Every station is one prompt and one coding-agent call. Every level is one line.
Adding a station takes three changes. As an example, here is a security
reviewer that only runs on risky plans.

```mermaid
flowchart LR
  P[planner.plan] --> Q{risky?}
  Q -- yes --> S[security.review]
  Q -- no --> W[coder.write]
  S --> W --> RV[reviewer.review] --> M{merge}
```

![Your station appears as an agent node in AgentField and on the run graph](../docs/media/06-your-station.gif)

[MP4 for slides](../docs/media/06-your-station.mp4)

## 1. The station: a prompt and a reasoner

In [`nodes/stations.go`](../nodes/stations.go), copy `registerReviewer` to
`registerSecurity`. Change its prompt so it looks only for security problems,
and register it as `review`:

```go
const securityPrompt = `You are the security reviewer in a software factory. ...
Approve only if the change adds no injection, secret, auth or data-loss risk. ...`
```

## 2. The node

Add a case in [`nodes/main.go`](../nodes/main.go):

```go
case "security":
    registerSecurity(app)
```

Then add a service in [`compose.yaml`](../compose.yaml): copy `reviewer`, and
set `NODE_ROLE: security` and `AGENT_CALLBACK_URL: http://security:8001`.

## 3. The level

In [`nodes/pipeline.go`](../nodes/pipeline.go), add a `Security bool` field to
`Pipeline`. Add a `SecurityReview` method to the `Stations` interface. In
`Run`, call it after the plan when `Security && plan.Risky`. Add a test for it
in [`nodes/pipeline_test.go`](../nodes/pipeline_test.go) first; the fake
stations make that a few lines. Then register the level in
[`nodes/factory.go`](../nodes/factory.go).

```sh
cd nodes && go test ./...
docker compose up -d --build
scripts/level.sh … # or set prompt: factory.<your level> in .codeaf/factory.yaml
```

## More ideas

| Idea | Where |
|---|---|
| Cheap model for small plans, strong model for big ones | `remote.Write`: pass a `model` input; `work` sets `harness.Options.Model` |
| Split a big plan into issues of its own, labelled `factory` | a level whose last step files issues instead of writing code |
| A tester that writes failing tests before the coder starts | a station between plan and write |
| Merge only when CI is green | `remote.Merge`: wait on `gh pr checks --watch` first |
| Cap spend per issue | `harness.Options.MaxBudgetUSD` in `work` |

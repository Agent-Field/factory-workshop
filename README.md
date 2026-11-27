# factory-workshop

Build a software factory on your laptop, one station at a time. Start with a
single coding agent that turns a GitHub issue into a merged pull request. End
with a crew of agents building a product from one paragraph, while a person
signs off only where a mistake would be expensive.

```mermaid
flowchart LR
  You([you]) --> A[agent in WorkAF]
  A -- issues<br/>label: factory --> GH[(GitHub)]
  GH --> WF[WorkAF factory]
  WF -- job --> AF[AgentField]
  subgraph nodes[agent nodes: docker compose]
    F[factory] --> P[planner]
    F --> C[coder]
    F --> R[reviewer]
  end
  AF --> F
  C -- pull requests --> GH
```

- **AgentField** is the control plane. Every run, every call between nodes and
  every pause for a person is visible at http://localhost:8080.
- **The nodes** are in [`nodes/`](nodes). `coder`, `reviewer` and `planner` are
  stations; each is one coding-agent call in a fresh clone of your repository.
  `factory` writes no code: it moves an issue through the stations.
- **WorkAF** is where you talk to agents. Its factory picks up labelled
  issues and hands them to AgentField.

## Steps

| | Step | The factory | Time |
|---|---|---|---|
| 00 | [Set up](00-setup) | AgentField and four nodes running, a repository, WorkAF connected | 10 min |
| 01 | [One coder](01-one-coder) | issue → coder → merge | 5 min |
| 02 | [A reviewer](02-reviewer) | + an independent reviewer must approve | 5 min |
| 03 | [A planner](03-planner) | + a plan that coder and reviewer both follow | 5 min |
| 04 | [A person, only where it matters](04-human-gate) | + a person approves big or risky plans | 5 min |
| 05 | [Hand it to a crew](05-crew) | an agent plans the product and files the issues; helpers keep main green | 10+ min |
| 06 | [Add your own station](06-your-station) | a security reviewer, a tester, your idea | open |

Each step has a screen recording of WorkAF and AgentField side by side: a GIF in the step, an MP4 in [`docs/media`](docs/media) for slides.

Each level is one line in your repository's `.codeaf/factory.yaml`:

```sh
scripts/level.sh 2 <you>/my-floor
```

## Quick start

```sh
git clone https://github.com/Agent-Field/factory-workshop && cd factory-workshop
cp .env.example .env              # OPENROUTER_API_KEY, GH_TOKEN=$(gh auth token)
docker compose up -d --build      # http://localhost:8080
scripts/new-floor.sh <you>/my-floor
```

Then connect WorkAF: [00 · Set up](00-setup#3-connect-workaf).

## Layout

| Path | What |
|---|---|
| `00-…` to `06-…` | the steps; levels 1–4 each have their `factory.yaml` |
| `nodes/pipeline.go` | the four levels, and how an issue moves through stations |
| `nodes/stations.go` | coder, reviewer, planner: one prompt, one agent call each |
| `nodes/factory.go` | the factory node: calls stations over AgentField, merges, pauses for people |
| `nodes/pipeline_test.go` | every level against fake stations (`cd nodes && go test ./...`) |
| `floor/` | the starter repository `new-floor.sh` creates |
| `scripts/` | `new-floor.sh`, `level.sh`, `run.sh` (run a level without WorkAF) |

## Without WorkAF

```sh
scripts/run.sh solve_reviewed <you>/my-floor 12
```

## Known limitation

WorkAF shows each job, but not the coding agent's live transcript. AgentField
SDK v0.1.147-rc.11 starts any run WorkAF watches as `codeaf chat --json`. The
CodeAF v0.8.2 that SDK pins does not accept that flag. So the stations run the
harness outside the watched context ([`nodes/work.go`](nodes/work.go)). The run
graph, results, pauses and cancel all still work. This goes away with an SDK
release that pins a newer CodeAF.

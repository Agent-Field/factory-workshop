# Software factory workshop

<p align="center">
  <img src="docs/media/hero.gif" alt="A GitHub issue labelled factory becomes a WorkAF job; AgentField runs planner, coder and reviewer; a risky plan waits for a person; a lead agent files issues that the factory builds" width="100%">
</p>

<p align="center">
  <b>GitHub issue &rarr; WorkAF &rarr; AgentField &rarr; merged pull request</b><br>
  Build a software factory on your laptop, one station at a time.
</p>

Most teams use AI one person at a time: each engineer with their own assistant,
their own prompts, their own fixes. This workshop builds the other option, a
shared factory. Issues go in, merged pull requests come out, and a person signs
off only where a mistake would be expensive.

You start with one coding agent that turns an issue into a merged pull request.
You end with a crew of agents building a small product from one paragraph.

## What you need

| | |
|---|---|
| **WorkAF** | The desktop app where you and your agents work. [Download WorkAF](https://agentfield.ai/downloads/workaf): [macOS, Apple silicon](https://github.com/Agent-Field/CodeAF/releases/download/workaf-stable/WorkAF-macos-arm64.dmg) · [macOS, Intel](https://github.com/Agent-Field/CodeAF/releases/download/workaf-stable/WorkAF-macos-x64.dmg) · [Windows](https://github.com/Agent-Field/CodeAF/releases/download/workaf-stable/WorkAF-windows-x64-setup.exe) · [Linux AppImage](https://github.com/Agent-Field/CodeAF/releases/download/workaf-stable/WorkAF-linux-x86_64.AppImage) · [Linux .deb](https://github.com/Agent-Field/CodeAF/releases/download/workaf-stable/WorkAF-linux-amd64.deb) |
| **AgentField** | Nothing to install. `docker compose` in this repository runs the control plane and the agent nodes. The `af` command line is optional: `curl -fsSL https://agentfield.ai/install.sh \| bash` |
| **Docker** | To run AgentField and the nodes. |
| **GitHub CLI** | `gh`, signed in (`gh auth status`). |
| **A model key** | An [OpenRouter](https://openrouter.ai) key. Any model OpenRouter serves works; you pick one per station. |

## Quick start

```sh
git clone https://github.com/Agent-Field/factory-workshop && cd factory-workshop
cp .env.example .env              # set OPENROUTER_API_KEY, and GH_TOKEN=$(gh auth token)
docker compose up -d --build      # AgentField at http://localhost:8080
scripts/new-floor.sh <you>/my-floor
```

Then connect WorkAF to AgentField and your repository: [00 · Set up](00-setup#3-connect-workaf).

## Steps

Each step has a screen recording of WorkAF (left) and AgentField (right). Click a picture to open the step.

<table>
<tr>
<td width="50%" valign="top">
<a href="00-setup"><img src="docs/media/posters/00-setup.jpg" alt="Step 00"></a><br>
<b><a href="00-setup">00 &middot; Set up</a></b> &middot; 10 min<br>
AgentField and four nodes running, a repository, WorkAF connected.
</td>
<td width="50%" valign="top">
<a href="00-setup#run-and-change-the-factory"><img src="docs/media/posters/00-run.jpg" alt="Run and change the factory"></a><br>
<b><a href="00-setup#run-and-change-the-factory">Run and change the factory</a></b><br>
<code>docker compose</code> runs it; one line in <code>.codeaf/factory.yaml</code> picks the level.
</td>
</tr>
<tr>
<td valign="top">
<a href="01-one-coder"><img src="docs/media/posters/01.jpg" alt="Step 01"></a><br>
<b><a href="01-one-coder">01 &middot; One coder</a></b> &middot; 5 min<br>
issue &rarr; coder &rarr; merge
</td>
<td valign="top">
<a href="02-reviewer"><img src="docs/media/posters/02.jpg" alt="Step 02"></a><br>
<b><a href="02-reviewer">02 &middot; A reviewer</a></b> &middot; 5 min<br>
+ an independent reviewer must approve
</td>
</tr>
<tr>
<td valign="top">
<a href="03-planner"><img src="docs/media/posters/03.jpg" alt="Step 03"></a><br>
<b><a href="03-planner">03 &middot; A planner</a></b> &middot; 5 min<br>
+ a plan that coder and reviewer both follow
</td>
<td valign="top">
<a href="04-human-gate"><img src="docs/media/posters/04.jpg" alt="Step 04"></a><br>
<b><a href="04-human-gate">04 &middot; A person, only where it matters</a></b> &middot; 5 min<br>
+ a person approves big or risky plans
</td>
</tr>
<tr>
<td valign="top">
<a href="05-crew"><img src="docs/media/posters/05.jpg" alt="Step 05"></a><br>
<b><a href="05-crew">05 &middot; Hand it to a crew</a></b> &middot; 10+ min<br>
a lead agent plans the product and files the issues
</td>
<td valign="top">
<a href="05-crew#steer-it-like-a-person"><img src="docs/media/posters/05-steer.jpg" alt="Steer the crew"></a><br>
<b><a href="05-crew#steer-it-like-a-person">Steer the crew</a></b><br>
ask for more mid-flight; ratify a helper that keeps main green
</td>
</tr>
<tr>
<td valign="top">
<a href="06-your-station"><img src="docs/media/posters/06.jpg" alt="Step 06"></a><br>
<b><a href="06-your-station">06 &middot; Add your own station</a></b> &middot; open<br>
a security reviewer, a tester, your idea
</td>
<td valign="top">
<b>The four levels</b><br><br>
<code>1</code> coder &rarr; merge<br>
<code>2</code> coder &rarr; reviewer &rarr; merge<br>
<code>3</code> planner &rarr; coder &rarr; reviewer &rarr; merge<br>
<code>4</code> planner &rarr; <i>person, if risky</i> &rarr; coder &rarr; reviewer &rarr; merge<br><br>
Each level is one line in your repository:<br>
<code>scripts/level.sh 2 &lt;you&gt;/my-floor</code>
</td>
</tr>
</table>

## How it fits together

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

| Part | What it does |
|---|---|
| **WorkAF** | Where people and agents meet. Its factory picks up labelled issues, and every decision that needs a person lands in one inbox. |
| **AgentField** | The control plane: it runs the agent nodes, records every call between them, and pauses a run for a person. Open http://localhost:8080 to see every run. |
| **The nodes** | [`nodes/`](nodes). `planner`, `coder` and `reviewer` are stations: one coding-agent call each, in a fresh clone of your repository. `factory` writes no code; it moves an issue through the stations. |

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

## Run a level without WorkAF

```sh
scripts/run.sh solve_reviewed <you>/my-floor 12   # level 2 on issue 12
```

## Known limitation

WorkAF shows each job, but not the coding agent's live transcript. AgentField
SDK v0.1.147-rc.11 starts any run WorkAF watches as `codeaf chat --json`. The
CodeAF v0.8.2 that SDK pins does not accept that flag. So the stations run the
harness outside the watched context ([`nodes/work.go`](nodes/work.go)). The run
graph, results, pauses and cancel all still work. This goes away with an SDK
release that pins a newer CodeAF.

## Learn more

- [AgentField](https://agentfield.ai/agentfield) · [docs](https://agentfield.ai/docs) · [source](https://github.com/Agent-Field/agentfield)
- [WorkAF](https://agentfield.ai/workaf)
- Questions: [Discord](https://discord.gg/aBHaXMkpqh)

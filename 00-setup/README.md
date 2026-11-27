# 00 · Set up the factory

**Time:** 10 minutes. **You end with:** four agent nodes online in AgentField,
a repository for the factory to build in, and WorkAF sending that repository's
issues to the factory.

```mermaid
flowchart LR
  subgraph laptop[your laptop: docker compose]
    CP[AgentField control plane<br/>localhost:8080]
    F[factory node]
    C[coder node]
    R[reviewer node]
    P[planner node]
    F --> CP
    C --> CP
    R --> CP
    P --> CP
  end
  W[WorkAF] -- jobs --> CP
  GH[(GitHub repo<br/>you/my-floor)] -- issues --> W
  C -- pull requests --> GH
```

## You need

- Docker
- `gh`, signed in (`gh auth status`)
- An [OpenRouter](https://openrouter.ai) key
- WorkAF

## 1. Start AgentField and the nodes

```sh
git clone https://github.com/Agent-Field/factory-workshop && cd factory-workshop
cp .env.example .env
```

In `.env`, set `OPENROUTER_API_KEY`, and set `GH_TOKEN` to the output of `gh auth token`. Then:

```sh
docker compose up -d --build
```

Open http://localhost:8080 › **Agent nodes**. Four nodes are online:

| Node | Reasoners | What it does |
|---|---|---|
| `factory` | `solve`, `solve_reviewed`, `plan_build`, `plan_gate_build` | moves an issue through the stations; writes no code |
| `coder` | `write` | writes or fixes a pull request |
| `reviewer` | `review` | judges a pull request it did not write |
| `planner` | `plan` | turns an issue into a plan |

![AgentField dashboard with all four nodes online](../docs/img/00-dashboard.png)

All four are the same image (`nodes/`). `NODE_ROLE` in `compose.yaml` picks the station.

## 2. Make a repository for the factory

```sh
scripts/new-floor.sh <you>/my-floor
```

This creates a private repository from [`floor/`](../floor): a small Go
program with tests, CI, the labels `factory`, `factory:working` and
`factory:failed`, and `.codeaf/factory.yaml` set to level 1.

## 3. Connect WorkAF

1. **Factory › Sources › AgentField**: URL `http://localhost:8080`, any key. The local control plane does not check the key. The node shows **Online**.
2. **Factory › Repos**: turn on `<you>/my-floor`.
3. **Factory › Routing › Pick up issues**: label `factory`, **Starts by itself**.

Now any issue labelled `factory` in that repository becomes a WorkAF job.
The job's one step, set by `.codeaf/factory.yaml`, calls the factory node on AgentField.

![WorkAF Jobs: an issue running on AgentField](../docs/img/00-workaf-job.png)

## Check it works

```sh
gh issue create -R <you>/my-floor -l factory \
  -t "Greet a person by name" -b "--name Ada prints a greeting to Ada."
```

Within a minute the issue gets `factory:working`. A few minutes later a pull
request is merged and the issue is closed.

## If something is off

| What you see | Why | Fix |
|---|---|---|
| A new repository is missing from **Repos › Add repos** | WorkAF refreshes that list only now and then | Wait a few minutes and reopen the list. Quitting and reopening WorkAF can also help |
| A job fails with `target '<level>' not found on agent 'factory'` | An older `factory` node version is still registered (you upgraded this stack in place) | `docker compose down -v && docker compose up -d`. This clears the control plane's run history |
| A level-4 run fails with `invalid_callback_url` | The control plane refuses private callback hosts | Keep `AGENTFIELD_WEBHOOK_ALLOWED_HOSTS: factory` in `compose.yaml` |
| An issue gets `factory:failed` | A station stopped and said why | Read the last comment on the issue, and the run in AgentField |

**Next:** [01 · One coder](../01-one-coder)

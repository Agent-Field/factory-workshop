# 05 · Hand it to a crew

So far you filed every issue yourself. Now describe what you want in a few
sentences to an agent in WorkAF. The agent plans the product, files the issues,
brings in helpers, and keeps going while the factory builds. You talk to it
the way you would talk to a lead engineer.

```mermaid
flowchart LR
  You([you: one paragraph]) --> L[lead agent<br/>WorkAF]
  L -- files issues<br/>label: factory --> GH[(GitHub)]
  L -- keeps --> PLAN[[Plan issue<br/>checklist]]
  H1[helper: main guardian<br/>every 15 min] -- fix issues --> GH
  H2[helper: issue writer<br/>every 10 min] -- next wave --> GH
  GH -- factory picks up --> F[factory node<br/>level 1-4] --> PR([merged PRs])
  PR -. main moved .-> H1
  PR -. bases landed .-> H2
```

![One paragraph to a lead agent; it files issues; the factory builds two at once](../docs/media/05-crew.gif)

[MP4 for slides](../docs/media/05-crew.mp4)

## Start it

Start a new agent in WorkAF (not Afi, which manages WorkAF itself) and paste
this, with your own first line:

> We're building **a command-line tool that converts Markdown to HTML** in `<you>/my-floor`.
>
> You run this like a lead engineer: you plan, you don't write the code. Every change is a GitHub
> issue in that repository labelled `factory`. Use the `gh` CLI. The factory picks up each issue,
> builds it, opens a pull request and merges it.
>
> - Start with one small issue that sets up the structure. Wait for it to merge.
> - Then work in small issues, at most 3 open at once, each touching different files, each saying
>   how to test it.
> - Keep one issue titled "Plan" (not labelled `factory`) with a checklist of every issue.
> - If an issue fails, read its last comment and file a smaller, clearer one.
> - Bring in helpers if it helps: someone who checks main is green after each merge, someone who
>   writes the next issues.
>
> Tell me when the first version works, or when you need a decision from me.

## What happens

1. The agent reads the repository, writes the Plan issue and files a first
   "contract" issue: the package layout and shared types.
2. The factory picks it up in under a minute and merges it.
3. The agent proposes its helpers as **standing orders**: small agents on a
   timer, each with one job and a budget. Nothing runs until you **Ratify** it.

   ![Standing order proposed by the crew: a main guardian](../docs/img/05-standing-order.png)

4. Each helper asks before every run until it has 5 approved runs. Click
   **Go** on each run (the inbox shows them) until it earns trust.
5. Waves of issues land in parallel, a few at a time.

## Steer it like a person

Type into the chat while it works.

![A new ask mid-flight: the lead files the issue, proposes a main-guardian helper, the person ratifies it, the factory merges the change](../docs/media/05-steer.gif)

[MP4 for slides](../docs/media/05-steer.mp4)
 Things that came up in practice:

- *"Skip the GitHub connector, use the gh CLI."*
- *"The contract is on main already, file the next wave now."*
- *"Bring in a helper who keeps main green."*

## What to notice

- You gave it one paragraph. The plan, the issues, the waves and the helpers
  are its own.
- The checkpoints you set in step 04 still apply to every issue it files. The
  crew decides **what** gets built; the factory level decides **how** each
  piece gets built.
- The approval gate catches dangerous commands. In one run the lead agent
  asked to run `rm -rf /*`; the gate stopped it and a person said no. Read
  each approval before you click.

**Next:** [06 · Add your own station](../06-your-station)

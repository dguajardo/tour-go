# Cursor Team Workshop: Standardizing Development for 10x Impact

A hands-on workshop to align your team on **how** to use Cursor — not just *whether* to use it. The goal is repeatable workflows, shared standards, and measurable velocity gains.

## What "10x" Means Here

This workshop does **not** promise magic. It teaches a system:

| Lever | What it unlocks |
|-------|-----------------|
| **Right mode, right task** | Ask → Plan → Agent → Review instead of one-shot prompting |
| **Shared context** | Rules, `AGENTS.md`, and skills so every engineer gets the same baseline |
| **Tight feedback loops** | Local Agent Review + Bugbot before humans review |
| **Small, verifiable steps** | Plans, checkpoints, tests — not giant undiffable changes |
| **Team memory** | Version-controlled standards that improve over time |

## Workshop Formats

| Format | Duration | Best for |
|--------|----------|----------|
| **Kickoff** | 90 min | First exposure; live demos + 2 exercises |
| **Standard** | Half day (3–4 hrs) | Full curriculum + all exercises |
| **Deep dive** | Full day | Above + MCP, Cloud Agents, team kit setup |

## Prerequisites

- [Cursor](https://cursor.com) installed (latest stable)
- Git access to this repository
- Go 1.21+ (`go version`)
- GitHub (or GitLab/Bitbucket) connected for Bugbot demo (optional)

## Quick Start for Facilitators

1. Read [`FACILITATOR-GUIDE.md`](./FACILITATOR-GUIDE.md)
2. Skim [`CURRICULUM.md`](./CURRICULUM.md) and pick your format
3. Clone this repo; participants work in `webserver/`, `pointers/`, and `hello.go`
4. Copy [`starter-kit/`](./starter-kit/) into the repo root **during Module 3** (not before — let participants experience the "before" state)
5. Use [`adoption/30-60-90-day-plan.md`](./adoption/30-60-90-day-plan.md) to sustain momentum after the session

## Directory Layout

```
workshop/
├── README.md                 ← You are here
├── CURRICULUM.md             ← Module-by-module content
├── FACILITATOR-GUIDE.md      ← Timing, demos, troubleshooting
├── exercises/                ← Hands-on labs (01–05)
├── templates/                ← Copy-paste team standard templates
├── starter-kit/              ← Example .cursor/ setup for Module 3
└── adoption/                 ← Post-workshop rollout plan + rubric
```

## Learning Outcomes

By the end, every participant can:

1. Choose the correct Cursor mode (Ask, Plan, Agent, Debug) for a given task
2. Write effective prompts with `@` context and clear acceptance criteria
3. Add project rules and `AGENTS.md` that encode team conventions
4. Run the **Plan → Implement → Test → Review → PR** workflow end-to-end
5. Know when to escalate to Skills, MCP, or Cloud Agents

## Official Cursor Docs

- [Documentation index](https://cursor.com/llms.txt)
- [Quickstart](https://cursor.com/docs/get-started/quickstart.md)
- [Rules & AGENTS.md](https://cursor.com/docs/rules.md)
- [Skills](https://cursor.com/docs/skills.md)
- [Bugbot](https://cursor.com/docs/bugbot.md)
- [Cloud Agents](https://cursor.com/docs/cloud-agent.md)

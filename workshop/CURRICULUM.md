# Curriculum: Cursor Team Workshop

## Module 0 — Opening (10 min)

### Framing

> **10x is a workflow, not a model.** The fastest engineers using Cursor share three traits: they give precise context, they verify output, and they encode repeat work into rules and skills.

### Ground rules for the session

- Review every diff Agent produces — treat it like a junior engineer's PR
- New chat for new tasks
- When stuck: revert checkpoint → refine prompt → retry (don't pile on corrections)
- Share what works in your team's `#cursor` channel after the workshop

### Keyboard reference card

| Action | Mac | Windows/Linux |
|--------|-----|---------------|
| Open Agent | `Cmd+I` | `Ctrl+I` |
| Inline edit | `Cmd+K` | `Ctrl+K` |
| Switch mode | `Shift+Tab` | `Shift+Tab` |
| Accept Tab suggestion | `Tab` | `Tab` |
| Reject Tab suggestion | `Esc` | `Esc` |

---

## Module 1 — Foundations: The Cursor Toolkit (25 min)

### 1.1 Three ways AI helps you code

| Tool | When to use | Edits files? | Affected by Rules? |
|------|-------------|----------------|-------------------|
| **Tab** | Flow state, boilerplate, imports | Yes (inline) | No |
| **Inline Edit (`Cmd+K`)** | Surgical change on selection | Yes (local) | No |
| **Agent (`Cmd+I`)** | Multi-file features, refactors, tests | Yes | **Yes** |

**Demo:** In `hello.go`, use Tab to complete a function, `Cmd+K` to rename a variable, Agent to extract `main()` into smaller functions.

### 1.2 Agent modes

```mermaid
flowchart TD
    A[New task] --> B{Understand the code?}
    B -->|No| C[Ask mode]
    B -->|Yes, small| D[Agent mode]
    B -->|Yes, large/unclear| E[Plan mode]
    B -->|Bug| F[Debug mode]
    C --> D
    E -->|Approve plan| D
    F --> D
```

| Mode | Purpose | Example prompt |
|------|---------|----------------|
| **Ask** | Read-only exploration | "Explain how `Sqrt` in hello.go converges" |
| **Plan** | Design before code | "Plan adding graceful shutdown to webserver" |
| **Agent** | Implement | "Implement the plan; run `go test`" |
| **Debug** | Evidence-based fixes | "QR images fail intermittently — find root cause" |

### 1.3 Exercise

→ [`exercises/01-getting-started.md`](./exercises/01-getting-started.md)

---

## Module 2 — Context Is Everything (20 min)

### 2.1 The `@` mention system

| Mention | Use when |
|---------|----------|
| `@Files` / `@Folders` | You know the relevant code |
| `@Code` | Specific symbol or selection |
| `@Docs` | Framework docs you've indexed |
| `@Terminals` | Agent should see test/build output |
| `@Git` → Diff with Main | Scoped refactors |
| `@Past Chats` | Continue prior investigation |

**Rule of thumb:** If you know the file, `@` it. If not, let Agent search — but always state acceptance criteria.

### 2.2 Prompt anatomy (the 10x template)

```text
[Goal] What should exist when done?
[Context] @files, constraints, links to tickets
[Constraints] Don't change X; match pattern in Y
[Verification] Run `go test ./...`; manual check at localhost:1718
```

**Bad:** "Fix the webserver"

**Good:** "Add input validation to `webserver/webserver.go` so empty `s` returns HTTP 400. Keep the HTML template unchanged. Run `go build ./webserver/...`."

### 2.3 Indexing and `.cursorignore`

- Cursor indexes your repo for semantic search
- Exclude secrets, large binaries, and `vendor/` via `.cursorignore`
- Smaller index = faster, more relevant search

### 2.4 Exercise

→ [`exercises/02-modes-and-context.md`](./exercises/02-modes-and-context.md)

---

## Module 3 — Team Standardization (30 min)

This is the **highest-ROI module** for engineering managers and tech leads.

### 3.1 The standards stack

| Layer | Location | Scope | Version controlled? |
|-------|----------|-------|---------------------|
| Team Rules | Cursor dashboard | Org-wide | No (dashboard) |
| Project Rules | `.cursor/rules/*.mdc` | Repo | **Yes** |
| AGENTS.md | Repo root (or nested) | Repo / package | **Yes** |
| BUGBOT.md | `.cursor/BUGBOT.md` | PR review | **Yes** |
| Skills | `.cursor/skills/` | Workflows | **Yes** |
| User Rules | Cursor settings | Individual | No |

**Precedence:** Team Rules → Project Rules → User Rules

### 3.2 What belongs in each?

| Put here | Examples |
|----------|----------|
| **AGENTS.md** | Stack, how to run/build/test, branch naming, PR checklist |
| **Rules (.mdc)** | File-scoped patterns: error handling, naming, API shapes |
| **BUGBOT.md** | Review standards: "Go changes need tests", "no `log.Fatal` in libraries" |
| **Skills** | Multi-step workflows: `/add-endpoint`, `/ship-feature`, `/incident-triage` |
| **User Rules** | Personal prefs: concise tone, no unsolicited comments |

### 3.3 Rules best practices

- Keep each rule **under ~500 lines**; split by domain
- Reference files with `@filename` — don't paste entire style guides
- Add rules when Agent **repeats the same mistake twice**
- Use `globs` for file-scoped rules (e.g. `**/*.go`)

### 3.4 Live setup

Copy [`starter-kit/`](./starter-kit/) into the repo root. Walk through:

1. `AGENTS.md` — what Agent always knows
2. `.cursor/rules/go-standards.mdc` — Go-specific conventions
3. `.cursor/BUGBOT.md` — PR review bar
4. `.cursor/skills/add-go-tests/SKILL.md` — repeatable test workflow

### 3.5 Exercise

→ [`exercises/03-team-standards.md`](./exercises/03-team-standards.md)

---

## Module 4 — The 10x Delivery Workflow (30 min)

### 4.1 The canonical loop

```text
1. Ask      → orient in unfamiliar code
2. Plan     → agree on approach (save plan to repo for team visibility)
3. Agent    → implement in small chunks; review diffs live
4. Test     → Agent runs YOUR commands (same as CI)
5. Review   → /agent-review locally
6. PR       → Bugbot on push; humans review last
```

### 4.2 Scenario: Ship a feature in `webserver/`

**Ticket:** Replace deprecated Google Chart QR API with a local QR library.

| Step | Mode | Prompt |
|------|------|--------|
| 1 | Ask | "How does `webserver/webserver.go` generate QR codes? What's the migration risk?" |
| 2 | Plan | "Plan migrating to `github.com/skip2/go-qrcode`. List files, risks, test plan." |
| 3 | Agent | "Implement approved plan. Add tests. Run `go test ./webserver/...`" |
| 4 | Agent Review | `/agent-review` — Quick for typos, Deep before merge |
| 5 | PR | Open PR; Bugbot runs automatically |

### 4.3 Refactoring discipline

For large refactors:

1. **Spend 60% of time on the plan**
2. Use `@Branch (Diff with Main)` to keep scope visible
3. Use **Restore Checkpoint** when Agent drifts
4. Never refactor + feature in one Agent session

### 4.4 Debugging discipline

| Bug type | Approach |
|----------|----------|
| Obvious stack trace | Agent + `@Terminals` + paste error |
| Intermittent / race | **Debug mode** — hypotheses + instrumentation first |
| Cross-service | MCP to logs/metrics + Ask mode orientation |

### 4.5 Exercise

→ [`exercises/04-workflows.md`](./exercises/04-workflows.md)

---

## Module 5 — Advanced: Skills, MCP, Cloud Agents (20 min)

### 5.1 Skills — encode team playbooks

Skills are folders with `SKILL.md`. Agent auto-discovers them or you invoke `/skill-name`.

**When to create a skill:** You've typed the same 5-step prompt more than twice.

### 5.2 Subagents — specialized helpers

Custom agents in `.cursor/agents/`:

- `verifier.md` — confirms work actually runs
- `test-runner.md` — runs tests after changes
- `security-review.md` — readonly security pass

### 5.3 MCP — connect internal systems

`.cursor/mcp.json` connects Agent to Linear, databases, internal APIs.

**Team tip:** Design MCP tools with clear args and predictable output — agents are consumers, not humans clicking UI.

### 5.4 Cloud Agents — async heavy lifting

Use when:

- Task takes >15 min and doesn't need your laptop
- You want a PR opened while you're in meetings
- `@cursor` on GitHub issues/PRs for async fixes

Requires: SCM connected, environment configured, paid plan.

### 5.5 Exercise

→ [`exercises/05-advanced.md`](./exercises/05-advanced.md)

---

## Module 6 — Wrap-up & Adoption (15 min)

### 6.1 Team commitments

Each squad leaves with:

- [ ] `AGENTS.md` merged to `main`
- [ ] At least 2 project rules in `.cursor/rules/`
- [ ] `BUGBOT.md` with 5 team-specific review rules
- [ ] One skill for your most common workflow
- [ ] `#cursor` Slack channel + weekly tip rotation

### 6.2 Measuring success

See [`adoption/metrics-and-rubric.md`](./adoption/metrics-and-rubric.md)

### 6.3 30/60/90 plan

See [`adoption/30-60-90-day-plan.md`](./adoption/30-60-90-day-plan.md)

---

## Appendix: Anti-patterns to call out

| Anti-pattern | Why it fails | Fix |
|--------------|--------------|-----|
| "Just fix everything" | Unreviewable diffs | Plan mode + scoped prompts |
| Correcting Agent 10 times in one chat | Polluted context | Revert → new chat → better prompt |
| No verification step | Silent regressions | Always end with `go test`, lint, or manual check |
| Rules that duplicate linters | Noise, ignored rules | Let linters lint; rules encode *judgment* |
| Sharing API keys in prompts | Security incident | `.cursorignore` + env vars |
| Using Agent for every keystroke | Slower than Tab | Tab for flow, Agent for scope |

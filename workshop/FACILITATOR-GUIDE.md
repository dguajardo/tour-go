# Facilitator Guide

## Before the Session

### 1 week out

- [ ] Confirm Cursor licenses (Team plan recommended for Team Rules + analytics)
- [ ] Send pre-work email (template below)
- [ ] Decide format: 90 min kickoff vs half-day vs full day
- [ ] Assign a "Cursor champion" per squad to own post-workshop adoption

### 1 day out

- [ ] Test demo repo: `go build ./...` passes
- [ ] Verify your Cursor has latest version
- [ ] Prepare screen share: Agent panel visible, font size readable
- [ ] If demoing Bugbot: have a throwaway PR ready

### Pre-work email template

```text
Subject: Cursor Workshop — [Date] — Please complete before we meet

Hi team,

We're running a hands-on Cursor workshop to standardize how we build software with AI.

Before the session (15 min):
1. Install Cursor: https://cursor.com
2. Clone [repo URL]
3. Verify Go works: `go version` (need 1.21+)
4. Open the repo in Cursor
5. Skim workshop/README.md

Bring: laptop, charger, and one real pain point from your current workflow.

See you there!
```

---

## Room Setup

| Item | Recommendation |
|------|----------------|
| **Projection** | Mirror facilitator's Cursor; zoom Agent panel to 125% |
| **Participants** | Max 20 for hands-on; use breakout pairs for exercises |
| **Timing buffer** | +10 min per module for questions |
| **Slack/Teams** | Create `#cursor` channel for live Q&A during exercises |

---

## Module Timing (Half-Day Format)

| Time | Module | Facilitator actions |
|------|--------|---------------------|
| 0:00 | Welcome + Module 0 | Set expectations; poll: "Who uses Agent daily?" |
| 0:10 | Module 1 | Live demo Tab → Cmd+K → Agent on `hello.go` |
| 0:35 | Module 2 | Demo bad vs good prompt side-by-side |
| 0:55 | **Break** | |
| 1:05 | Module 3 | Copy `starter-kit/` live; explain each file |
| 1:35 | Module 4 | Full workflow demo on `webserver/` |
| 2:05 | Module 5 | Show one skill + mention MCP/Cloud (don't over-index) |
| 2:25 | Module 6 | Squad commitments + Q&A |
| 2:40 | End | Share adoption plan link |

---

## Demo Scripts

### Demo 1: Three tools (Module 1, 5 min)

**File:** `hello.go`

1. **Tab:** Start typing `func multiply(x, y int)` — accept suggestion
2. **Cmd+K:** Select `Sqrt` function → "Add a doc comment explaining Newton's method"
3. **Agent:** "Extract the switch statements in main into named functions. Don't change behavior. Run the program to verify."

**Talking point:** Tab is for speed; Agent is for scope. Rules don't affect Tab.

### Demo 2: Bad vs good prompt (Module 2, 5 min)

**Bad prompt (run live, expect mediocre result):**
```text
Make the webserver better
```

**Good prompt:**
```text
In @webserver/webserver.go:
1. Add a /health endpoint returning 200 "ok"
2. Log requests with method and path using log.Printf
3. Don't change the QR template
Run: go build ./webserver/...
```

**Talking point:** Acceptance criteria = verifiable done state.

### Demo 3: Plan before code (Module 4, 8 min)

1. Switch to **Plan mode**
2. Prompt: "Plan adding graceful shutdown to webserver on SIGTERM"
3. Review plan with audience — ask "what's missing?"
4. Approve → switch to Agent → implement
5. Show **Restore Checkpoint** if something goes wrong

**Talking point:** 5 minutes planning saves 30 minutes of correction.

### Demo 4: Team standards (Module 3, 10 min)

```bash
cp -r workshop/starter-kit/AGENTS.md .
cp -r workshop/starter-kit/.cursor .
```

Open new Agent chat. Prompt:
```text
Add a unit test for the QR handler in webserver
```

Point out: Agent now knows to use table-driven tests, `t.Helper()`, and run `go test`.

---

## Exercise Facilitation Tips

| Exercise | Common struggle | Hint to give |
|----------|-----------------|--------------|
| 01 | Can't find Agent panel | `Cmd+I` / View → Agent |
| 02 | Agent changes too much | "Add constraint: only modify files I @mention" |
| 03 | Rules not applying | New chat required; check rule type is "Always Apply" |
| 04 | Tests fail after Agent edit | Paste terminal output; use Debug mode |
| 05 | Skill not found | Check folder name matches `/skill-name` |

**Rule:** Let participants struggle 3–5 min before giving hints. Productive friction builds skill.

---

## Troubleshooting

| Issue | Fix |
|-------|-----|
| Agent can't run terminal | Approve command in prompt; check Run Mode settings |
| Indexing slow on large monorepo | Add `.cursorignore`; index runs in background |
| Rules ignored | Confirm `.mdc` frontmatter; start new chat |
| "Context too long" | New chat; `@` fewer files; remove unused MCP tools |
| Tab not suggesting | Check Tab enabled in status bar; file type supported |
| Corporate proxy blocks MCP | Use project-level MCP with approved allowlist |

---

## Discussion Prompts

Use these to spark team conversation:

1. "What mistake does our Agent make repeatedly?" → candidate for a rule
2. "What prompt do you type every sprint?" → candidate for a skill
3. "What would you want Bugbot to catch that linters can't?" → `BUGBOT.md`
4. "Where should we *not* use Agent?" → security, subtle algorithmic code, etc.

---

## Post-Session Checklist

- [ ] Share recording (if recorded) + workshop repo link
- [ ] Create tracking issue: "Merge AGENTS.md and .cursor/ to main"
- [ ] Schedule 30-min office hours in week 1 post-workshop
- [ ] Add Cursor champion to `#cursor` channel
- [ ] Review Team Analytics after 2 weeks (Team plan)

---

## Customization Notes

Adapt this workshop for your stack:

| This repo (Go) | Your stack |
|----------------|------------|
| `go test ./...` | `npm test`, `pytest`, etc. |
| `go-standards.mdc` | `typescript.mdc`, `python.mdc` |
| `webserver/` exercise | Your smallest service |

Replace templates in `workshop/templates/` and `starter-kit/` with your conventions before the session.

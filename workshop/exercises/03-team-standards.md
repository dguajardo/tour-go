# Exercise 03: Team Standards

**Time:** 25 minutes  
**Module:** 3 — Standardization  
**Files:** `workshop/starter-kit/`

## Objectives

- Install team standards into the repo
- Create one custom rule and one custom skill
- Observe how Agent behavior changes with rules

---

## Part A: Install the Starter Kit (5 min)

From the repo root:

```bash
cp workshop/starter-kit/AGENTS.md .
cp -r workshop/starter-kit/.cursor .
```

Open `.cursor/rules/go-standards.mdc` and read the frontmatter.

**Start a new Agent chat** (rules load at chat start).

---

## Part B: Before vs After (5 min)

1. Prompt (new chat, with starter kit installed):
   ```text
   Add a table-driven unit test for the QR handler in @webserver/webserver.go
   ```

2. Compare Agent output to what it did in Exercise 02:
   - Test file naming?
   - Table-driven structure?
   - Did it run `go test`?

---

## Part C: Write Your Team Rule (10 min)

1. Copy the template:
   ```bash
   cp workshop/templates/rules/go-standards.mdc.example .cursor/rules/my-team-rule.mdc
   ```

2. Edit `my-team-rule.mdc` with **one real convention** your team cares about, e.g.:
   - "All HTTP handlers must set Content-Type explicitly"
   - "Use structured logging with slog, not log.Printf"
   - "Exported functions require godoc comments"

3. Set frontmatter appropriately:
   ```yaml
   ---
   description: Our team's Go HTTP conventions
   globs: webserver/**/*.go
   alwaysApply: false
   ---
   ```

4. New Agent chat → ask it to add a small feature and check if the rule applied

---

## Part D: BUGBOT.md (5 min)

1. Open `.cursor/BUGBOT.md`
2. Add **two rules** specific to your team, for example:
   ```markdown
   - New HTTP endpoints must include a test in the same PR
   - Do not introduce new dependencies without a comment explaining why
   ```
3. Discuss: what should Bugbot catch that `go vet` cannot?

---

## Squad Deliverable

By end of exercise, your squad should have:

- [ ] `AGENTS.md` reviewed (customize build/test commands for your CI)
- [ ] At least 1 rule in `.cursor/rules/`
- [ ] At least 2 bullets in `BUGBOT.md`

**Do not merge yet** — we'll consolidate across squads in Module 6.

---

## Debrief Questions

- What belongs in a rule vs in `AGENTS.md` vs in a linter config?
- How do we keep rules from growing into an unreadable wall of text?
- Who owns reviewing rule changes — same as CODEOWNERS?

## Stretch Goal

Create a skill from `workshop/templates/skills/ship-feature/SKILL.md.example` for your team's feature workflow.

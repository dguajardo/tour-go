# Exercise 04: The 10x Delivery Workflow

**Time:** 30 minutes  
**Module:** 4 — Workflows  
**Files:** `webserver/webserver.go`

## Objectives

- Execute Ask → Plan → Agent → Test → Review end-to-end
- Practice checkpoint recovery
- Simulate a PR-ready change

---

## Scenario

**Ticket:** WEB-42 — Add request timeout and graceful shutdown to the QR webserver.

---

## Step 1: Ask (5 min)

New chat, **Ask** mode:

```text
@webserver/webserver.go

I'm adding graceful shutdown and a 5s request timeout.
What existing patterns should I follow?
What could break with the current ListenAndServe setup?
```

Note 2–3 risks Agent identifies.

---

## Step 2: Plan (5 min)

New chat, **Plan** mode:

```text
Plan implementing WEB-42 for @webserver/webserver.go:

Requirements:
- Use http.Server with ReadHeaderTimeout and a sensible WriteTimeout
- Graceful shutdown on SIGINT/SIGTERM (15s drain timeout)
- Preserve existing / and QR behavior
- Add tests for shutdown behavior where practical

Output: file list, implementation order, test plan, risks.
Save the plan to docs/plans/WEB-42-graceful-shutdown.md
```

Review the plan as a team. **Approve or edit before implementing.**

---

## Step 3: Agent (10 min)

New chat, **Agent** mode:

```text
Implement the plan in @docs/plans/WEB-42-graceful-shutdown.md

Constraints:
- Only modify webserver/ and docs/plans/
- Match @.cursor/rules/go-standards.mdc

Verification:
go test ./webserver/... -v
go build -o /tmp/qr-webserver ./webserver/...
```

Review diffs incrementally. Queue follow-ups instead of interrupting mid-command.

---

## Step 4: Test & Review (5 min)

1. Run tests yourself:
   ```bash
   go test ./webserver/... -v
   ```

2. Manual smoke test:
   ```bash
   go run ./webserver/... &
   sleep 1
   curl -s localhost:1718/health || curl -s "localhost:1718/?s=workshop"
   kill %1
   ```

3. Run **Agent Review** (`/agent-review`) or compare diff vs main:
   ```text
   @Branch (Diff with Main)
   Review this change for: error handling, test coverage, breaking changes.
   ```

---

## Step 5: PR Simulation (5 min)

Write a PR description (paste in chat or shared doc):

```markdown
## Summary
- Adds graceful shutdown and request timeouts to QR webserver

## Test plan
- [ ] go test ./webserver/... -v
- [ ] Manual: start server, curl /, send SIGTERM, confirm clean exit

## Cursor
- [ ] Agent Review run
- [ ] Plan saved to docs/plans/
```

If your org uses Bugbot: discuss what it would flag from `BUGBOT.md`.

---

## Debrief Questions

- Where would you have lost time without Plan mode?
- When did you use Restore Checkpoint?
- What's your team's definition of "done" for an Agent-assisted PR?

## Stretch Goal

Implement the QR API migration from Exercise 02 Part C in a **separate** branch and PR — never mix refactors.

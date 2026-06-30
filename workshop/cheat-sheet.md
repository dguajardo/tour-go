# The 10x Prompt Cheat Sheet

Print or pin in `#cursor`.

---

## Prompt Template

```text
Goal: [What exists when done — one sentence]

Context:
@file-or-folder
[Links to ticket, Figma, error logs]

Constraints:
- Only modify [scope]
- Match pattern in @example/file
- Do not [explicit anti-goals]

Verification:
- [exact command: go test ./pkg/... -v]
- [manual check if needed]
```

---

## Mode Picker

| I need to… | Mode |
|------------|------|
| Understand code | **Ask** |
| Design a feature | **Plan** |
| Write/fix code | **Agent** |
| Hunt a nasty bug | **Debug** |
| Change 1–5 lines | **Cmd+K** |
| Keep typing flow | **Tab** |

---

## @ Mention Quick Reference

| Mention | When |
|---------|------|
| `@Files` | You know the file |
| `@Folders` | Scoped to a package |
| `@Code` | Specific symbol |
| `@Terminals` | Agent needs build output |
| `@Branch` | Refactor scoped to your diff |
| `@Docs` | Framework documentation |

---

## Session Hygiene

- **New chat** = new task
- **Restore Checkpoint** > 5 correction messages
- **Review diffs** as they stream — don't wait until the end
- **Run verification yourself** — Agent lying about tests is a known failure mode

---

## Team Standards Quick Reference

| File | Purpose |
|------|---------|
| `AGENTS.md` | Always-on project context |
| `.cursor/rules/*.mdc` | File-scoped conventions |
| `.cursor/BUGBOT.md` | PR review standards |
| `.cursor/skills/` | Repeatable workflows |
| Team Rules (dashboard) | Org-wide enforced policies |

---

## Pre-PR Checklist

- [ ] Plan saved (if multi-file)
- [ ] Tests pass locally
- [ ] `/agent-review` or diff reviewed vs main
- [ ] PR has summary + test plan
- [ ] No secrets, no unrelated refactors

---

## Escalation Path

```text
Tab/Cmd+K  →  Agent  →  Plan  →  Skill  →  Subagent  →  Cloud Agent
  small        medium      large     repeat     verify       async
```

Don't jump to Cloud Agent for a one-line fix.

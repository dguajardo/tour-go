# 30 / 60 / 90 Day Adoption Plan

Post-workshop rollout to make Cursor standards stick.

---

## Days 1–30: Foundation

### Week 1

| Action | Owner | Done |
|--------|-------|------|
| Merge `AGENTS.md` + `.cursor/` from workshop to `main` | Tech lead | |
| Create `#cursor` Slack channel | EM | |
| Schedule weekly 15-min "Cursor tip" in team standup | Champion | |
| Enable Bugbot on default branch (if not already) | DevOps | |

### Week 2

| Action | Owner | Done |
|--------|-------|------|
| Each engineer ships 1 PR using Plan → Agent → Review workflow | All | |
| Collect "Agent repeated this mistake" → add 1 rule | Champion | |
| Review Team Analytics baseline (Team plan) | EM | |

### Week 3–4

| Action | Owner | Done |
|--------|-------|------|
| Add 1 team skill for most common workflow | Champion | |
| Document "when NOT to use Agent" for your domain | Tech lead | |
| Retro: what prompts/rules saved the most time? | Team | |

**Success criteria (Day 30):**

- 100% of repos have `AGENTS.md`
- 80%+ of engineers used Agent on at least 2 PRs
- At least 3 project rules merged
- Bugbot running on all active repos

---

## Days 31–60: Scale

### Standards

| Action | Owner |
|--------|-------|
| Add Team Rules in Cursor dashboard for org-wide policies | Eng manager |
| Assign CODEOWNERS for `.cursor/rules/` | Tech lead |
| Create rules per package in monorepos (nested `AGENTS.md`) | Squad leads |

### Workflows

| Action | Owner |
|--------|-------|
| Mandate Agent Review before opening PR (honor system → CI nudge) | Team |
| Add `/ship-feature` or equivalent skill per squad | Champions |
| Pilot Cloud Agent on low-risk issues (docs, test fixes) | 1 squad |

### Measurement

| Metric | Target |
|--------|--------|
| PR cycle time | 10% reduction vs Day 0 baseline |
| Bugbot findings resolved pre-human-review | >50% |
| Rules/skills PRs | 2+ improvements/month |

---

## Days 61–90: Optimize

### Advanced

| Action | Owner |
|--------|-------|
| Configure 1–2 approved MCP servers (Linear, internal API) | Platform |
| Set up Cloud Agent environment for main service repo | DevOps |
| Create custom subagents: verifier, test-runner | Champions |

### Governance

| Action | Owner |
|--------|-------|
| Quarterly rules audit — remove stale rules | Tech lead |
| Security review of MCP + hooks | Security |
| Update workshop materials from team learnings | Champion |

### Culture

| Action | Owner |
|--------|-------|
| "Prompt of the month" shared in engineering all-hands | Champion |
| Onboard new hires with Exercise 01–03 as self-serve | EM |
| Blameless postmortem if Agent-assisted change causes incident | Team |

**Success criteria (Day 90):**

- Cursor workflow is default, not optional
- Rules/skills maintained like any other code
- Measurable velocity or quality improvement documented
- New hires productive with Agent in week 1

---

## Red Flags (intervene early)

| Signal | Response |
|--------|----------|
| Engineers bypassing rules with long ad-hoc prompts | Simplify rules; add missing skill |
| Large unreviewed Agent diffs merging | Require Plan mode for 5+ file changes |
| "Cursor made a mess" incidents | Reinforce checkpoint + verification training |
| Rules file >500 lines | Split into composable rules |
| No one updating `AGENTS.md` | Treat as living doc; PR template reminder |

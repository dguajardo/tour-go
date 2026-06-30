# 10x Engineer Rubric & Team Metrics

How to assess Cursor maturity — for individuals and teams.

---

## Individual Rubric

Rate yourself 1–4 in each dimension. **Target: 3+ across the board by Day 60.**

| Level | Label | Behavior |
|-------|-------|----------|
| 1 | Ad hoc | Uses Tab; occasional Agent; no verification habit |
| 2 | Consistent | Uses Agent with clear prompts; runs tests sometimes |
| 3 | Systematic | Plan → Agent → Review loop; uses @ context; contributes rules |
| 4 | Multiplier | Writes skills; mentors others; improves team standards |

### Dimensions

#### 1. Mode fluency
- **1:** Only uses Agent for everything
- **3:** Picks Ask/Plan/Agent/Debug appropriately
- **4:** Teaches others when to use each mode

#### 2. Prompt quality
- **1:** Vague prompts ("fix this")
- **3:** Uses goal + constraints + verification template
- **4:** Prompts become team skills or docs

#### 3. Verification discipline
- **1:** Trusts Agent output without running checks
- **3:** Always runs project test/lint commands
- **4:** Uses verifier subagent; catches others' missed checks

#### 4. Standards contribution
- **1:** No rules or AGENTS.md awareness
- **3:** Has contributed a rule or BUGBOT.md item
- **4:** Maintains skills; reviews others' rule PRs

#### 5. Scope control
- **1:** Large undiffable Agent changes
- **3:** Checkpoints, small PRs, Plan for big work
- **4:** Helps team recover from Agent drift incidents

---

## Team Metrics

Track monthly. Compare to pre-workshop baseline.

### Velocity (use with caution)

| Metric | Source | Notes |
|--------|--------|-------|
| PR cycle time | GitHub/GitLab | Shorter isn't always better — watch quality |
| Time to first review | GitHub/GitLab | |
| Issues closed per sprint | Jira/Linear | Correlate with Agent adoption, not causation |

### Quality

| Metric | Source | Target trend |
|--------|--------|--------------|
| Post-merge bugs from Agent-assisted PRs | Incident tracker | Decrease |
| Bugbot findings per PR | Bugbot dashboard | Decrease over time (team learns) |
| Human review rounds per PR | GitHub | Stable or decrease |
| Test coverage on new code | CI | Stable or increase |

### Adoption

| Metric | Source | Target |
|--------|--------|--------|
| % engineers active in Cursor (Team plan) | Team Analytics | >80% |
| PRs with Agent Review before push | Self-report / survey | >70% by Day 60 |
| Rules/skills PRs merged | Git history | 2+/month |
| `AGENTS.md` last updated | Git blame | <30 days |

---

## Qualitative Signals

**Healthy team:**
- Engineers share prompts in `#cursor` without embarrassment
- Rules evolve from real mistakes, not hypothetical policies
- Juniors ship faster with Agent + standards, not slower from confusion
- Seniors focus review on architecture, not formatting (linters + rules handle that)

**Unhealthy team:**
- Secret "mega prompts" individuals hoard
- Rules ignored because they're too long or wrong
- Agent used to bypass code review ("Agent said it's fine")
- Blame on tooling when verification was skipped

---

## Monthly Retro Prompts

1. Best prompt or skill we added this month?
2. Worst Agent failure — what rule would prevent it?
3. Who helped someone else level up their Cursor workflow?
4. One rule/skill to delete or simplify?

---

## Certification (optional)

Award **Cursor Certified** internally when an engineer:

- [ ] Completes all 5 workshop exercises
- [ ] Ships 3 PRs using the full workflow
- [ ] Contributes 1 merged rule or skill
- [ ] Scores 3+ on all rubric dimensions (self + peer check)

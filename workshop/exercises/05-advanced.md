# Exercise 05: Advanced Capabilities

**Time:** 20 minutes  
**Module:** 5 — Skills, MCP, Cloud Agents

## Objectives

- Create and invoke a Skill
- Understand when MCP and Cloud Agents earn their complexity
- Set up one subagent concept

---

## Part A: Create a Skill (10 min)

1. Create the skill directory:
   ```bash
   mkdir -p .cursor/skills/go-test-and-build
   ```

2. Create `.cursor/skills/go-test-and-build/SKILL.md`:

   ```markdown
   ---
   name: go-test-and-build
   description: Run Go tests and build for the package under active development. Use after Go code changes.
   ---

   # Go Test and Build

   ## When to use
   After modifying any `.go` file.

   ## Steps
   1. Identify the package path from changed files (e.g. `./webserver/...`)
   2. Run: `go test <package>/... -v`
   3. If tests pass: `go build <package>/...`
   4. Report failures with the full test output — do not claim success without running commands

   ## Constraints
   - Fix test failures before declaring done
   - Do not use `go run` unless the user asked for a smoke test
   ```

3. New Agent chat. After any small Go change, type `/go-test-and-build` or ask Agent to use the skill.

---

## Part B: Subagent Concept (5 min)

Read `workshop/templates/agents/verifier.md.example`.

Discuss with your squad: would a `verifier` subagent help your repo?

Optional: copy and customize:
```bash
mkdir -p .cursor/agents
cp workshop/templates/agents/verifier.md.example .cursor/agents/verifier.md
```

---

## Part C: MCP & Cloud Agents — Team Decision (5 min)

Answer these as a squad (no implementation required unless you have infra ready):

| Question | Your answer |
|----------|-------------|
| What internal system would benefit from MCP? (Linear, DB, logs) | |
| Who approves MCP servers for the team? | |
| What tasks would you delegate to Cloud Agents? | |
| What must be in `AGENTS.md` before Cloud Agents are useful? | |

Reference: [MCP docs](https://cursor.com/docs/mcp.md) · [Cloud Agent setup](https://cursor.com/docs/cloud-agent/setup.md)

---

## Debrief Questions

- What's the difference between a Rule, a Skill, and a Subagent?
- Which repetitive workflow will your squad encode as a skill first?
- What guardrails do you need before enabling Cloud Agents on your main repo?

## Stretch Goal

Configure one MCP server from the [Cursor Marketplace](https://cursor.com/marketplace) if your team plan allows it.

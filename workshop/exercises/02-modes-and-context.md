# Exercise 02: Modes and Context

**Time:** 20 minutes  
**Module:** 2 — Context  
**Files:** `webserver/webserver.go`

## Objectives

- Write prompts using the 10x template
- Use `@` mentions effectively
- Compare results with and without explicit context

---

## Part A: The Bad Prompt Experiment (5 min)

1. New Agent chat — **no** `@` mentions
2. Prompt exactly:
   ```text
   Make the webserver better
   ```
3. Let Agent run. Observe: what did it change? Was it what you wanted?

4. **Restore Checkpoint** or `git checkout -- webserver/`

---

## Part B: The 10x Prompt (10 min)

1. New Agent chat
2. Use this prompt (adapt verification to your environment):

   ```text
   Goal: Add observability to @webserver/webserver.go

   Changes:
   1. Add GET /health that returns 200 with body "ok"
   2. Wrap QR handler to log: method, path, and query param "s" (use log.Printf)
   3. Do not change the HTML template or QR generation logic

   Constraints:
   - Only modify webserver/webserver.go
   - Match existing code style (tabs vs spaces as in file)

   Verification:
   - go build ./webserver/...
   - go run ./webserver/... &
   - curl localhost:1718/health
   - curl "localhost:1718/?s=test"
   ```

3. Review each diff before accepting
4. Run verification commands yourself — don't trust "it should work"

---

## Part C: Ask → Plan Preview (5 min)

1. New chat, **Ask** mode:
   ```text
   @webserver/webserver.go
   The QR API uses chart.apis.google.com which is deprecated.
   What are the risks and options for replacing it?
   ```
2. New chat, **Plan** mode:
   ```text
   Plan migrating webserver QR generation to github.com/skip2/go-qrcode.
   Include: files to change, test plan, rollback strategy.
   Don't implement yet.
   ```
3. Read the plan — would you approve it in a real PR?

---

## Debrief Questions

- What did the bad prompt optimize for vs what you actually needed?
- Which part of the 10x template mattered most: Goal, Constraints, or Verification?
- When would you skip `@` mentions and let Agent search?

## Deliverable

Paste your best prompt from Part B into your team's shared doc or `#cursor` channel.

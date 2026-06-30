# Exercise 01: Getting Started with Cursor

**Time:** 15 minutes  
**Module:** 1 — Foundations  
**Files:** `hello.go`, `pointers/pointers.go`

## Objectives

- Open and use the Agent panel
- Try Tab, Inline Edit, and Agent on the same file
- Switch between Ask and Agent modes

---

## Part A: Tab and Inline Edit (5 min)

1. Open `hello.go`
2. Below the `add` function, start typing:
   ```go
   func multiply(x, y int) int {
   ```
3. Accept Tab's suggestion if one appears
4. Select the `Sqrt` function (lines 72–80)
5. Press `Cmd+K` (Mac) or `Ctrl+K` (Win/Linux)
6. Prompt: `Add a godoc comment explaining this uses Newton's method`
7. Accept or tweak the result

**Reflection:** Was Inline Edit faster than asking Agent for a one-line change?

---

## Part B: Ask Mode (5 min)

1. Open a **new chat**
2. Switch to **Ask** mode (`Shift+Tab`)
3. Prompt:
   ```text
   @pointers/pointers.go
   Explain how slice defaults work in the main function.
   Draw a simple diagram of what happens when b[0] is changed to "XXX".
   ```
4. Read the response — do not let it edit files

**Check:** Did Ask mode avoid making file changes?

---

## Part C: Agent Mode (5 min)

1. Open a **new chat** in **Agent** mode
2. Prompt:
   ```text
   In @hello.go, extract the three switch blocks in main() into named functions:
   - printOS()
   - printSaturday()
   - printGreeting()

   Keep main() readable. Don't change any output.
   Run: go run hello.go
   ```
3. Watch diffs as they appear — approve or reject individual changes
4. If output differs from before, use **Restore Checkpoint** and refine your prompt

---

## Debrief Questions

- When did Tab feel faster than Agent?
- What would you add to your prompt if Agent changed too much?
- Did you need a new chat when switching from Ask to Agent?

## Stretch Goal

Use Agent to add a `//go:build` tag or separate `main` concerns into a `greet` package — only if you finish early.

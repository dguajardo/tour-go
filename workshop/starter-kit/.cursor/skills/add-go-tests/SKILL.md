---
name: add-go-tests
description: Add table-driven Go tests for a package or function. Use when the user asks for tests or test coverage.
---

# Add Go Tests

## When to use

- User asks to add, improve, or fix tests
- After implementing a new function or HTTP handler

## Workflow

1. Read the target file and identify exported and critical unexported behavior
2. Check for existing `*_test.go` files — extend rather than duplicate
3. Write table-driven tests with descriptive `name` fields
4. For HTTP handlers: use `httptest.NewRecorder` and `httptest.NewRequest`
5. Run: `go test <package>/... -v`
6. If tests fail, fix implementation or tests — report actual command output

## Test structure

```go
func TestFunctionName(t *testing.T) {
    tests := []struct {
        name    string
        input   ...
        want    ...
        wantErr bool
    }{
        {name: "descriptive case name", ...},
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // test body
        })
    }
}
```

## Constraints

- Do not change production behavior unless fixing a verified bug
- Do not use `t.Skip()` to avoid failing tests
- Match test style in existing `*_test.go` files if present

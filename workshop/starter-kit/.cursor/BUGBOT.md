# Bugbot Review Standards

Apply these rules when reviewing pull requests in this repository.

## General

- Changes must not introduce secrets, API keys, or credentials
- Do not disable or bypass tests to make CI pass
- Prefer minimal diffs — flag unrelated refactors bundled with features

## Go

- New exported symbols require godoc comments
- Error paths must be handled — flag ignored errors (`_ = err`)
- `log.Fatal` only allowed in `main()` functions
- New HTTP endpoints require tests in the same PR

## Testing

- Table-driven tests preferred for functions with multiple cases
- Tests must be deterministic — flag sleeps without synchronization in unit tests
- If production code changes behavior, tests must reflect the new behavior

## Dependencies

- New `go.mod` dependencies need justification in the PR description
- Flag deprecated or unmaintained packages

## Security

- Flag user input used in URLs or HTML without validation/escaping
- Flag hardcoded external API URLs that should be configurable
- SQL/query construction must use parameterized queries (if applicable)

## Workshop-specific

- Do not modify `workshop/` directory unless the PR is explicitly for workshop materials

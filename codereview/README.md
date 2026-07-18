# AI Code Review

CLI tool that sends git diffs to an OpenAI-compatible LLM (Llama via Ollama by default) and returns structured review feedback.

## Prerequisites

1. Install [Ollama](https://ollama.com/)
2. Pull a Llama model:

```bash
ollama pull llama3.2
```

## Local usage

Review unstaged changes against `master`:

```bash
go run ./cmd/codereview --base origin/master
```

Review staged changes:

```bash
go run ./cmd/codereview --staged
```

Review specific files:

```bash
go run ./cmd/codereview --files webserver/webserver.go
```

Build a binary:

```bash
go build -o codereview ./cmd/codereview
./codereview --base origin/master
```

## Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| `CODE_REVIEW_API_URL` | `http://localhost:11434` | OpenAI-compatible API base URL |
| `CODE_REVIEW_API_KEY` | _(empty)_ | API key (required for cloud providers) |
| `CODE_REVIEW_MODEL` | `llama3.2` | Model name |

### Ollama (local Llama)

```bash
export CODE_REVIEW_API_URL=http://localhost:11434
export CODE_REVIEW_MODEL=llama3.2
go run ./cmd/codereview --staged
```

### Cloud providers (Together, Groq, OpenAI, etc.)

```bash
export CODE_REVIEW_API_URL=https://api.together.xyz
export CODE_REVIEW_API_KEY=your-key
export CODE_REVIEW_MODEL=meta-llama/Llama-3.3-70B-Instruct-Turbo
go run ./cmd/codereview --base origin/master
```

## GitHub Actions

The workflow in `.github/workflows/code-review.yml` posts an AI review comment on every pull request.

Add these repository secrets/variables:

| Name | Type | Example |
|------|------|---------|
| `CODE_REVIEW_API_URL` | secret | `https://api.groq.com/openai` |
| `CODE_REVIEW_API_KEY` | secret | your API key |
| `CODE_REVIEW_MODEL` | variable | `llama-3.3-70b-versatile` |

If `CODE_REVIEW_API_URL` is not set, the workflow skips the review step.

## Output format

Reviews include:

- **Summary** — what changed
- **Critical issues** — bugs and security risks
- **Suggestions** — maintainability improvements
- **Test gaps** — missing coverage
- **Verdict** — `APPROVE`, `REQUEST_CHANGES`, or `NEEDS_DISCUSSION`

Human reviewers should always validate AI feedback before merging.

# Terminus

Terminus is a local code-review broker with a CLI and a stdio MCP server. It reviews a Git changeset against qualities defined in a separate canon. See the [overview](docs/current/overview.md) for how reviews run and [territory coverage](docs/current/territory-coverage.md) for which files the project's qualities reach.

## Build and test

You'll need Git and at least the Go version in [go.mod](go.mod). The tests supply their own canon and reviewers.

- `make build` installs `terminus` with `go install ./...`. Use `go build ./...` to compile without installing.
- `make test` runs the CI checks, `go test ./... -count=1` followed by `go vet ./...`.
- Use `make clean` only with a dedicated `GOBIN`. It removes every file matching `$(GOBIN)/*`.

Some tests commit to temporary Git repositories. If signing blocks those commits, disable it for the test run only with `GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=commit.gpgSign GIT_CONFIG_VALUE_0=false make test`.

## MCP and review data

Use `github.com/michaelquigley/df/dl` for logging and `github.com/michaelquigley/df/dd` for YAML and JSON. MCP responses and persisted results share the [report codec](internal/report/codec.go). Keep the [MCP schemas](internal/mcpserver/schemas.go) in sync with the codec's output. Do not add parallel `json` tags to project payloads.

Test MCP changes with a fresh `terminus serve` process built from the checkout. An existing server can still be running an older binary. Let active reviews finish before replacing it.

`terminus review --kind working-tree` exits successfully for both `clean` and `not_clean`. Check which qualities ran. A `clean` verdict means no blocking findings, even when coverage has gaps.

Keep review records and private canon text outside the repository. Each `_prompt.md` embeds the selected qualities.

## Repository constraints

- You may add unranked [roadmap items](docs/future/) and move assigned work into Building and Evaluating. Other moves require Michael's direction. Never edit `docs/future/.ranger/order.yaml` or delete items.
- Never run `git push`. Run `git commit` only on Michael's explicit instruction for that specific commit.

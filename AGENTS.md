# terminus

Terminus is a local MCP code-review broker. It reviews a finite changeset against a central canon of qualities and returns a `clean` verdict when there are no blocking findings.

## Orientation

Before making changes, read the latest entries in `docs/journal/`. Check them against the code and `docs/current/`. The code wins if they disagree.

Start with [the overview](docs/current/overview.md) for current behavior and [territory coverage](docs/current/territory-coverage.md) for what a review covers. Forward-looking work lives in `docs/future/`.

If you came through Zodiac, keep your assigned role. For staged work, read the design and work order named in the handoff, check what earlier stages delivered and take only the assigned stage.

## Roadmap

This repo uses Ranger v1 with one Markdown file per item in `docs/future/roadmap/`. Each file starts with YAML frontmatter.

You may add items freely: write the file directly with required `title`, `state: inbox`, and `created:` (today, YYYY-MM-DD), optional `tags`/`source`/`log`, and a body that is a small, clear prompt -- the problem or solution to execute, not documentation of it; trust the code and the day's journal entry for what's discoverable, and point a `log:` stamp at the specific journal entry when a card leans on hard-won context. Everything above the first `##` heading is the prompt; supporting material that isn't the prompt goes in named sections below it (`## why` for justification, `## background` for a longer description), which are conventional, never required, and never validated. The filename is the slug of the title (lowercase ASCII, hyphens; discard every other character); never overwrite an existing file. Read sibling items for the shape.

Hard rules: never touch `order.yaml` (priority is the operator's judgment, set at triage); never commit roadmap changes unless directed — the uncommitted diff is the review queue; never delete items; edits change only the lines that express them. Label the kind from the house set when one fits: defect, documentation, enhancement, epic, feature, story; add `spike` alongside it when the work carries unknowns that need discovery.

## Go conventions and checks

Use `github.com/michaelquigley/df/dl` for logging and `github.com/michaelquigley/df/dd` for YAML/JSON marshaling and unmarshaling. MCP responses and persisted review results share the [report codec](internal/report/codec.go). Keep project payloads on that path without parallel `json` tags.

- `make build` installs the binary with `go install ./...`.
- `make test` is the CI test target. It runs `go test ./... -count=1` followed by `go vet ./...`.

When changing MCP behavior, test with a fresh `terminus serve` process built from the checkout. An existing server can still be running the previous binary.

## Review and handoff

Use Mercurius for designs and work orders. For implementation, run `make test` and review the changes with `terminus review --kind working-tree` or the equivalent MCP tools. Check the verdict and which qualities ran. The command can succeed with `not_clean`, and a `clean` review can have coverage gaps. Keep Terminus review records and private canon text out of the repo.

For work on Terminus itself, Michael delegates routine findings and follow-up rounds to the agent, even when `collect_review` asks for a decision before each fix. If Michael requests a walkthrough, present one finding at a time and wait for his decision before acting or moving on.

- Verify findings against the work and fix oversights. After changing the implementation, rerun `make test` and Terminus. You may veto an unfounded finding, even a blocker. You may also veto a finding if the fix clearly costs more than the protection warrants and the risk is yours to accept.
- Ask Michael before changing intent, reversing a decision, weakening a guarantee, adding substantial complexity or accepting consequential risk. Bring him a review that has stopped making progress.
- Report each round before starting another. Give the actual verdict, fixes, vetoes and open questions. Record each Terminus veto in the journal with the run and finding IDs, who decided and why. A veto leaves the verdict unchanged.
- Stop on a successful verdict or when only vetoed findings remain. Hand back the stage with the checks, review IDs, verdicts and vetoes. The design agent examines the implementation before Michael reviews and accepts it.

## Project memory

Keep durable project memory only in `docs/journal/YYYY-MM-DD.md`. Append if today's file exists. Never use harness-local storage or memory tools for this project, even if the harness recommends them.

Write only what the next agent would get wrong or waste time rediscovering. Skip change inventories, session transcripts and anything recoverable from the code, diff, `docs/current/` or Git history. Keep entries short and self-contained.

- **Decisions whose rationale isn't visible in the result** — why a value was chosen, what a line guards against, why something that looks like dead code or a no-op is load-bearing.
- **Deliberate non-actions** — a change you considered and chose not to make, so the next agent doesn't "fix" it. An unchanged file leaves no trace in a diff.
- **Couplings that span files** — two places that must move together, an ordering that matters, an assumption one file makes about another.
- **Live state** — what's unverified, unfinished, or waiting on something external.

Write entries without waiting for approval. Michael reviews them at commit time.

## Commits

Leave changes in the working tree for Michael to review and commit. Staging is fine. Report what changed. Never run `git push`. Run `git commit` only if Michael explicitly instructs you to make that specific commit. Approval of a change alone gives no such permission.

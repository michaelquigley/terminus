# terminus

Terminus is a local MCP code-review broker. It reviews a finite changeset against a central canon of qualities and returns a `clean` verdict when there are no blocking findings.

## Orientation

Before making changes, read the latest entries in `docs/journal/`. Check them against the code and `docs/current/`. The code wins if they disagree.

Start with [the overview](docs/current/overview.md) for current behavior and [territory coverage](docs/current/territory-coverage.md) for what a review covers. Forward-looking work lives in `docs/future/`.

If you came through Zodiac, keep your assigned role. The roadmap has moved to Ranger v2. If you're resuming earlier work, reread the roadmap instructions below before writing. A staged handoff gives the item directory and stage number.

## Roadmap

`docs/future/.ranger/version.yaml` selects Ranger v2 with `version: 2`. Each item lives in `docs/future/<slug>/index.md`. See [multiple review passes](docs/future/multiple-review-passes/index.md) for a real item with a milestone, a related item and supporting material.

### Capture and edit

Check for existing work first. You may add unranked items freely. For the directory name, lowercase the title, keep ASCII letters, digits, spaces and hyphens, replace spaces with hyphens, collapse runs of hyphens and trim them from both ends. Retitle a new item on collision. Never overwrite an item. Keep its directory name when editing its title.

- Start with YAML frontmatter containing `title`, `state: inbox` and `created` (today, YYYY-MM-DD). Use lowercase titles except for symbols.
- Use the `tags` list for the kind when one fits. Choose from defect, documentation, enhancement, epic, feature, punchlist and story. Add `spike` for unknowns that need discovery. Optional `source` and `milestone` are strings. `subsystem` takes a list.
- Keep the prompt above the first `##` heading short and actionable. Put supporting material under optional headings such as `## why` or `## background`. Use a sparse `log` with `stamp` and `note` to point to journal context. Put open requests for Michael in the `needs` list and clear them when answered.
- Link related items inline with `[title](../other-slug/index.md)`. Keep assets in the item directory. Change only the relevant lines and preserve history.

### Moving and ranking

The lanes are `inbox`, `horizon`, `pending`, `building` and `evaluating`. The implementer moves an assigned item to Building when implementation starts and to Evaluating when the whole change lands for use. An accepted stage alone doesn't move the item. Follow Michael's direction on other moves. On a move, update `state` and set `since` to today. Preserve `created` and rank.

Michael sets priorities and decides retirement. Never edit `docs/future/.ranger/order.yaml`, which ranks directory names across lanes. Keep the whole directory through evaluation. Never delete items. Leave roadmap edits uncommitted for review.

### Staged work

Start at `index.md`. Read `design.md`, `plan.md` and the assigned file in `stages/`. The plan's `stages` list gives filenames without extensions in execution order. Check what earlier stages delivered and take only the assigned stage.

Give each stage YAML frontmatter with a `title`. The design agent records `mercurius: <verdict> <session-id>` in the plan. The implementer records `status: started`, then `status: built` and `terminus: <verdict> <run-id>` in the stage. Record actual verdicts. Only after Michael accepts the stage does the design agent add `accepted: YYYY-MM-DD`.

## Go conventions and checks

Use `github.com/michaelquigley/df/dl` for logging and `github.com/michaelquigley/df/dd` for YAML/JSON marshaling and unmarshaling. MCP responses and persisted review results share the [report codec](internal/report/codec.go). Keep project payloads on that path without parallel `json` tags.

- `make build` installs the binary with `go install ./...`.
- `make test` is the CI test target. It runs `go test ./... -count=1` followed by `go vet ./...`.

When changing MCP behavior, test with a fresh `terminus serve` process built from the checkout. An existing server can still be running the previous binary.

## Review and handoff

Use Mercurius for designs and plans, including all listed stages. For implementation, run `make test` and review the changes with `terminus review --kind working-tree` or the equivalent MCP tools. Check the verdict and which qualities ran. The command can succeed with `not_clean`, and a `clean` review can have coverage gaps. Keep Terminus review records and private canon text out of the repo.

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

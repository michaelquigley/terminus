---
title: Remove workflow instructions from MCP discovery and results
status: built
terminus: clean 8926d4c3038f
accepted: 2026-12-28
---
# Stage 1

Read the [design](../design.md) and [plan](../plan.md). Deliver the two field removals and all three tool descriptions together.

Before editing Go code, build the current binary. Use the disposable setup below to start and collect a dummy review. Save the review ID and response. Leave the completed record in the temporary log directory for the upgrade check.

## Broker and MCP

1. In `internal/broker/types.go` and `review.go`, remove `StartReviewResponse.NextAction`, `CollectReviewResponse.Guidance`, their assignments and the `reviewGuidance` and `triageGuidance` helpers. Preserve `orderTriage` and both paths that set `NextFinding`.
2. In `internal/mcpserver/mcpserver.go`, remove `StartReviewOutput.NextAction` and its mapping. In `schemas.go`, remove both retired keys from `properties` and `required` in `startReviewOutputSchema` and `collectResponseSchema()` respectively. Keep input contracts and validation unchanged.
3. Read the descriptions as a caller sees them through `tools/list`, including argument descriptions. Keep inputs, defaults, effects, constraints and recovery. Remove directions about reporting, approval, sequencing calls, investigating gaps and proposing or repeating work. Keep reviewer and caller text intact, even when it suggests an action.

| Tool | Facts worth keeping in discovery |
| --- | --- |
| `start_review` | Repository, starting points, paths requirement, named rubric and ad hoc precedence and blocking defaults. Working-tree scope includes untracked files. The response supplies a review ID and a wait command. |
| `collect_review` | Listing versus collection, running conflict and recovery, blocking-first order, meaning of `clean` and `next_finding`. Rubric coverage records starting points at dispatch. Ad hoc coverage is unassessed and older records may lack coverage. |
| `audit_coverage` | Read-only full tracked tree with current rubric, exclusions, dead patterns and optional per-file map. No reviewer, review record or canon edits. Keep both annotations. |

## Checks

Extend the existing tests in `internal/mcpserver/mcpserver_test.go`. Reuse broker coverage and disk tests where they already prove the behavior.

- Check discovered schema properties and required lists at the start root and inside collect's `review`. Guard against the old directives returning in tool descriptions. Keep the existing audit and input checks.
- Compare parsed success text with `structuredContent` for start and collection. Check key absence at the exact paths, including for a run collected first on its original broker and then through a new broker pointing at the same logs. Check the monitor command, coverage, selection and exclusions. Keep the list branch distinct.
- Exercise a reviewer returning an advisory before a blocker. Expect `not_clean`, blocking first and `next_finding` equal to that blocker. Include an imperative suggestion and verify it survives in the finding and nested raw output. With only an advisory expect `clean` and that advisory first. With no findings expect `clean`, an empty array and no `next_finding`.

## Fresh server and upgrade

Use a disposable Git fixture with an uncovered untracked file, temporary canon and logs, and `reviewer.impl: dummy`. Build the updated binary from this checkout and start a fresh `terminus serve --config <file>` over stdio. Check discovery and collect the pre-upgrade review from the same logs. Expect the same data apart from the removed guidance, without rewriting the record.

Start and collect a new review. Check that it is clean with a coverage gap and that the untracked file is absent from the requested audit map. Restart after completion and collect that same run from disk. Inspect both success representations.

## Release and return

In `docs/current/overview.md`, replace the reference to collect guidance with the meaning of the returned fields. In `docs/current/territory-coverage.md`, replace the direction to propose canon edits and rerun the audit with what the map shows and how its scope differs from a review.

In `CHANGELOG.md` under Unreleased name both removed keys, the client break and the absence of a record migration. Include the [upgrade sequence](../plan.md#upgrade), especially the need to let active reviews finish before stopping the old server.

Run `make test` and `terminus review --kind working-tree`. Follow `AGENTS.md` for review rounds, stage metadata and handoff. Report the fresh-server checks, actual verdict, qualities run, coverage gaps and any vetoes. Leave changes uncommitted.

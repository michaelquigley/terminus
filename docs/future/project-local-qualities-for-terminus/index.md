---
title: project-local qualities for terminus
state: evaluating
since: 2026-12-29
created: 2026-12-29
tags: [enhancement]
---

Decide which promises of the review broker deserve project-local qualities in `terminus-canon`. Try each candidate against a change that would break the promise and check whether the rubric would select it from the files that changed.

## Where to start

The [September closeout](../../journal/2026-09-08.md#territory-coverage-closeout) and the initial December 29 audit found only general qualities in the Terminus rubric. Consider these cases.

- Edit a rubric while a reviewer runs. After a restart, the status record should still list the original qualities and collection should still reflect the blocking rules and coverage from dispatch.
- Exclude a file from coverage complaints. A blocking finding there should still count.
- Run an audit with no usable reviewer or review log. It should inspect the tracked tree without starting a review or writing records.
- Collect an old review with no coverage data. Both MCP representations should agree about which fields are absent.

Use the [audit map](../../current/territory-coverage.md#audit-and-optional-map) to check the CLI and MCP entry points as well as the implementation. Matching a file cannot tell us which promise is missing. The survey of command trees across projects belongs to the canon's own roadmap.

## Verification on 2026-12-29

Michael approved four blocking project-local qualities. The final trial caught all four deliberate regressions in a disposable checkout. It also showed that a Go caller can [change a suggestion seen by later callers](../collecting-a-suggestion-can-change-later-collections/index.md).

Forcing the final status write to fail left a saved result marked `running`. None of 2,859 local reviews showed that combination. In the one stale run, the server died before it saved a result. Checking for a saved result would not have helped.

The CLI and a fresh MCP server built from this checkout reported no dead patterns. The local qualities reach 43 of 46 tracked Go and JSON files, including the review and audit entry points. The remaining three are `cmd/terminus/rubrics.go`, `cmd/terminus/version.go` and `internal/errs/errors.go`.

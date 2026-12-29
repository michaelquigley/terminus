---
title: fix stale canon refs in rubric examples
state: pending
since: 2026-12-29
created: 2026-12-28
tags: [defect, documentation]
---

Correct the `go-conventions/` references in `README.md`, `docs/current/overview.md` and `examples/rubric.yaml.example`. Check that the sample rubric loads and resolves both qualities against the current canon.

## why

Copying the example today makes review startup fail before the reviewer runs. The [December 28 journal](../../journal/2026-12-28.md#workflow-instructions-removed-from-mcp) records why this was left for a separate fix.

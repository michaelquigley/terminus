---
title: fix stale canon refs in rubric examples
state: evaluating
since: 2026-12-29
created: 2026-12-28
tags: [defect, documentation]
---

Correct the `go-conventions/` references in `README.md`, `docs/current/overview.md` and `examples/rubric.yaml.example`. Check that the sample rubric loads and resolves both qualities against the current canon.

## why

Copying the example today makes review startup fail before the reviewer runs. The [December 28 journal](../../journal/2026-12-28.md#workflow-instructions-removed-from-mcp) records why this was left for a separate fix.

## Verification on 2026-12-29

The original sample failed to load the logging quality. The corrected sample and both documentation snippets loaded in a temporary canon with the current quality files. Dummy reviews selected the expected qualities and preserved each blocking setting.

Terminus `1cbc6dda05fb` returned `clean` and flagged the Quickstart's assumption that the project has an architecture rubric. The Quickstart now lists available rubrics. The named example in the overview was checked with and without the file present. Terminus `3c71513dd3b5` returned `clean` with one separate advisory about path arguments.

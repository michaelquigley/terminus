---
title: multiple review passes
state: horizon
since: 2026-12-29
created: 2026-08-25
tags: [epic, spike]
---

Find a change that benefits from independent passes with different questions. What would a single report need to tell the operator that separate results leave hard to see?

Try a rubric review alongside a [reference model review](../reference-model-reviews/index.md). For [grouped reviews](../grouped-reviews/index.md), check whether the groups actually need separate reviewers. A caller can already start several runs.

## What a cycle reports

Michael settled [quality selection](../../journal/2026-08-25.md#report-excluded-qualities-seams-parked-on-multiple-review-passes) for the cycle. Count a quality as selected if any pass selected it. Take the union of the per-pass exclusions and subtract every quality selected by any pass. How to combine findings and verdicts remains open.

Define [file coverage](../../current/territory-coverage.md) separately. The union of selected qualities cannot tell us which starting files project-local qualities reached across passes. Account for passes with different files, ad hoc reviews without an assessment and historical records with no coverage data. Keep coverage separate from the findings verdict.

An explicit `--quality` bypasses territory selection. A reviewer can still follow the starting files into the rest of the tree. If a pass names files and a quality, decide [how far the review should go](../what-a-change-review-should-catch/index.md).

## Repeated sampling

Sterling stage 7 took seven rounds in July. Rounds 3, 5 and 7 were clean, and rounds 4 and 6 found real blockers. The agent kept working on advisories between reviews. That history leaves open what two reviewers would have found independently on the same tree.

The original proposal would require a blocker to recur across samples. Test what genuine defects that would demote before considering such a change. The caller decides whether to fix an advisory, run another review or ask for help.

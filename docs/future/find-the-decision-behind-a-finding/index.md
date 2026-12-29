---
title: find the decision behind a finding
state: inbox
created: 2026-12-29
tags: [feature, spike]
---

When a reviewer raises a familiar concern, can the next agent find who considered it, what they decided and what would make it worth reopening? Try following a finding back to the decision using the records we already keep.

## A small trial

The [December 28 review](../../journal/2026-12-28.md#workflow-instructions-removed-from-mcp) reported stale examples in the README. The [next review](../../journal/2026-12-29.md#first-feed-build) reported the same problem in the sample rubric. Both deferred the work to a [separate fix](../fix-stale-canon-refs-in-rubric-examples/index.md). Could someone starting with the second finding recover the first decision after that item leaves the board?

A project, review ID and finding ID identify one observation. A later reviewer can describe the same problem in different words, on different lines or even in another file. Check what a link from the journal to a specific observation buys us before trying to match findings automatically. Keep review records and private canon material outside the project.

## What changes on the next review?

Keep the original verdict visible. A [baseline of known findings](../a-baseline-of-known-findings/index.md) would change what blocks a later review. That needs its own decision, especially when the change touches the very code that justified a previous exception.

If the quality keeps flagging sound code across projects, its author may want to refine the rule. A project accepting one tradeoff is a different decision. Neither should silently rewrite the canon.

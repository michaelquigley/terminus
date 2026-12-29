---
title: what a change review should catch
state: pending
since: 2026-12-29
created: 2026-12-29
tags: [spike]
---

When a working-tree review comes back clean, what should that tell us about the change? Decide how far the reviewer should follow the work, which qualities should apply along the way and what the reviewer should explain about each finding's connection to the change.

## Two cases to try

On Mega, review `6082dde05ee4` found six older problems in files the batch touched. The [account of the batch](../review-a-commit-and-untracked-files/index.md) explains why reviewing the working tree still brought them up.

In [Mega's conversation switcher](https://github.com/michaelquigley/mega/blob/cbed1d48a2374792cdd53ae5521cb63cd41c2435/docs/journal/2026-12-12.md#conversation-switcher-on-the-rail-built-to-the-gates-implementation-agent), review `21a9119fce2e` found that output could be marked read behind a pop-out. The finding landed in `App.tsx`, outside the starting files. The regression test failed without the fix. The next run, `12e34b417cc7`, found a related race inside a starting file. Michael accepted that limitation. Where a finding lands tells us little about its consequence.

Try explaining which problems the change introduced, which it exposed or made worse, and which the reviewer happened to notice. Would that explanation alone be useful? Leave the effect on blocking open.

## What the broker decides today

The [June decision](../../journal/2026-06-24.md#changeset-as-starting-points-not-a-fence) lets reviewers follow callers and dependencies across the tree. Rubric selection still uses only the starting files. A reviewer can reach code governed by a quality that the broker left out. Compare that behavior with a full review that uses the diff to direct attention. The proposed rename of `changeset_kind` depends on this choice.

Archive once needed its frozen legacy tree kept out of findings altogether. Removing a path from the starting files would still let the reviewer follow a dependency there. If another project needs that guarantee, define what the reviewer can read, where it can file findings and how the review records the exclusion. [Coverage exclusions](../../current/territory-coverage.md#rubrics-and-reach) only affect gap reporting.

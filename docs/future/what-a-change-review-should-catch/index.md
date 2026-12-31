---
title: what a change review should catch
state: evaluating
since: 2026-12-31
created: 2026-12-29
tags: [spike]
---

When a working-tree review comes back clean, what should that tell us about the change? Decide how far the reviewer should follow the work, which qualities should apply along the way and what the reviewer should explain about each finding's connection to the change.

## Two cases to try

On Mega, review `6082dde05ee4` found six older problems in files the batch touched. The [account of the batch](../review-a-commit-and-untracked-files/index.md) explains why reviewing the working tree still brought them up.

In [Mega's conversation switcher](https://github.com/michaelquigley/mega/blob/cbed1d48a2374792cdd53ae5521cb63cd41c2435/docs/journal/2026-12-12.md#conversation-switcher-on-the-rail-built-to-the-gates-implementation-agent), review `21a9119fce2e` found that output could be marked read behind a pop-out. The finding landed in `App.tsx`, outside the starting files. The regression test failed without the fix. The next run, `12e34b417cc7`, found a related race inside a starting file. Michael accepted that limitation. Where a finding lands tells us little about its consequence.

## What the broker decides today

The [June decision](../../journal/2026-06-24.md#changeset-as-starting-points-not-a-fence) lets reviewers follow callers and dependencies across the tree. Rubric selection still uses only the starting files. A reviewer can reach code governed by a quality that the broker left out. Compare that behavior with a full review that uses the diff to direct attention. The proposed rename of `changeset_kind` depends on this choice.

Archive once needed its frozen legacy tree kept out of findings altogether. Removing a path from the starting files would still let the reviewer follow a dependency there. If another project needs that guarantee, define what the reviewer can read, where it can file findings and how the review records the exclusion. [Coverage exclusions](../../current/territory-coverage.md#rubrics-and-reach) only affect gap reporting.

## Working-tree trial on 2026-12-30

Three reviews of the same disposable checkout found the same four deliberate regressions and two older defects. Both trial prompts asked reviewers to explain the connection to the change in `rationale`. Both identified the older defects. Asking for one or two sentences kept the explanations short, though one left the reader to infer that the patch introduced the problem.

## Evaluation in stage reviews

Try the short prompt in ordinary working-tree reviews. The CLI now shows the rationale under each claim. Agents can read the same field in `collect_review`. The [first two reviews](../../journal/2026-12-31.md#working-tree-rationales) identified the same two older defects as blocking and explained how the reviewer encountered them.

Watch for a new caller that exposes an old defect in another file. Can you tell from the finding why this change makes the defect matter? Does the explanation help decide which findings to address in the stage? Keep quality selection and blocking rules unchanged during the trial.

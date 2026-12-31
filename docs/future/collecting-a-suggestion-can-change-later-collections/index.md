---
title: collecting a suggestion can change later collections
state: inbox
created: 2026-12-29
tags: [defect]
---

Keep a Go caller's edits to a returned suggestion from changing the next collection of the same review. Check both the findings list and `NextFinding`.

## Reproduction

Run a review with a nonempty suggestion. Assign a different string through `*result.Findings[0].Suggestion`, then collect again on the same broker. The next caller sees the edit, even through `NextFinding`. A restarted broker still sees the original on disk.

`cloneCollectReviewResponse` copies the structs but leaves the pointers to the strings shared with the cached result. The MCP client receives serialized values and cannot mutate the cache this way.

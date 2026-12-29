---
title: dead-pattern report names general-tier patterns
state: evaluating
since: 2026-12-29
created: 2026-09-09
tags: [enhancement]
---

Report dead territory patterns only for project-local qualities in both the CLI and MCP audits. Keep validating every territory in the rubric. A match on a coverage-excluded file still keeps a pattern live.

## why

An unmatched local pattern can point to a package the project renamed or removed. Shared qualities can span languages. Terminus itself got four warnings about absent C++ and build files despite having no project-local qualities at all. Labeling the warnings by tier would still leave the reader to sift through them.

## Verification on 2026-12-29

Comparing the old and new CLI across 38 local checkouts kept all 14 project-local warnings and removed 197 general warnings. Coverage summaries and uncovered paths agreed. A fresh stdio server returned the same local warnings with and without the map, and an empty array for a rubric with no local qualities.

Terminus `9095db63afa3` returned `clean` with eight general qualities and no local qualities. Its one advisory led to a test rename to clarify that `Assess` validates every tier before the local scan.

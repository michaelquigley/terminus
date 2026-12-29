---
title: show the required flag for review paths
state: inbox
created: 2026-12-29
tags: [defect, documentation]
---

Show both `terminus review` and `terminus review --kind paths <path>...` in the command help and README command table. Keep the existing argument rules.

## Why

The synopsis `terminus review [paths...]` suggests that `terminus review internal/` works. It fails with `path arguments require --kind paths`. The Quickstart already shows a working invocation.

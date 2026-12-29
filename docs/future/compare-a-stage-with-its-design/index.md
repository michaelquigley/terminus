---
title: compare a stage with its design
state: inbox
created: 2026-12-29
tags: [spike]
---

Take an accepted stage and ask what a reviewer could have missed by checking only the project's qualities. Could the implementation satisfy every quality while leaving out something the design promised?

## Try a completed stage

Use the [MCP workflow change as shipped in v0.2.0](https://github.com/michaelquigley/terminus/blob/v0.2.0/docs/future/remove-workflow-instructions-from-mcp-tools/index.md). Imagine a build that removed the instructions from fresh results but kept them when collecting from disk. Follow that case from the design through the stage checks to the code. What would an independent comparison have added to the design agent's review?

Decide whether the comparison belongs with the agent, Mercurius or Terminus. A design can also change during implementation. Work out which revision and subsequent decisions the reviewer would need before treating a difference as a defect.

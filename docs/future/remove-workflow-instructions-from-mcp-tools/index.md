---
title: remove workflow instructions from mcp tools
state: evaluating
since: 2026-12-28
created: 2026-12-28
tags: [defect]
source: Mercurius v0.3.0 (e830ae0), agent-owned review workflow
---

In MCP tool descriptions and results, explain what each tool does, what happened and how to recover from errors. Leave presentation, approval and the decision to run another review to the calling agent and its operator.

## why

As agents move from the grimoire to Zodiac, they learn how to work with the operator from the constellation. When Terminus gives conflicting instructions, the agent has to ask the operator to settle a question they've already answered.

Before this change, `collect_review` told the agent to walk through every finding and wait for a user decision before each fix, even when the operator had delegated routine fixes. The `audit_coverage` description also directed the agent to propose canon changes and rerun the audit, even if the user only asked for a report.

## checks

The same review result should let an agent handle routine fixes under delegation or walk the operator through each finding on request. Neither should require overriding a tool instruction or telling Terminus which workflow is in use.

Check discovery and responses from a fresh server, including collection from memory and disk. Keep `monitor_command`, blocking-first findings, `next_finding`, verdicts and coverage intact. Remove `next_action` from `start_review` and `review.guidance` from `collect_review` outright. This breaks clients that require them, so update the schemas, tests and release notes together.

See the [design](design.md) and [one-stage plan](plan.md).

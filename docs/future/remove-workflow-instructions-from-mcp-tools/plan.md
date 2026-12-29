---
stages:
  - remove-workflow-instructions
mercurius: ready_to_build s_2WUEglSx1So6
---
# Plan for removing workflow instructions

Read the [item](index.md) and [design](design.md). [Stage 1](stages/remove-workflow-instructions.md) delivers the entire change. The MCP adapter validates each success against the same closed schema it advertises. Removing a field from the response alone fails the required-field check. Removing just its schema entry makes the response contain an unknown property. Ship the broker, adapter, discovery, tests and documentation together.

## Where the instructions come from

| Tool | Source of the change | What stays |
| --- | --- | --- |
| `start_review` | `prepareReview` sets `NextAction`. The MCP adapter copies it. | The review ID, project, state, reviewer, start time, status path and monitor command |
| `collect_review` | `execute` and `collectFromStored` both construct `Guidance`. The adapter exposes the broker response directly under `review`. | All other review data, the list branch and the existing error paths |
| `audit_coverage` | The tool description tells the caller to propose canon edits and repeat the audit. | The entire read-only operation, including its optional map |

Neither removed field is stored. Keep the existing report codec, file formats and success and error encodings.

## Upgrade

1. Prepare clients to accept responses without either key.
2. Pause new starts and let active reviews finish on the old server before stopping it. Each review runs in that process. If it stops mid-review, the next server can read a stale `running` status but cannot resume the job.
3. Start the updated server with the same log destination and reconnect the updated clients to refresh discovery. Completed reviews remain available.

## Handoff

The implementer owns the wording, test fixtures and routine review decisions under the project's [working agreements](../../../AGENTS.md). Bring back any need to change another field, alter review behavior or introduce a migration. Leave the stage for Michael's review after verification.

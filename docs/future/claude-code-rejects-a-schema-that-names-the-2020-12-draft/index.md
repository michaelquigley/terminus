---
title: claude code rejects a schema that names the 2020-12 draft
state: evaluating
since: 2026-12-29
created: 2026-11-24
tags: [defect]
source: narratus stage 3; narratus docs/journal/2026-11-24.md
---

Remove the `$schema` line from `internal/findings/schema.json`, or strip it before the schema is handed to `claude --json-schema`, and add a test that keeps it out.

## why

Claude Code 2.1.326 refuses a schema whose `$schema` is `https://json-schema.org/draft/2020-12/schema`. Run as `claude -p --json-schema`, it exits with `--json-schema is not a valid JSON Schema: no schema with key or ref "https://json-schema.org/draft/2020-12/schema"`. The same schema without that line is accepted. Seen first in narratus, whose Claude narrator failed at once, and then reproduced on its own with a one-property schema, on 2026-11-24.

On 2026-12-29 Claude Code 2.1.358 rejected Terminus's actual findings schema with the same error. With only the declaration removed, the same invocation reached the missing-input check. This exercised argument validation offline with empty stdin. No model review ran.

## Verification on 2026-12-29

The pinned validator defaults to draft 2020-12. Removing the declaration from the shared schema keeps the prompt, reviewer arguments and local validation on one document. Six sample outputs gave the same results before and after the change, including a null suggestion, an empty suggestion and a missing suggestion.

The regression test failed with the old schema and passed with the fix. `make test` passed. Terminus `4c58c3d7c7d7` returned `clean` with no findings. All eight general qualities ran. The rubric had no project-local qualities.

# CHANGELOG

## Unreleased

## v0.2.1

CHANGE: Working-tree reviews now ask the reviewer to explain how each finding relates to the change. `terminus review` prints nonblank rationales below the claims for all review kinds. The MCP schema and blocking rules are unchanged.

FIX: Corrected the quality references in the README, overview and sample rubric so the examples load against the current canon.

CHANGE: `audit-coverage` and `audit_coverage` now report dead territory patterns only for project-local qualities. The audit still validates patterns from every tier.

FIX: Claude Code rejected the findings schema before review began. The schema now omits the 2020-12 draft declaration. All findings fields and validation rules are unchanged.

## v0.2.0

CHANGE: Breaking for MCP clients. `start_review` no longer returns `next_action`, and `collect_review` no longer returns `review.guidance`. Both are gone from the responses and the advertised output schemas, with no deprecation period or replacement field, so clients that require either key must be updated. The `start_review`, `collect_review`, and `audit_coverage` descriptions now state what each tool does, what its results mean, and how to recover from a conflict. How to present findings, who approves fixes, and whether to review again are left to the calling agent and its operator. Neither field was ever stored, so existing review records need no migration.

To upgrade, first prepare clients to accept responses without either key. Then stop starting reviews and let active ones finish before stopping the old server. Each review runs inside the server process, so one interrupted mid-run keeps a stale `running` status that the next server cannot resume. Start the updated server with the same `log_destination` and reconnect clients to refresh tool discovery. Completed reviews remain collectable.

CHANGE: GitHub Actions now packages Linux amd64 builds for `push feed`. Archives from `main` and `v*` tags include a `build.json` record alongside the executable, changelog, configuration examples and overview. Tagged builds attach the same archive to a draft release.

## v0.1.5

FEATURE: Added the read-only `audit_coverage` MCP tool and `terminus audit-coverage` CLI command. They evaluate one rubric against the full tracked tree without running a reviewer or writing review artifacts, returning uncovered files, dead territory patterns, and an optional directory-grouped per-file coverage map.

FEATURE: Rubric reviews now carry a territory-coverage assessment from dispatch through `status.json`, `result.json`, and `collect_review`, reporting uncovered starting-point files and `coverage_exclusions` without changing quality selection or the findings verdict. The foreground review command renders distinct empty, excluded, uncovered, gap-free, ad-hoc, and unavailable states.

CHANGE: `status.json` now records the rubric qualities territory narrowing excluded from a review, written from the review's first status write, so a running review's coverage is visible before the verdict lands; the `monitor` command stays a lean status view and prints no quality detail.

## v0.1.4

FEATURE: Reviews report the qualities territory narrowing excluded, so a `clean` verdict is honest about how much of the rubric it covered. `result.json` and `collect_review` now carry `qualities_selected` and `excluded_qualities` (id, ref, blocking), and `terminus review` prints a one-line summary naming the excluded blocking qualities — flagging explicitly when every rubric quality was excluded and the verdict covered nothing. This closes the Sterling stage-1 failure mode, where all seven project invariants were silently excluded by territory and the review reported a vacuous clean.

CHANGE: Explicit quality selection (`--quality`, the MCP `qualities` field) now bypasses territory narrowing — a quality a human names by hand is reviewed even when its territory matches no starting-point file, so an explicit override can no longer be filtered out of the review it names.

## v0.1.3

CHANGE: The two remaining project-data JSON paths outside df/dd now conform to the df-binding quality, surfaced by the first full-repo terminus self-review: `findings.Parse` binds reviewer output through `dd.BindJSON` (with `suggestion` tagged `+nullable`, since the findings schema makes it required-and-nullable by design), and the `_findings.md` classified block unbinds each finding through `dd.Unbind` before rendering, so its keys are now sorted. Requires df v1.0.3 for JSON null support.

## v0.1.2

CHANGE: Upgraded theharnessbody to v0.1.1, which hermetically seals pi review runs off from the host's development-flavoured pi configuration — no extension discovery or execution (extensions are how MCP servers arrive in pi), no skills or prompt templates, the reviewed checkout forced untrusted regardless of pi's trust store, and startup network operations disabled. Previously this required `extra_args` in the reviewer config; it's now unconditional in the adapter.

CHANGE: `terminus rubrics` now shows each rubric's composed qualities and whether each blocks, not just the rubric names — so an operator can see what a review will apply, and which tier each quality comes from, without opening the canon.

## v0.1.1

CHANGE: Persist Terminus's own review artifacts through the shared `df/dd` binding substrate, so Terminus follows the `df-binding` convention it enforces. `status.json` and `result.json` now marshal and unmarshal via `dd` instead of `encoding/json`; the reviewer's raw output passes through a `json.RawMessage` converter untouched, and the round-tripped values are preserved. On-disk keys are now sorted and previously-omitted empty fields appear, but the MCP/CLI wire format is unchanged.

FIX: Lowercase the reviewer's triage guidance strings so they follow the `lowercase-output` convention.

FEATURE: Ad-hoc reviews — `terminus review --quality <ref>` (repeatable) and the MCP `start_review` `qualities` field review against canon quality refs directly, bypassing rubric resolution. Useful for trying a quality or reviewing a project with no rubric yet; no rubric file and no `project.repo` check are required. Ad-hoc qualities are advisory unless `--blocking` / `qualities_blocking` is set, the recorded rubric is `(ad-hoc)`, and `--quality` cannot be combined with `--rubric`.

## v0.1.0

FEATURE: Terminus review spine — a local MCP code-review broker. It points a fresh-context reviewer (`pi`, `codex`, or `claude` via `theharnessbody`) at a repo and review target, judges the code against a central canon of qualities selected by a project rubric, and returns a structured `clean`/`not_clean` verdict. The target (working-tree changes, paths, or the full tracked repo) is a set of starting points, not a fence: the reviewer follows a change outward and files findings wherever the problem lives. Qualities are self-contained markdown with strict frontmatter (`id`, `applies_to`, `territory`); rubric-derived blocking drives the verdict; runs are backgrounded, monitorable via status files, and recorded immutably outside the subject repo through `theharnessbody/record`.

FEATURE: Reviewer prompt steers the reviewer to each quality's own `discrimination`/`boundary` calibration, prefers fewer material findings (zero is a valid result), sizes fixes conservatively, and states the output constraints that otherwise fail a whole review (unique finding ids, selected quality ids, null-not-empty `suggestion`).

FEATURE: Named rubrics per project — `projects/<project>/<name>.yaml`, default `rubric.yaml`, selected with `terminus review --rubric <name>` or the MCP `start_review` `rubric` field, and listed with `terminus rubrics`. Blocking is per-rubric; the selected rubric is recorded in `status.json`/`result.json`. Rubrics are independent hand-authored lists; include/compose is deferred.

FEATURE: CLI surface — `terminus serve` (stdio MCP server), `terminus review` (foreground review; a clean working tree under the default `--kind` promotes to a full review), `terminus rubrics`, `terminus monitor`, and `terminus version`. Bare `terminus` prints command help. Non-clean reviews are successful executions; only operational failures return non-zero.

FEATURE: CI build integration via the shared `push` framework — the workflow vets, tests, builds a stamped linux-amd64 binary with `push/ci/ldflags.sh`, verifies `terminus version` is stamped, uploads an artifact, and drafts a release on `v*` tags.

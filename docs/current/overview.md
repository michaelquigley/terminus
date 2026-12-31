# Terminus Current Behavior

Terminus is a local MCP code-review broker. A caller points it at a project repo and a starting point — the dirty working tree, a set of paths, or the full tracked repo — and Terminus reviews the code against a central canon of qualities. The starting point is where the reviewer begins, not a fence: a finding may land on any file a change reaches. `clean` means the reviewer returned no blocking findings; advisory findings may still be present.

Terminus provides the review broker and a read-only territory coverage audit. It has no sessions, no rounds, no disposition capture, no reviewer-driven survey, no sharpening, no canon promotion, and no autofix loop. Iteration is external: fix or reject what the review surfaced, then start a new review.

## Repos And Data

The project repo under review supplies code only. The review criteria live in a separate canon repo, configured by `canon_path`, with project rubrics at `projects/<project>/rubric.yaml`. Project identity is the basename of `repo_path`, and the loaded rubric must have `project.repo` equal to that basename.

Review records are written outside the subject repo under `log_destination/<project>/<review_id>/`. The default log destination is `~/.local/share/terminus`. `canon_path` is required; `examples/terminus.yaml.example` shows a minimal local configuration. A review directory contains:

- `status.json` for monitor/collection state.
- `_prompt.md`, the exact prompt sent to the reviewer.
- `_findings.md`, the immutable durable record written through `theharnessbody/record`.
- `result.json`, the structured collection payload.

## Canon

A quality is a markdown file with strict YAML frontmatter:

```yaml
---
id: df-logging
applies_to:
  - go projects
territory:
  - "**/*.go"
---
```

The parser accepts only `id`, `applies_to`, and `territory`. Unknown keys fail loudly. The body is passed to the reviewer verbatim and is the self-contained, sole authority for the rule; the canon carries no back-reference to the grimoire. Quality bodies follow a section template (`statement`/`why`/`discrimination`/`example`/`boundary`); the review prompt directs the reviewer to each quality's `discrimination` and `boundary` as its flag/skip calibration, falling back to `statement` and `why` when those are absent.

A rubric lists quality refs and whether each one blocks:

```yaml
project:
  repo: terminus

qualities:
  - ref: golang-conventions/df-logging
    blocking: true
```

Refs are canon-relative, must not be absolute, and must not escape with `..`. Duplicate quality ids in a composed rubric fail before review.

A project may carry multiple named rubrics, each a different subset of the canon. Rubric files live flat at `projects/<project>/<name>.yaml`, and the default is `rubric.yaml`. Run `terminus rubrics` to see which names are available. If the project has an `architecture.yaml`, select it with `terminus review --rubric architecture` or set `rubric` to `architecture` in MCP `start_review`. Omitting the name selects the default.

Blocking is per-rubric, so the same quality can block under one rubric and be advisory under another. Rubrics may also declare `coverage_exclusions`, territory patterns that suppress uncovered-file reporting without changing quality selection or findings. Rubrics are independent, hand-authored lists. There is no include/compose mechanism yet.

## Selection

Selection has two stages. `Compose` loads every quality listed in the project rubric. `Narrow` intersects that set with the starting-point files using each quality's `territory`. Territory patterns are slash-path globs with recursive `**`; `**/*.go` matches both `main.go` and `internal/x.go`, and a trailing slash such as `cmd/` means `cmd/**`. A quality with no territory always applies.

`Narrow` reports both sides of that split. A rubric-listed quality whose territory reaches no starting-point file is excluded from the review and is reported with the verdict: `status.json` carries the excluded set (id, ref, blocking) from the review's first write, so a running review's scope is visible before the verdict lands; `result.json` and the collect response carry it alongside `qualities_selected`; and the CLI prints a one-line summary. This keeps a `clean` verdict honest about how much of the rubric it covered — a review that silently dropped the whole rubric would otherwise be indistinguishable from a clean one. An ad-hoc review (`--quality` or the `qualities` field) bypasses territory entirely: a quality a human names by hand is selected even when its territory matches no starting-point file.

## Changesets

`working-tree` uses the harness `repo` package to read git status and `git diff HEAD`. The file set includes modified, added, deleted, and untracked files. Untracked files are among the starting points but not in the diff.

The changeset files are *starting points*, not a boundary. The reviewer begins there, follows a starting-point change wherever it reaches, and may file findings on any file in the tree. The working-tree diff is the seed for that tracing — what changed in the starting-point files — not the limit of what gets reviewed.

`paths` and `full` use the harness `scope` package. They review tracked files only: explicit paths or the full tracked repo. Terminus passes paths and the working-tree diff, not file bodies. The reviewer runs with `WorkingDir` set to the project tree and reads files directly under the backend's read-only mode.

## Findings And Verdict

The reviewer returns:

```json
{
  "summary": "...",
  "findings": [
    {
      "id": "f1",
      "quality": "df-logging",
      "file": "main.go",
      "lines": "12",
      "claim": "...",
      "rationale": "...",
      "suggestion": null
    }
  ]
}
```

For `working-tree` reviews, Terminus asks the reviewer to explain the impact and the connection to the change in one or two short sentences in `rationale`. The reviewer should say what the change introduced, exposed or made worse, and identify older problems found incidentally. If the connection is uncertain, the reviewer should say so. The CLI prints each nonblank rationale below its claim for all review kinds. MCP clients receive it in `collect_review`.

There is no reviewer severity field. After schema validation, Terminus rejects duplicate finding ids and unknown quality ids. A finding may name any file the change reaches. Only the selected quality's blocking flag at dispatch determines whether a finding blocks. An incidental finding can still block. Findings are returned blocking-first, then advisory, preserving reviewer order within each group.

## CLI Surface

Bare `terminus` prints command help and exits successfully. `terminus serve` is the explicit stdio MCP server entry point.

`terminus version` prints shared `push/build` metadata. Unstamped local builds report `v0.2.x [developer build]`. CI builds report the version, commit, build time, branch, builder, Go runtime and target.

`terminus review` runs a review in the foreground. It accepts the same starting point as `start_review`:

```bash
terminus review
terminus review --repo ../terminus --kind full
terminus review --kind paths internal/canon cmd/terminus
```

`--repo` defaults to `.`, `--kind` defaults to `working-tree`, `--rubric` defaults to `rubric` (the project's `rubric.yaml`), and path arguments are only valid with `--kind paths`. The command writes the same review artifacts as MCP review startup, waits for the reviewer to finish, then prints the verdict, a coverage summary, finding counts, prompt path, findings log path, and a compact finding list. Coverage distinguishes unavailable historical data, ad-hoc reviews, empty and all-excluded scopes, uncovered paths, and gap-free assessments. When territory narrowing excludes rubric-listed qualities it prints a one-line scope summary — `qualities: 2 of 5 in scope; 3 excluded by territory: ref1, ref2` — naming the excluded blocking qualities; when every rubric quality is excluded the line says so explicitly, so a `clean` verdict cannot read as full coverage. A `not_clean` result is still a successful command execution; process failure is reserved for operational errors.

`--quality <ref>` (repeatable) runs an ad-hoc review against the given canon quality refs directly, bypassing rubric resolution — useful for trying a quality, or reviewing a project that has no rubric yet. It needs no rubric file and does not check `project.repo`; the project is still the repo basename. Ad-hoc qualities are advisory unless `--blocking` is passed; the recorded rubric is `(ad-hoc)`. `--quality` and `--rubric` cannot be combined.

`terminus rubrics --repo <path>` lists the rubric names available for a project, derived from the `*.yaml` files under the canon's `projects/<project>/` directory; the default rubric is marked.

When `--kind` is left at its default and the working tree is clean, the command promotes the review to `full` and prints `working tree clean; reviewing full tracked repo`. This keeps a bare `terminus review` on a committed repo from selecting nothing and reporting a vacuous `clean`. An explicit `--kind working-tree` is always honored, even on a clean tree. The promotion is CLI-only; the MCP `start_review` tool reviews exactly the `changeset_kind` it is given.

## CI and releases

After `make test` passes, GitHub Actions builds a Linux amd64 executable. CI uses the same pinned revision of Push for `ci/ldflags.sh` and `ci/archive.sh`. The latter checks the executable's stamp against the commit, target and any tag, then packages `terminus`, `build.json`, the changelog, both configuration examples and this overview. [Push feed](https://github.com/michaelquigley/push/blob/v0.2.2/docs/current/feed.md) uses the full Git ref in `build.json` to distinguish a build of `main` from a tag on the same commit.

Only pushes to `main` and `v*` tags upload the `terminus-linux-amd64` artifact. A rerun replaces that run's artifact. On a tag, CI attaches the same tarball to a draft release as `terminus-<tag>-linux-amd64.tar.gz`. Wait for the job to finish before publishing the draft. A rerun can replace the draft's archive and refuses to update a release it finds already published.

## Coverage Audit

[Territory coverage](territory-coverage.md) documents default review reporting, project-local identity, exclusions, snapshot persistence, exact response members, and compatibility limits.

`terminus audit-coverage --repo <path> --rubric <name> [--include-map]` audits one rubric against the full tracked tree. The defaults are `--repo .`, `--rubric rubric`, and no map. It reports the project, normalized rubric name, full scope, coverage summary, uncovered paths grouped by immediate parent, and dead territory patterns from project-local qualities. `--include-map` adds every tracked file with its matching project-local quality refs and exclusion patterns, grouped by directory without hiding per-file differences.

The audit is read-only: it runs no reviewer, allocates no review id, creates no review artifacts, and edits neither project nor canon. Gaps and dead patterns are successful diagnostic results. A territory-free project-local quality reaches every input file. The map is evidence for inspecting invariant reach, not a score; more matching qualities do not establish better coverage.

```json
{
  "project": "example",
  "rubric": "rubric",
  "file_scope": "full",
  "coverage": {
    "assessed": true,
    "file_counts": {"total": 2, "excluded": 0, "covered": 1, "uncovered": 1},
    "local_qualities": [{"id": "config-validation", "ref": "projects/example/config-validation"}],
    "uncovered_files": ["internal/gateway/handler.go"],
    "exclusions": []
  },
  "dead_patterns": []
}
```

`coverage_map` is omitted unless requested. With `include_map: true`, it is an array of `{directory, files}` groups; each entry carries an exact `file` path and `qualities` and `exclusion_patterns` arrays, including empty arrays.

Audit scope follows Git's tracked-file view exactly. Untracked files do not appear. An unstaged deletion remains tracked and can keep a territory pattern live; a staged deletion is absent. An unstaged rename therefore leaves the old tracked path in the audit until the rename is staged.

## MCP Surface

`start_review` takes `repo_path`, `changeset_kind` (`working-tree`, `paths`, or `full`), optional `paths`, and an optional `rubric` name (defaulting to `rubric`). It resolves the named project rubric, narrows the qualities, writes `_prompt.md`, starts the reviewer in the background, and returns a `review_id`, which identifies the run to `collect_review`, plus a `monitor_command` that waits until it completes or fails. The selected rubric is recorded in `status.json` and `result.json`. An optional `qualities` list reviews against those canon quality refs directly, bypassing the rubric (an ad-hoc review); it takes precedence over `rubric`, and `qualities_blocking` makes them blocking (advisory by default).

`collect_review` returns a completed review when given `review_id`; if omitted, it lists known review runs. A running review returns `conflict` with its `review_id` and `status_path` in the error details, and a failed one returns an error describing the failure. Findings come back blocking-first, and `next_finding` is the first of them. It is present whenever there are findings, including on a `clean` review with advisories, and collecting again does not advance it. The result carries coverage from dispatch, including uncovered starting-point paths and applied exclusions, alongside `qualities_selected` and any `excluded_qualities` (id, ref, blocking). Coverage gaps do not change the findings verdict: `clean` means no blocking findings, while coverage describes which starting points the project-local qualities reached. Ad-hoc reviews report coverage as not assessed, and historical results recorded before coverage existed are still collectable without a `coverage` field.

`audit_coverage` takes required `repo_path`, optional `rubric` (default `rubric`), and optional `include_map` (default false). It returns the same assessed coverage object over the full tracked tree, dead patterns from project-local qualities, and the optional directory-grouped per-file map. Tool discovery exposes the map option and marks the operation read-only and explicitly non-destructive. Audit errors use the ordinary structured error envelope; gaps and dead patterns return successful results.

All project payload binding uses `df/dd`, including tool arguments, results, errors, and persisted records. Project structs carry no `json` tags. A shared raw MCP adapter decodes arguments strictly, validates the explicit input schema before binding, and validates unbound success maps against the output schema. Malformed arguments, duplicate keys, unknown fields, and incorrect types produce `user_error` tool results. Classified service errors retain `IsError: true` and `{error: {code, message, details}}`; unexpected unclassified failures use the protocol-error path. The SDK owns the enclosing MCP protocol, while `dd` owns project payload names and omission rules. Structured and text success content use the same codec, including the opaque raw-reviewer JSON bridge.

The CLI also exposes `terminus monitor --project <project> --wait <review_id>` for polling `status.json`.

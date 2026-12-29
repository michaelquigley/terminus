# Who decides what happens after a review?

Imagine an agent collecting a review with a routine fix. Michael has asked the agent to handle routine findings, but the result tells it to wait for his decision before fixing anything. Now imagine Michael wants to walk through that same review one finding at a time. The review hasn't changed. Only the agreement between Michael and the agent has.

Terminus should give both callers the same answer. The constellation teaches agents how to work with the operator. Terminus explains what its tools do, what happened and how a caller can recover from an error. It needs no knowledge of Zodiac or the operator's agreement with a particular agent.

## What the caller learns

**Starting a review.** The review runs in the background. The response identifies the run and reviewer, gives its state and supplies a command that waits for completion. The review ID identifies the result for `collect_review`. If the run is still in progress, collection returns `conflict` with the review ID and status path in the error details. The caller decides who monitors the run and whether to announce it.

**Reading a result.** Blocking findings come first. When there are findings, `next_finding` is the first one, even on a clean review with advisories. Collecting again doesn't advance it. A reviewer can suggest a fix. The agent and operator decide how to present the findings, who can act on them and whether another review would help.

**Understanding coverage.** A review of a new, untracked file can come back `clean` with that file uncovered. The verdict means there were no blocking findings. Coverage describes the starting files at dispatch. An audit reads the current rubric and full tracked tree, so its map will omit that file while it remains untracked. An operator asking for a coverage report should get the evidence without an instruction to change the canon or run another audit.

## Compatibility

Following Mercurius v0.3.0, remove `next_action` from `start_review` and `review.guidance` from `collect_review` in one breaking change. Michael chose immediate removal. Clients that require these fields must update. There is no deprecation period, compatibility switch or replacement instruction field. Existing review records need no migration.

This applies to Terminus's own language. Reviewer output, including suggestions and raw content, passes through as before. The independent reviewer's instructions, classification rules and the CLI stay as they are.

## Deferred (and why)

Older servers can still ask for pauses until operators upgrade and reconnect. Removing accommodations for those servers in project or constellation guidance is a separate decision after rollout. This change leaves those instructions in place.

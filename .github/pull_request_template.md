<!--
Title: Conventional Commits format "<type>(<scope>): <concise summary>" (for example, "feat(ui): ..." or "fix(orchestrator): ...").
Lead with 1–2 short sentences describing the concrete problem or gap and the affected files. Skip "What changes" boilerplate.
Link the originating issue under Related ("Closes #<number>") so native GitHub Type, Priority, and Effort stay single-sourced on the issue.
-->

## Screenshots

<!--
Show the change visually with a Before / After (or Surface / After) table. Never commit PR-only assets to the repo.
- In the GitHub web UI: drag images or recordings here.
- From the CLI / agents: upload PNGs to a secret GitHub Gist (`gh gist create` -> `gh gist clone` -> add PNGs -> `git push`) and embed their immutable raw URLs (`https://gist.githubusercontent.com/<user>/<gist-id>/raw/<commit-sha>/<file>.png`).
Remove this section if nothing visible changes.

| Before | After |
| --- | --- |
| ![before](url) | ![after](url) |
-->

## Reproduce

<!--
Numbered steps to observe the problem before this change, ending on what currently goes wrong or is missing.

1. ...
2. ...
3. ...
-->

## Verification

<!--
Exact automated test, lint, and build commands run locally with observed results (for example, `go test ./...`, `bun test` in `internal/ui/web/`, and `bun run sync:llms` in `docs-site/` when behavior changes). State anything you could not check; "Tests pass" alone is not enough.

Screenshots alone do not prove a change is runnable. Match runtime proof to the PR's complexity:
- Small/isolated changes (copy, docs, pure helpers): targeted unit tests + typecheck/build.
- UI/API changes: start the local stack (`scripts/dev.sh`) and exercise the changed flow end-to-end (mutate state, reload, confirm persistence), not just static screenshots.
- Workflow/CLI/pipeline changes: perform a real local run through the changed execution path (including failure/recovery if applicable) and record the observed output.
Images or recordings proving runtime behavior (persisted state after reload, live run output, interactive flow) are welcome here; keep static Before/After layout shots in ## Screenshots.
-->

## More cases

<!--
Optional. Add secondary scenarios or edge cases, each with a bold title and a Before / After table (or short note). Remove this section if not needed.

**Scenario title**

| Before | After |
| --- | --- |
| ![before](url) | ![after](url) |
-->

## Related

<!--
Optional. Link related PRs, issues, or GitHub Stacked PRs (https://docs.github.com/en/pull-requests/get-started/about-stacked-prs) as short "<ref>, <context>" bullets. Remove if none.

- Closes #<number>
- #<number>, <how it relates or why it is stacked>
-->

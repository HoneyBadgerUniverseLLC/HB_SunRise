# Contributing to HB_SunRise

## Contribution target

Open an issue first to agree on a contribution branch. If an existing development or maintenance branch is appropriate, branch from it and target it in your pull request; otherwise the maintainer will confirm the base. Do not assume the default branch is the right target. Do not target a stable release branch without maintainer agreement. The stable `main` branch requires pull requests for everyone, including the maintainer; force pushes and deletion are blocked. Existing CI and review requirements apply. Releases and golden versions remain maintainer decisions. For common guidance, see the [shared contribution policy](https://github.com/HoneyBadgerUniverseLLC/.github/blob/main/CONTRIBUTING.md).

This independently maintained project welcomes small, verifiable improvements. No support or review timetable is promised.

- Start with the README and technical documentation. Fork and branch from the maintainer-confirmed contribution branch.
- Describe the problem, reproduction, expected result and affected platform.
- Use synthetic or redistributable Money fixtures; keep extraction read-only and verify reconciliation and diagnostics. Run `go test ./...`; report fixture-dependent skips and desktop build checks separately.
- Include a regression test where practical. Report commands actually run, results and limitations; update documentation alongside behavior changes.
- Do not submit secrets, private records or material without redistribution rights. Preserve existing license and provenance notices.
- Open a focused pull request. Formal releases remain a separate maintainer decision.

For independent maintenance or a fork, begin with the documented build/test path and repository history, subject to applicable licenses.

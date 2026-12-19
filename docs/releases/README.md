# Releases

| Version | Notes |
| --- | --- |
| [v0.6.2](note-v0.6.2.md) | Pending release. Docker and native agents report their release version. |
| [v0.6.1](note-v0.6.1.md) | Published 2026-11-28. Tool-call validation and model setup retries. |
| [v0.6.0](note-v0.6.0.md) | Published 2026-11-26. Changes since v0.5.1. |
| [v0.5.1](note-v0.5.1.md) | Source baseline from the v0.5.1 tag. |

[GitHub release history](https://github.com/defos-ai/commander-browser-agent/releases)

## Publish

Commit `note-<version>.md` with a `## browser-agent <version>` section and
link it in the table above. The workflow uses that section as the GitHub
release description.

Every push to `main` is tagged with the next patch version. To publish one,
commit its `note-<version>.md` first: write the note for the next patch so the
push that adds it receives that tag. Then run **Make release** from `main`; its
only input, `version`, defaults to `latest`, the newest tag. Enter a new
`vMAJOR.MINOR.PATCH` instead for a minor or major release; the workflow tags
`main` with it first. The release runs on the version tag, stamps the
executables, the image and `agent.yaml`, and
the [release-version](https://github.com/defos-ai/gh-actions) action blocks it if the
note is missing, the version is written outside `docs/releases/`, or an asset
disagrees. Agent and Commander versions are independent.

```sh
gh workflow run make-release.yml --ref main
```

The workflow runs the tests and packages `agent.yaml`, `LICENSE`, and Linux
and macOS executables for amd64 and arm64. It publishes the Linux image as
`ghcr.io/defos-ai/commander-browser-agent:<version>`. The newest published
version is promoted to `stable` and GitHub Latest. [Make release](../../.github/workflows/make-release.yml)

If a run fails, rerun its failed jobs. A draft retry uses the notes from
the same commit.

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

Run **Make release** on the default branch and enter an unused agent version
in `vMAJOR.MINOR.PATCH` form. That input is the only source of the version:
the workflow stamps it into the executables, the image and `agent.yaml`, and
[release-version.sh](../../.github/scripts/release-version.sh) fails the
release if the version is written anywhere outside `docs/releases/` or if an
asset disagrees with it. Agent and Commander versions are independent.

```sh
gh workflow run make-release.yml --ref main -f version=vX.Y.Z
```

The workflow runs the tests and packages `agent.yaml`, `LICENSE`, and Linux
and macOS executables for amd64 and arm64. It publishes the Linux image as
`ghcr.io/defos-ai/commander-browser-agent:<version>`. The newest published
version is promoted to `stable` and GitHub Latest. [Make release](../../.github/workflows/make-release.yml)

If a run fails, rerun its failed jobs. A draft retry uses the notes from
the same commit.

# Releases

<!-- release notes -->
- [v0.6.10](note-v0.6.10.md)
- [v0.6.2](note-v0.6.2.md)
- [v0.6.1](note-v0.6.1.md)
- [v0.6.0](note-v0.6.0.md)
- [v0.5.1](note-v0.5.1.md) (source baseline from the v0.5.1 tag)

[GitHub release history](https://github.com/defos-ai/commander-browser-agent/releases)

## Publish

Write the notes in `next.md` with a `## browser-agent vNEXT` section, using
the literal `vNEXT` wherever the version goes. The workflow uses that section as
the GitHub release description.

Every push to `main` is tagged with the next patch version. To publish, run
**Make release** from `main`; leave its only input, `version`, empty for the
newest tag plus one patch. Enter a new `vMAJOR.MINOR.PATCH` for a minor or
major release; an existing tag reruns a tagged release. For a new
version the workflow turns `next.md` into `note-<version>.md` with `vNEXT`
replaced, links it above, sets requirements on the repository's own Go modules
to the version and has GitHub commit that as a verified commit on top of the
`main` commit it started from (refused if `main` moved meanwhile), then tags
it. Preview that locally with
`bash .github/actions/version-tags/version-tags.sh prepare vX.Y.Z` and discard
the changes. The release runs on the version tag, stamps the
executables, the image and `agent.yaml`, and
the [release-version](../../.github/actions/release-version) action blocks it if the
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

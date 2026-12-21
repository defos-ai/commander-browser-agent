# Release v0.6.12

Status: Pending release.

## browser-agent v0.6.12

Changes since browser-agent v0.6.2.

### Commander

- The agent is built and tested against the published Commander v0.11.6
  framework and providers. The local demo and the isolated mission test stack
  use the same release.

### Version reporting

- `commander-browser-agent --version` prints the release tag stamped into the
  executable. Development builds print an empty line.
- The version is stamped only by the release workflows: native executables
  through `go build -ldflags`, and the Docker image through its `VERSION`
  build argument, which also sets the image's version label.

### Releases

- Version tags are the only version source. Every push to `main` is tagged
  with the next patch version.
- **Make release** has one optional input, `version`; left empty, it releases
  the newest tag plus one patch. Enter a new `vMAJOR.MINOR.PATCH` for a minor or
  major release, or an existing tag to rerun it. A new version is prepared from
  `docs/releases/next.md`, which becomes its versioned note, committed and tagged on `main`, and the
  release runs on that tag.
- A release is blocked when its note is missing, the version is written
  outside `docs/releases/`, or an executable, `agent.yaml` or image label
  disagrees with the tag.
- The `version-tags` and `release-version` actions live in
  [.github/actions](https://github.com/defos-ai/commander-browser-agent/tree/v0.6.12/.github/actions),
  so releases no longer depend on another repository.

### Upgrade

Redeploy the `v0.6.12` image or restart the agent with the `v0.6.12` executable.
Use Commander v0.11.6.

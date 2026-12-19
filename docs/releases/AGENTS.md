# Maintaining release notes

Follow the [root guidance](../../AGENTS.md). Keep the [release index](README.md)
in descending version order and preserve historical notes.

Write the planned release in `next.md`, using the literal `vNEXT` wherever the
version goes; Make release renames it to `note-vMAJOR.MINOR.PATCH.md` and links
it from the index. Start with `# Release vNEXT`. Put `Status: Pending release.`
above exactly one nonempty `## browser-agent vNEXT` section. For a historical
baseline, identify the source tag there. Add publication dates only when confirmed.

Write the package section for people upgrading the agent. Compare the changes
with the preceding tag and include any required configuration changes. Use
`###` for subsections and absolute URLs for links inside the package section,
since its body also appears on GitHub.

Validate the extracted body before dispatching a release.

```sh
.github/scripts/release-notes.sh docs/releases/next.md 'browser-agent vNEXT'
```

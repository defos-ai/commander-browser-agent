# Release v0.6.1

Status: Pending release.

## browser-agent v0.6.1

Changes since browser-agent v0.6.0.

### Fixes

- Before saving a model choice, `browse` asks the model to return a Chat
  Completions tool call. A text-only reply now prompts for another selection
  before browsing starts.
- If the selection conflicts with a saved Commander setting, the task names
  that setting in its log. You can correct the selection in the same browse
  task, with up to three setup attempts in total.

### Upgrade

If your current model fails the tool check, choose a model that supports
Chat Completions tool calls. To switch a shared setting, update
`BROWSER_MODEL_NAME` in **Commander Admin → Secrets**. When switching
providers, also update `BROWSER_MODEL_PROVIDER` and, for a custom provider,
`BROWSER_MODEL_URL`. An agent can retain the previous value until its
delivery lease expires.

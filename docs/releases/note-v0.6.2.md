# Release v0.6.2

Status: Pending release.

## browser-agent v0.6.2

Changes since browser-agent v0.6.1.

### Fixes

The Docker image and native executables now report their release tag when
registering with Commander. Admin shows `v0.6.2` in the agent snapshot's
**Version** field.

### Upgrade

Redeploy the `v0.6.2` image or restart the agent with the `v0.6.2` executable.
The version appears when the new process registers with Commander v0.9.0.

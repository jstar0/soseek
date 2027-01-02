# <img src="images/mark.svg" width="28" height="28" alt=""> soseek documentation

[简体中文](README.zh-CN.md) · [Project README](../README.md)

## Get started

- [Install and try a search](getting-started.md) covers macOS, Linux, and Windows, plus setup for Claude Code and Codex.
- [Update](getting-started.md#update) or [uninstall](getting-started.md#stop-or-remove-soseek) the CLI and skill.
- [Troubleshooting](troubleshooting.md) helps when the agent can't find soseek, a provider refuses your request, or a task stops returning updates.

## Search, read, and research

- [Examples](examples.md) show how to check a source, combine searches, and ask for an answer with citations.
- [CLI reference](USAGE.md) covers commands, output formats, and background tasks.
- [Search services and models](PROVIDERS.md) lists providers, what each does, and how to add your own.
- [Get API keys](KEYS.md) explains how to choose a provider and save its key.
- [Web console](ADMIN.md) shows how to review tasks, sources, and spending.

## Inspect the results and costs

- [Privacy and data](privacy.md) explains where queries go and where keys and results are stored.
- [Costs and recovery](COSTS-AND-RECOVERY.md) covers spending limits, charges, and resuming a task after a disconnect.
- [Evaluation results](../evals/README.md) explain how soseek compares with built-in web tools and when parallel search helps.

## Run it for a team

- [Connect to a team server](getting-started.md#connect-to-a-server) with a URL and a personal access token.
- [Self-hosting](../deploy/README.md) covers deployment, HTTPS, and credentials. [Backup and restore](BACKUP-ACCEPTANCE.md) records a recovery test.
- [Build from source](getting-started.md#build-from-source) and [contribute](../CONTRIBUTING.md). See [Design](../DESIGN.md), [Changelog](../CHANGELOG.md), and [Security](../SECURITY.md).

## For contributors

[Design scenarios](SCENARIOS.md) · [Grok integration](GROK.md) · [Live acceptance](ACCEPTANCE.md) · [Initial evaluation](../evals/RESULTS.md) · [Illustration sources](images/README.md)

Run `go test ./...`, `go test -race ./...` and `go vet ./...` during development. The tests use fixtures. Run `scripts/release.sh VERSION` to build distribution archives and checksums locally. Publishing is a separate step.

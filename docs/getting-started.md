# Get started with soseek

[简体中文](getting-started.zh-CN.md) · [Documentation](README.md)

## Install with your agent

Send these two lines to Claude Code, Codex, or another agent that can run commands on your computer.

```text
Install soseek using this guide, then try a search.
https://soseek.jstar0.com/install.md
```

The agent installs soseek and its skill, sets up search, and checks that a sample search returns sources. Then open a new agent session so it loads the skill.

## Install manually

Use a terminal in the environment where your agent runs commands. The installers select a package from [Releases](https://github.com/jstar0/soseek/releases) for that OS and CPU and verify its SHA-256 checksum. The default installation uses your account's directories, so you can run it without administrator privileges.

**macOS and Linux**

```sh
curl -fsSL https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.sh | sh
```

The program goes into `~/.local/bin`. If that directory is outside your `PATH`, run `~/.local/bin/soseek` directly or add the directory to your shell settings.

**Windows PowerShell**

```powershell
Invoke-RestMethod https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.ps1 | Invoke-Expression
```

The program goes into `%LOCALAPPDATA%\Programs\soseek`. Open a new terminal to use the updated user `PATH`, or run `& "$env:LOCALAPPDATA\Programs\soseek\soseek.exe"` in the current PowerShell session.

**Check the CLI and install the skill**

```sh
soseek version
soseek skill install
```

The command reports the installed skill paths. By default, it looks for Claude Code's `~/.claude/skills` and the `~/.agents/skills` directory used by Codex and other agents. To use a different skills directory, replace `PATH_TO_SKILLS` with that directory.

```sh
soseek skill install --dir PATH_TO_SKILLS
```

## Try a search

Run `soseek setup` to open the local settings page. For a team installation, go to [Connect to a server](#connect-to-a-server).

On first setup, soseek enables keyless access to Exa, Tavily, and Firecrawl. Each provider receives the queries and page URLs it handles. Providers limit use by network address and may decline requests through a VPN, proxy, or data center. [Privacy and data](privacy.md)

To use your own keys, run `soseek setup --no-keyless` and enter a key in the settings page. For first-time setup without a browser, use `soseek setup --no-browser` for keyless search or `soseek local add tavily` to set up Tavily with a key. Enter your key at the hidden terminal prompt. [Get an API key](KEYS.md)

```sh
soseek search "Go HTTP client timeout"
```

Look for a relevant result with a URL and an excerpt. The search summary shows which provider answered. If the search returns no sources, check which step failed before changing your setup. [Troubleshooting](troubleshooting.md)

## Use it in your agent

Start a new session and give your agent a public question to look up.

> Use soseek to check whether Go's HTTP client has a default timeout. Cite the official documentation.

Search and page reading work without a separate model. To have soseek gather evidence through its own research model or write a cited answer, connect a model that supports tool calling. [Examples](examples.md) · [Research model setup](PROVIDERS.md#research-models)

## Connect to a server

Get the server URL and a personal access token from your administrator. Replace the example URL and enter the token at the hidden terminal prompt. Use HTTPS for a remote server.

```sh
soseek auth login --server https://soseek.example.com
soseek doctor --json
soseek capabilities --json
```

`doctor` checks the connection without calling paid providers. If you also want to run searches locally, configure a local provider once, for example with `soseek local add tavily --keyless`. Use `soseek local on` to switch to local providers and `soseek local off` to return to the saved server. [Server details](USAGE.md#on-a-server) · [Run a server](../deploy/README.md)

## Update

Run the installer again in the same environment. Then run `soseek version` to check the installed version and `soseek skill install` to update the skill. If you used `--dir`, use the same directory again. Start a new agent session after updating.

## Stop or remove soseek

Run `soseek local stop` to stop the background service. The next command that needs it can start it again. If you use a team server, `soseek auth logout` removes this client's saved login. Ask the administrator if you also want to revoke the server token.

To uninstall, remove the CLI from its install directory and remove the `soseek` skill from the agent's skills directory. If a package or a symlink manages the skill, remove it through the same manager. On Windows you can also remove the install directory from your user `PATH`.

The default configuration directory is `~/.config/soseek` and past results are in `~/.local/state/soseek`. If set, `XDG_CONFIG_HOME` and `XDG_STATE_HOME` replace those base directories. Keep these files if you plan to reuse the setup or want to keep local history. Delete them only when you want to clear local settings, credentials, and results. [Local files](USAGE.md#local-files-and-overrides)

## Build from source

Use Go 1.27.1 or later. To embed the web console, install Node.js 24 and pnpm, then run `./scripts/build-web.sh` before the Go build. Run the build from the repository root.

```sh
go build -trimpath -o ./bin/soseek ./cmd/soseek
```

On Windows, use `-o ./bin/soseek.exe`. Run the resulting binary directly, or copy it to a directory on your `PATH`. The server binary is `soseekd`. [Deployment](../deploy/README.md) · [Contributing](../CONTRIBUTING.md)

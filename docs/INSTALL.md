# Install soseek

The user asked you to install soseek and try a search. Work in the environment where you run shell commands for them. Reply in their language.

Install the CLI and the agent skill, set up search, and verify that a real search returns sources. No administrator privileges or separate language model are required.

If your page reader shortens this page, fetch it with `curl -fsSL https://soseek.jstar0.com/install.md` so that you see every step.

Keep API keys and access tokens out of the conversation. The user can enter them in the local settings page or in their own terminal. Never read their saved keys or print their values.

## 1. Install or check the CLI

Run `soseek version` if the command is available. If the installed version supports both `soseek setup --help` and `soseek skill install --help`, keep it and continue to step 2.

Otherwise, install the latest release for the user's operating system.

### macOS and Linux

```sh
curl -fsSL https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.sh | sh
```

### Windows PowerShell

```powershell
Invoke-RestMethod https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.ps1 | Invoke-Expression
```

The installer downloads the release from GitHub and verifies its checksum. If a sandbox blocks network access or writing to the user's home directory, ask for permission to run the commands outside it.

Run `soseek version` again. If the current shell cannot find the command, use the installed executable directly for the remaining steps.

- macOS and Linux: `~/.local/bin/soseek`
- Windows PowerShell: `& "$env:LOCALAPPDATA\Programs\soseek\soseek.exe"`

On macOS and Linux, check whether `~/.local/bin` is on the user's `PATH`. If it is not, ask before changing their shell startup files. You can ask at the end. The skill also tells you where to look when the command is not on `PATH`. On Windows, a new terminal picks up the updated `PATH`.

Continue once the installed CLI reports its version and supports the setup and skill commands.

## 2. Install the skill

```sh
soseek skill install --json
```

The command installs the skill in the detected skill directories for Claude Code, Codex, and other agents that use `~/.agents/skills`.

Check the reported paths. If your own agent uses another skills directory, use its actual directory instead.

```sh
soseek skill install --dir PATH_TO_SKILLS --json
```

Replace `PATH_TO_SKILLS` with the directory that contains individual skills. The command creates the `soseek` subdirectory.

An `installed`, `updated`, or `unchanged` result confirms the skill is in place. A `managed_elsewhere` result means the command left a symbolic link alone. Check that the existing skill is usable and leave its management to the owner.

If you cannot establish where this agent loads skills, finish the CLI setup and search test, then tell the user what remains.

## 3. Set up search

### If the user wants to use a team server

If the user already has a soseek server configured, keep that connection.

For a new server connection, ask the user to run the following command in their own terminal, replacing the example address with their server address.

```sh
soseek auth login --server https://soseek.example.com
```

They enter their access token at the terminal prompt. After they sign in, check the connection with `soseek doctor --json` and continue to step 4.

### For local search

Before enabling keyless search or sending the test query, explain how it works in the user's language. Continue with the installation unless the user has asked you to avoid keyless search. For example:

> You can try soseek without an account. By default, it can send search queries and page URLs to Exa, Tavily, and Firecrawl. Each provider limits usage by IP address. If one declines a request, soseek tries the next. To turn off keyless access, run `soseek setup --no-keyless`. I'll try a search about ocean tides.

If the user has asked to avoid keyless services, use the instructions under **Using the user's own keys** below.

Otherwise, run:

```sh
soseek setup --no-browser --json
```

Check the returned status.

- `ready`: search is configured. Continue to step 4.
- `server`: keep the existing server connection. Continue to step 4.
- `no_search_service`: no search provider is enabled. Help the user enable one as described below.

The first local setup enables keyless access to Exa, Tavily, and Firecrawl. Repeating setup preserves the user's choices. Do not re-enable a provider they turned off.

If you need to distinguish search providers from services that only read pages, run `soseek local status --json` and inspect `local.search` and `local.read`.

### Using the user's own keys

To disable keyless access at the user's request, run:

```sh
soseek setup --no-keyless
```

To open settings without changing the existing configuration, run:

```sh
soseek setup
```

If a search provider is already configured and the user does not need to change it, continue to step 4.

Otherwise, explain that the user can get an API key from a search provider and paste it into the settings page on their computer. Tavily and Firecrawl offer monthly free allowances without a payment card.

- [How to get an API key](https://github.com/jstar0/soseek/blob/main/docs/KEYS.md)
- [中文教程](https://github.com/jstar0/soseek/blob/main/docs/KEYS.zh-CN.md)

Saving a key in the settings page makes one test request against that provider's allowance.

If there is no browser available, the user can add a search key in their own terminal. For example:

```sh
soseek local add tavily
```

Wait for them to finish entering the key, then continue to step 4. Never ask them to paste it into the chat.

## 4. Verify search

Use a public, non-sensitive test query.

```sh
soseek search "why are there two high tides a day"
```

Check that the output contains at least one relevant page URL and an excerpt. Check the search summary on stderr to see which provider returned the results.

A successful setup command alone does not verify search.

If the search fails, use the actual error to decide what to do next.

- If one provider fails and another returns results, search works. Tell the user which provider answered.
- If all keyless providers decline the request, explain that access is limited by IP address. Some VPNs, proxies, and data center networks are refused. Offer the user the settings page and the guide to free API keys.
- If the request fails because of a connection problem, a server login, or a configuration error, address that problem before recommending an API key.
- If the user adds a key or the configuration changes, repeat the search to verify it.

Do not purchase credits, register accounts, or change the user's spending limit as part of installation.

## 5. Report the result

Keep the reply short and use the user's language.

If the search worked, tell the user:

- Whether the CLI and skill were installed successfully.
- Which provider answered the test query. Include one result link.
- To start a new agent session to load the skill.
- That `soseek setup` opens the settings page if they want to add keys or change providers.

Give them a question they can try in the new session. For example:

> Use soseek to check whether Go's HTTP client has a default timeout. Cite the official documentation.

If any part is still incomplete, say exactly what worked, what failed, and what the user needs to do next.

## Other requests

- For answers written by soseek or longer research tasks, [connect a model](https://github.com/jstar0/soseek/blob/main/docs/PROVIDERS.md#research-models) only when the user requests it.
- The default local spending limit is $5 a day. To inspect the current settings, run `soseek local status`.
- To update the CLI, rerun the installer and then `soseek skill install`.

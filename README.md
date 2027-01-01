<h1 align="center">soseek</h1>

<p align="center"><strong>Multi-provider web search for AI agents</strong></p>

<p align="center"><strong>English</strong> · <a href="README.zh-CN.md">简体中文</a> · <a href="docs/i18n/README.zh-TW.md">繁體中文</a> · <a href="docs/i18n/README.ja.md">日本語</a> · <a href="docs/i18n/README.ko.md">한국어</a> · <a href="docs/i18n/README.fr.md">Français</a> · <a href="docs/i18n/README.de.md">Deutsch</a> · <a href="docs/i18n/README.es.md">Español</a> · <a href="docs/i18n/README.pt-BR.md">Português do Brasil</a></p>

<p align="center">
  <a href="https://soseek.jstar0.com/en/">Website</a> ·
  <a href="#quick-start">Quick start</a> ·
  <a href="#use-soseek-with-your-agent">Agent setup</a> ·
  <a href="docs/PROVIDERS.md">Providers</a> ·
  <a href="https://github.com/jstar0/soseek/releases">Releases</a>
</p>

<p align="center"><a href="https://github.com/jstar0/soseek/actions/workflows/ci.yml"><img src="https://github.com/jstar0/soseek/actions/workflows/ci.yml/badge.svg" alt="CI status"></a></p>

<p align="center">
  <a href="https://soseek.jstar0.com/en/#film"><img src="docs/images/overview-en.webp" width="100%" alt="An agent asks, “Should we require password changes every 90 days?” soseek answers “No” and quotes the FTC, NIST, and the UK’s NCSC."></a><br>
  <a href="https://soseek.jstar0.com/en/#film">▶ Watch the 35-second demo</a>
</p>

Your agent can search with one provider or query several at once. soseek combines the results into a ranked list and removes duplicate pages. When you add a provider, your agent can discover its options through the CLI without a skill update.

To check a setting, your agent can read just the relevant passages in the documentation. With a model connected, soseek can research the whole question and return an answer with citations, keeping full pages out of your agent’s context.

## Quick start

Send this to Claude Code, Codex, or another agent that can run commands on your computer.

> Follow the instructions at https://soseek.jstar0.com/install.md to install soseek for me and try a search.

Your agent will install the CLI and the skill, set up search, and show you what it finds.

You can start searching without an account. By default, soseek can use Exa, Tavily, and Firecrawl without an API key. Each service receives the queries and page URLs it handles. If one declines a request, soseek tries the next.

Each service limits usage by IP address. Some decline requests from VPNs, proxies, or data centers unless you have a key. For more searches, [get a free API key](docs/KEYS.md) and run `soseek setup`. Paste the key into the settings page on your computer. Keep it out of the chat.

### Install it yourself

Run these commands where your agent can run the CLI.

**macOS and Linux**

```sh
curl -fsSL https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.sh | sh
```

**Windows PowerShell**

```powershell
Invoke-RestMethod https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.ps1 | Invoke-Expression
```

If your shell can't find `soseek`, make sure `~/.local/bin` is on your `PATH` on macOS or Linux. On Windows, open a new PowerShell window.

Install the skill and open the search settings.

```sh
soseek skill install
soseek setup
```

You can leave the API keys blank and try a search.

```sh
soseek search "Go HTTP client timeout"
```

To turn off keyless access, run `soseek setup --no-keyless` and add your own key. If your team already runs soseek, install the CLI and the skill, then [connect to the server](#connect-to-a-server).

<a name="use-it-in-claude-code-and-codex"></a>

## Use soseek with your agent

Start a new session and try this question.

> Use soseek to check whether Go’s HTTP client has a default timeout. Cite the official documentation.

The [soseek skill](skills/soseek/SKILL.md) explains how to choose a search provider, read pages, and check sources. Search and page reading work without a separate model. To have soseek research a question and write an answer with citations, [connect a model](#connect-a-model).

`soseek skill install` looks for the skill directories used by Claude Code, Codex, and other compatible agents on your computer. If your agent uses a different directory, specify it directly.

```sh
soseek skill install --dir PATH_TO_SKILLS
```

Replace `PATH_TO_SKILLS` with the directory where your agent keeps its skills. After updating soseek, run `soseek skill install` again to update the skill.

When you add a search provider, your agent can discover its options through the CLI without reinstalling the skill.

## Choose search providers

By default, soseek tries providers with your own keys first. Within each group, it follows the order in which you added them. If it rejects your key, runs out of quota, times out, or returns an error, soseek tries the next available provider and tells you which one answered. Use `--provider` to select one provider, use its specific search options, and disable fallback for that search.

To see what several providers find, search them together. This example uses Exa and Tavily.

```sh
soseek search "Go HTTP client timeout" --providers exa,tavily
```

soseek ranks pages using their positions in each provider’s results. A page found by several providers appears once, with the names of the providers that found it. If a provider fails, you get the other results and a note about the failure.

Use `--providers all` to search up to six available providers in parallel. The search waits for the slowest provider, and each provider’s charges count toward your budget. When at least two other search providers are available, `--providers all` skips Grok. To include it, list it explicitly, for example `--providers exa,tavily,grok`.

```sh
soseek search "Go HTTP client timeout" --providers all
```

Run `soseek local` to see your local setup. soseek includes presets for Exa, Tavily, Firecrawl, Serper, Brave, SearXNG, Jina, and Grok. See [services and models](docs/PROVIDERS.md) for the operations each supports, including which can read pages or run an investigation.

More presets are planned. If a service you use has a compatible JSON API, you can [add it with a JSON file](docs/PROVIDERS.md#add-another-service-without-code). Describe what a provider searches, such as your team’s handbook, to help your agent choose when to use it.

## Read a page

When you know which page to check, use `--about` to get matching passages and related section headings. soseek matches words, so use the language of the page.

```sh
soseek read https://go.dev/doc/go1.27 --about "new packages, FIPS standard"
```

## Connect a model

For a question that takes several searches, connect an OpenAI-compatible model that supports tool calls. This example uses OpenRouter. Replace `MODEL` with the model name, or [use a model running on your computer](docs/PROVIDERS.md#research-models).

```sh
soseek local add openai --model MODEL --base-url https://openrouter.ai/api/v1
soseek answer "What failure modes should a small job service test?"
```

Use `research` to get the evidence the model gathered, or `answer` to get a written answer with numbered citations. With `--providers all`, the first search uses multiple providers. The model decides what to look up next.

## Benchmarks

### When does it help to search several providers?

Searching several providers lets you look across their results without having to guess which one will work best for a particular question. In our test, it helped most when a question asked for several things.

Across 33 questions that asked for four or more facts each, the combined search returned **148 of 172 facts** we had listed in advance. A returned 144, B returned 137, and C returned 120. On the 75 simpler questions, the combined search returned 112 of 114 facts, one fewer than B alone.

| Providers | Questions with all facts | Facts found | Pages found | Time |
| --- | ---: | ---: | ---: | ---: |
| A | 92/108 | 254/286 | 7 | 0.63 s |
| B | 87/108 | 250/286 | 8 | 0.46 s |
| C | 70/108 | 221/286 | 8 | 0.68 s |
| A, B, and C | 93/108 | 260/286 | 20 | 1.13 s |

Page counts and times are medians per question. All four configurations showed up to five results by default and returned similar amounts of text. A combined search incurs each provider's charges.

On the 20 questions we had never used to improve soseek, the combined search and A both returned 58 of 65 facts. A returned every expected fact on 17 questions, compared with 15 for the combined search.

We checked which facts appeared in the text returned to the agent. We didn't grade the agent's final answers. Each configuration ran once per question. [Method and data](evals/COMBINED.md)

### How much context did Claude Code use?

When we asked five questions in the same session, median context growth in Claude Code was **68% lower with `soseek answer`** and **54% lower with `soseek search` and `read`** than with its built-in web tools. Both figures include loading the soseek skill once per session, about 619 tokens.

| Method | Median tokens added per session | Most in one session | Median time per question | Answers passing checks |
| --- | ---: | ---: | ---: | ---: |
| `soseek answer` | 4,655 | 6,756 | 35 s | 80/80 |
| `soseek search` and `read` | 6,678 | 9,174 | 6 s | 80/80 |
| Built-in web tools | 14,413 | 21,661 | 11 s | 80/80 |

With one question per session, `search` and `read` used more context at the median (1,724 vs. 1,555 tokens) but less on average (1,911 vs. 2,243). Each new session incurs the cost of loading the skill.

We tested Claude Code with Sonnet over four rounds of 20 questions we had never used to improve soseek. Automated checks covered facts specified in advance. The figures measure Claude Code’s own context and exclude tokens used by the research model behind `soseek answer`.

Our December 24 test used 13 software questions and excluded the cost of loading the skill. [Method and data](evals/COMPARISON.md)

## Search history and spending

Open the web console to search, read a page, or ask a question yourself. Open a past task to check its sources and see which services your agent used, how long each step took, and what it cost.

```sh
soseek open
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/console-dark.webp">
  <img alt="An answer in the console with one drop of ink for each website it cites" src="docs/images/console-light.webp">
</picture>

<sub>Sample data. On a shared server, the console requires administrator access.</sub>

## How it runs

- **On your computer.** The CLI starts a local service on demand. It listens only on a loopback address and exits after 10 idle minutes. Settings and keys live under `~/.config/soseek`, tasks and results under `~/.local/state/soseek`.
- **On a server.** [Run `soseekd` for a team](#self-hosting) or share one installation across several computers. Each user gets a token and a budget. The server holds the provider keys.
- **Spending limits.** soseek enforces a budget for each task and each day. It tracks reported charges, estimates, and amounts reserved for uncertain charges separately. Check your provider’s invoice for the final amount.
- **Recovery.** Retrieve a task by ID after a disconnect. If you lose the response to a submission, follow the CLI’s recovery instructions to resume the original request. You can reread saved pages without another provider call. Some results [expire shortly after a task ends](docs/PROVIDERS.md#results-that-are-not-kept).

## Connect to a server

Ask the administrator for the server URL and your access token. Replace the example URL below and enter the token at the hidden prompt. `doctor` checks access without calling paid providers.

```sh
soseek auth login --server https://soseek.example.com
soseek doctor --json
soseek capabilities --json
```

Remote servers require HTTPS. HTTP works only for `localhost` or a loopback IP such as `http://127.0.0.1:8080`. If you also configured a local service, use `soseek local on` to switch to it and `soseek local off` to return to the server.

For automation, use `--token-file /private/path/token` or `--token-stdin`. Keep token files private (`0600` on Unix) and keep tokens out of command arguments. The CLI stores the token separately from the server configuration.

## CLI examples

By default, agents get a short text summary. Use `--json` for a single JSON result or `--stream` for NDJSON events followed by the result. See [CLI usage](docs/USAGE.md) for all output modes and exit codes.

<details>
<summary>Preview a search, select providers, and read a page</summary>

The plan shows what soseek would do without making a paid request. The other examples call the configured services.

```sh
soseek search "Go HTTP client timeout" --plan --json
soseek search "Go HTTP client timeout" --json
soseek read https://go.dev/doc/ --json
```

```sh
soseek search "vector search papers" --provider exa --json
soseek search "SQLite write concurrency" --providers all --json
soseek search "recent Go releases" --provider grok --json
```

</details>

<details>
<summary>Set a budget and a deadline for research</summary>

These example limits can only tighten the limits set by the administrator. They do not guarantee that a task will finish within budget. Use `--mode pipeline` to follow a fixed search and reading sequence.

```sh
soseek research "Compare SQLite and PostgreSQL for a small job service" \
  --budget-usd 0.50 --deadline 180s --json

soseek answer "What failure modes should a small job service test?" \
  --budget-usd 0.50 --deadline 180s --json
```

</details>

<details>
<summary>Run a task in the background and revisit its sources</summary>

Replace `RUN_ID` and `SOURCE_ID` with IDs from your results. Ctrl-C stops the client from waiting. The job continues on the server.

```sh
soseek research "Investigate a technical question" --detach --json
soseek runs wait RUN_ID --json
soseek runs get RUN_ID --json
```

To request cancellation while a task is still running, use the task ID.

```sh
soseek runs cancel RUN_ID
```

Read a saved source or retrieve the full evidence and task history.

```sh
soseek runs source RUN_ID SOURCE_ID --offset 0 --max-chars 4000 --json
soseek runs get RUN_ID --full --json
```

</details>

## Self-hosting

Follow the [deployment guide](deploy/README.md) to run a container or a native systemd service, configure HTTPS, issue tokens, and back up your data. Replace the placeholders in the [example configuration](deploy/config.example.json) with your endpoints, secret references, capabilities, and cost ceilings.

Run one instance with a bounded worker pool and SQLite on a persistent local disk. Keep the database off NFS and use only one executor per database. This deployment has no multi-node scheduling or database failover.

Users share upstream capacity. Each user’s token limits access to their own tasks and cached content. Administrators can inspect all users’ tasks and content in the [web console](docs/ADMIN.md) or manage the service with `soseekd admin` commands. Grant console access separately from API access.

## Build from source

Use Go 1.27.1 or later. To include the web console, install Node.js 24+ and pnpm and run the web build before compiling the binaries.

```sh
./scripts/build-web.sh   # optional web console
go build -trimpath -o ./bin/soseek ./cmd/soseek
go build -trimpath -o ./bin/soseekd ./cmd/soseekd   # only for a server

mkdir -p "$HOME/.local/bin"
install -m 0755 ./bin/soseek "$HOME/.local/bin/soseek"
```

Make sure `$HOME/.local/bin` is on `PATH`, or run `./bin/soseek` directly. [The installer](scripts/install.sh) downloads a published release and verifies its checksum.

## Development

```sh
go test ./...
go test -race ./...
go vet ./...
```

Tests use local fixtures to check the protocol and failure handling. For [live acceptance](docs/ACCEPTANCE.md), run the CLI against the service with the intended providers and research model. See the [initial 24-question evaluation](evals/RESULTS.md) and the [backup and restore test](docs/BACKUP-ACCEPTANCE.md) for more results.

[Design](DESIGN.md) · [Scenarios](docs/SCENARIOS.md) · [Grok integration](docs/GROK.md)

`scripts/release.sh VERSION` builds the client and server archives and their checksums locally. Publishing is a separate step.

## Documentation

[Commands](docs/USAGE.md) · [API keys](docs/KEYS.md) · [Services and models](docs/PROVIDERS.md) · [Costs and recovery](docs/COSTS-AND-RECOVERY.md) · [Self-hosting](deploy/README.md) · [Web console](docs/ADMIN.md) · [Changelog](CHANGELOG.md) · [Contributing](CONTRIBUTING.md) · [Security](SECURITY.md) · [Source](https://github.com/jstar0/soseek)

## License

Copyright (C) 2026 King Star. soseek is free software under the
[GNU Affero General Public License, version 3](LICENSE). You may use, change, and
sell it. If you give it to others, or let them use a version you changed over a
network, you must offer them the source under the same license.

<sub>All trademarks belong to their respective owners. soseek is an independent open-source
project and is not affiliated with or endorsed by the services it supports.</sub>

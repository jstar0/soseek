<h1 align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/sources-dark.webp">
  <img src="docs/images/sources-light.webp" width="100%" alt="soseek">
</picture>
</h1>

<p align="center"><strong>Search several providers at once. Bring only the relevant passages back to your agent.</strong></p>

<p align="center">
  <a href="https://github.com/jstar0/soseek/actions/workflows/ci.yml"><img src="https://github.com/jstar0/soseek/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI"></a>
  <a href="https://github.com/jstar0/soseek/releases"><img src="https://img.shields.io/github/v/release/jstar0/soseek?label=soseek" alt="soseek"></a>
  <a href="docs/getting-started.md"><img src="https://img.shields.io/badge/macOS%20%C2%B7%20Linux%20%C2%B7%20Windows-545863" alt="macOS, Linux, Windows"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/AGPL--3.0-545863" alt="AGPL-3.0"></a>
</p>

<p align="center"><a href="https://soseek.jstar0.com/en/">Website</a>　·　<a href="#quick-start">Quick start</a>　·　<a href="docs/README.md">Docs</a>　·　<a href="https://soseek.jstar0.com/en/#film">Watch the 35-second demo</a></p>

<p align="center"><sub><b>English</b> · <a href="README.zh-CN.md">简体中文</a> · <a href="docs/i18n/README.zh-TW.md">繁體中文</a> · <a href="docs/i18n/README.ja.md">日本語</a> · <a href="docs/i18n/README.ko.md">한국어</a> · <a href="docs/i18n/README.fr.md">Français</a> · <a href="docs/i18n/README.de.md">Deutsch</a> · <a href="docs/i18n/README.es.md">Español</a> · <a href="docs/i18n/README.pt-BR.md">Português do Brasil</a></sub></p>

soseek gives Claude Code, Codex and other agents a CLI and a skill for web search and reading. Both work without an extra model. Connect a research model to delegate a whole question and get an answer with sources.

## Quick start

Send this to an agent that can run commands on your computer.

```text
Install soseek using this guide, then try a search.
https://soseek.jstar0.com/install.md
```

You can start without signing up. By default, Exa, Tavily or Firecrawl receives the queries and URLs it handles. Free access is limited by IP address. [Privacy and costs](docs/privacy.md) · [Get an API key](docs/KEYS.md)

<details>
<summary>Install manually</summary>

**macOS / Linux**

```sh
curl -fsSL https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.sh | sh
```

**Windows PowerShell**

```powershell
Invoke-RestMethod https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.ps1 | Invoke-Expression
```

In a new terminal, install the skill and set up search. Enter keys only on your computer.

```sh
soseek skill install
soseek setup
```

To skip keyless access, use `soseek setup --no-keyless` in place of `soseek setup`.

[Install, update and remove](docs/getting-started.md) · [Troubleshooting](docs/troubleshooting.md)

</details>

<a name="use-soseek-with-your-agent"></a>

**Try it in a new conversation**

> Use soseek to check the default HTTP client timeout in Go. Quote the official documentation and link to it.

[Agent examples](docs/examples.md) · [Services and models](docs/PROVIDERS.md)

## From a question to the source

<div align="center"><video src="https://github.com/user-attachments/assets/4f33106c-e51e-482d-8c1f-f337b704bf1f" controls></video></div>

<p align="center"><sub><a href="https://soseek.jstar0.com/en/#film">Watch the 35-second demo</a><br>With five questions per session, median context growth in Claude Code was 68% lower with <code>soseek answer</code> than with the built-in web tools. <a href="evals/COMPARISON.md">How we tested</a></sub></p>

### Search several services

Choose a provider or search several in parallel. soseek combines their rankings and lists each page once. In this search, two services found the same page.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/search-dark.webp">
  <img src="docs/images/search-light.webp" width="100%" alt="Three providers returned eight results each. After merging one duplicate, 23 distinct pages remained.">
</picture>

<sub>Three providers returned eight results each. After merging one duplicate, 23 distinct pages remained. A slower service can delay the result. Each provider counts usage separately.</sub>

### Read the part that matters

Can a reader and a writer use SQLite at the same time in WAL mode? In this example, soseek pulled out the passage that answers the question and kept its section heading.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/passage-dark.webp">
  <img src="docs/images/passage-light.webp" width="100%" alt="From about 32,000 characters in the SQLite documentation, soseek returned 2,277 characters, including the passage about concurrent reads and writes.">
</picture>

<sub>From about 32,000 characters in the SQLite documentation, soseek returned 2,277 characters, including the passage about concurrent reads and writes. An example from December 2026. The amount returned depends on the page and the question. <a href="https://sqlite.org/wal.html#concurrency">SQLite § 2.2</a></sub>

### Trace the answer back to the page

With a research model connected, soseek can search, read and compare sources for you. Follow a citation to check the original wording.

<a href="https://soseek.jstar0.com/en/#film"><img src="docs/images/overview-en.webp" width="100%" alt="An agent checks a password policy against three primary sources. The answer cites three websites. Each drop represents a source."></a>

<details>
<summary>Try it in a new conversation</summary>

> Use soseek to compare the SQLite documentation with a second source. Can two writers write to the same WAL database at once?

**Requires a research model**

> Use soseek to research which failure cases a small job queue should test. Cite a source for each recommendation.

[Agent examples](docs/examples.md)

</details>

## How much context does it use?

In a test with Claude Code and Sonnet, we asked five questions in the same session. These are the median tokens added to Claude Code’s context, including the cost of loading the skill.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/context-dark.webp">
  <img src="docs/images/context-light.webp" width="100%" alt="Built-in web tools added 14,413 tokens per session. Search and read added 6,678. Delegating to answer added 4,655.">
</picture>

| | Tokens per session | Median time per question |
|---|---:|---:|
| Built-in web tools | 14,413 | 11 s |
| `search` + `read` | 6,678 (−54%) | 6 s |
| `answer` | 4,655 (−68%) | 35 s |

For a single question per session, the built-in tools used fewer tokens at the median than search and read (1,555 vs. 1,724). The answer figures exclude the separate research model’s tokens and charges.

[How we tested](evals/COMPARISON.md) · [One provider or several?](evals/COMBINED.md)

## Review sources and spending

Run `soseek open` to see what your agent looked up, which providers it used, and what they charged. The screenshot shows sample data.

<a href="docs/ADMIN.md">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/ui/spending-en-dark.webp">
  <img src="docs/images/ui/spending-en-light.webp" width="100%" alt="Review sources and spending">
</picture>
</a>

<a name="self-hosting"></a><a name="cli-examples"></a><a name="development"></a><a name="connect-to-a-server"></a>

## More

[Docs](docs/README.md) · [Install, update and remove](docs/getting-started.md) · [Troubleshooting](docs/troubleshooting.md) · [Privacy and costs](docs/privacy.md) · [Self-hosting](deploy/README.md) · [Contributing](CONTRIBUTING.md) · [Security](SECURITY.md)

[CLI examples](docs/examples.md#cli-examples) · [Connect to a server](docs/getting-started.md#connect-to-a-server) · [Development](CONTRIBUTING.md#set-up) · [Changelog](CHANGELOG.md)

<details>
<summary>License</summary>

Copyright (C) 2026 King Star. soseek is free software under the
[GNU Affero General Public License, version 3](LICENSE). You may use, change, and
sell it. If you give it to others, or let them use a version you changed over a
network, you must offer them the source under the same license.

</details>

<sub>The demo quotes NIST and the FTC (US public domain) and the UK NCSC (Open Government Licence v3.0). soseek is an independent project with no affiliation to these organisations or the providers. <a href="https://www.nationalarchives.gov.uk/doc/open-government-licence/version/3/">OGL v3.0</a></sub>

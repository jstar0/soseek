# soseek

[Source](https://github.com/jstar0/soseek) · [Releases](https://github.com/jstar0/soseek/releases)

soseek searches the web for coding agents and uses less of their context. Get only the
relevant passages, or a short answer with its sources. Choose your own search services
and model, and set a spending limit. It works directly in your terminal, too.

[简体中文](README.zh-CN.md)

## Quick start

```sh
curl -fsSL https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.sh | sh
soseek local add exa
soseek search "Go HTTP client timeout"
```

On Windows, install with
`irm https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.ps1 | iex`.

`local add` asks for your key, or uses `EXA_API_KEY` if it is set. No key? Use your own
[SearXNG](docs/PROVIDERS.md) for free. Local mode needs soseek 0.3.0 or newer.

Read a page for what you need from it:

```sh
soseek read https://go.dev/doc/go1.27 --about "new packages, FIPS standard"
```

To let an agent do the looking up, see
[Use it in Claude Code and Codex](#use-it-in-claude-code-and-codex).

Add a model to delegate whole questions. Any OpenAI-compatible endpoint with
function calling works, including one on your own computer:

```sh
soseek local add openai --model MODEL --base-url https://openrouter.ai/api/v1
soseek answer "What failure modes should a small job service test?"
```

See what your agents looked up, what it cost, and which service had trouble:

```sh
soseek open
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/console-dark.webp">
  <img alt="The console: one answer, its sources, and a drop of color for each website it rests on" src="docs/images/console-light.webp">
</picture>

<sub>With sample data.</sub>

`soseek local` shows what is set up. Exa, Tavily, Firecrawl, Serper, Brave,
SearXNG, Jina, Grok, and OpenAI-compatible models work by name, and
[one JSON file](docs/PROVIDERS.md) adds another.

## Use it in Claude Code and Codex

Once `soseek search` works, put the [skill](skills/soseek/SKILL.md) in the agent's
skills folder.

Claude Code:

```sh
curl -fsSL --create-dirs -o ~/.claude/skills/soseek/SKILL.md https://raw.githubusercontent.com/jstar0/soseek/main/skills/soseek/SKILL.md
```

Codex:

```sh
curl -fsSL --create-dirs -o ~/.agents/skills/soseek/SKILL.md https://raw.githubusercontent.com/jstar0/soseek/main/skills/soseek/SKILL.md
```

Start a new session and try: "Use soseek to find out whether Go's HTTP client has a
default timeout." Other agents use the same file in their own skills folder.

## How it runs

```mermaid
flowchart LR
    A[Coding agent or terminal] --> C[soseek]
    C -->|loopback, or HTTPS + token| S[soseek service]
    S --> P[Search and reading services]
    S --> M[Research model]
    S <--> D[(SQLite)]
```

The service does the work: it keeps the keys, routes requests, combines results,
and enforces limits. You choose where it runs.

- **On your computer.** A command starts the service on a loopback address when it
  needs one, and the service exits after 10 idle minutes. Keys and results stay in
  private files under `~/.config/soseek` and `~/.local/state/soseek`.
- **On a server.** `soseekd` is the same service for a team or several computers,
  with a token and a budget for each person. See [self-hosting](#self-hosting).

## What you get

- **Sources you can check.** Every result keeps its URL, and answers cite source
  IDs. Saved pages can be read again without another paid request.
- **Your choice of search and model.** Name one service, combine several, or use
  their native options.
- **Limits that hold.** Each task and each day has a spending limit. Usage separates
  reported, estimated, and unknown costs.
- **Work that survives.** Close the terminal and fetch the result later. A lost
  response is recovered without paying for the search twice.
- **Visible gaps.** Partial results say what is missing instead of hiding it.

## Compared with built-in web tools

Claude Code answered 13 questions twice in each of three ways. All 78 answers passed
the same checks against facts written down beforehand.

| | Added to the agent's context | Most in one task | Time |
| --- | --- | --- | --- |
| `soseek answer` | **765 tokens** | 1,231 | 28 s |
| `soseek search` and `read` | 829 tokens | 3,494 | **14 s** |
| Built-in web tools | 1,320 tokens | 6,464 | 24 s |

Medians. For questions with one or two facts, `search` is fastest. For questions with
many parts it needs more context than the built-in tools, and `answer` is the better
choice. [Method, limits, and all answers](evals/COMPARISON.md).

## Build from source

Use **Go 1.27.1 or newer** to build from a source checkout:

```sh
./scripts/build-web.sh   # the console; needs Node.js 24+ and pnpm, or leave it out
go build -trimpath -o ./bin/soseek ./cmd/soseek
go build -trimpath -o ./bin/soseekd ./cmd/soseekd   # only for a server

mkdir -p "$HOME/.local/bin"
install -m 0755 ./bin/soseek "$HOME/.local/bin/soseek"
```

Ensure `$HOME/.local/bin` is on `PATH`, or use `./bin/soseek` directly.
[The installer](scripts/install.sh) downloads an existing release and verifies its
checksum instead; it does not build from source or create an account.

## Connect to a server

Ask your server administrator for an individual **soseek access token**, then
log in. Interactive token entry is hidden:

```sh
soseek auth login --server https://soseek.example.com
soseek doctor --json
soseek capabilities --json
```

For automation, use `--token-file /private/path/token` or `--token-stdin`. Token
files must be private (`0600` on Unix). Do not put tokens directly in command
arguments. The CLI stores its server configuration and token separately; it
does not store your upstream provider keys.

Remote servers require HTTPS. HTTP is accepted only for `localhost` or a literal
loopback IP, for example `http://127.0.0.1:8080` when testing a local server.

## Use it

Inspect a plan without calling any paid upstream API, then run the query:

```sh
soseek search "Go HTTP client timeout" --plan --json
soseek search "Go HTTP client timeout" --json
soseek read https://go.dev/doc/ --json
```

Select providers when they are available on your server:

```sh
soseek providers --json
soseek operations exa --json
soseek search "vector search papers" --provider exa --json
soseek search "SQLite write concurrency" --providers exa,tavily --json
soseek search "recent Go releases" --provider grok --json
```

Delegate a bounded investigation to the research model:

```sh
soseek research "Compare SQLite and PostgreSQL for a small job service" \
  --budget-usd 0.50 --deadline 180s --json

soseek answer "What failure modes should a small job service test?" \
  --budget-usd 0.50 --deadline 180s --json
```

`research` returns the gathered evidence; `answer` also requests a synthesized
answer with source references. Both let the model lead by default. Use
`--mode pipeline` to select the fixed search/read workflow. Budgets and deadlines
can only tighten administrator limits. The shown budget is an example, not a
price quote or a guarantee that a particular deployment can complete the task.

For long tasks:

```sh
soseek research "Investigate a technical question" --detach --json
soseek runs wait RUN_ID --json
soseek runs get RUN_ID --json
soseek runs cancel RUN_ID
```

The CLI defaults to a compact evidence view. `--json` writes exactly one final
JSON object to stdout, with routine progress suppressed. Use `--progress` to
request stderr progress, or `--full` for the complete stored evidence and audit.
`doctor --json` is a small access check; `doctor --verbose --json` includes the
full capability schemas. Read saved evidence without a new provider request:

```sh
soseek runs source RUN_ID SOURCE_ID --offset 0 --max-chars 4000 --json
soseek runs get RUN_ID --full --json
```

`--stream` instead writes NDJSON events and a final result, using the server's SSE
event stream. The modes are mutually exclusive. Ctrl-C stops local waiting;
`runs cancel` explicitly requests server-side cancellation.

See [CLI usage](docs/USAGE.md) for native operations, output selection, recovery,
configuration paths, and exit codes.

## Self-hosting

Follow [the deployment guide](deploy/README.md) for the container, native systemd
service, HTTPS proxy, token administration, and backup/restore procedure.
[The example configuration](deploy/config.example.json) contains placeholders;
replace them with your own endpoints, secret references, capabilities, and cost
ceilings before use.

The server uses **one instance, a bounded worker pool, and SQLite on a persistent
local disk**. Do not share the database over NFS or run multiple executors against
the same file. This version does not provide multi-node scheduling or database
high availability. Users share configured upstream capacity, while task access
and content caches are scoped to their identities.

Administrators can use the [web console](docs/ADMIN.md) (`soseek open`) or local
`soseekd admin` commands. The console has no public registration or billing portal. Existing
caller tokens do not automatically gain administrator privileges. The CLI uses
the same protocol for its local service and for a deployment.

## Documentation

[Commands](docs/USAGE.md) · [Services and models](docs/PROVIDERS.md) ·
[Costs and recovery](docs/COSTS-AND-RECOVERY.md) · [Self-hosting](deploy/README.md) ·
[Web console](docs/ADMIN.md) · [Changelog](CHANGELOG.md) ·
[Contributing](CONTRIBUTING.md) · [Security](SECURITY.md)

## Development

```sh
go test ./...
go test -race ./...
go vet ./...
```

Tests use local fixtures for protocol and failure behavior. They do not establish
the search quality or billing behavior of a live provider. Real acceptance must
exercise CLI → service → the configured provider, including the intended research
model.

`scripts/release.sh 0.3.0` builds macOS/Linux/Windows clients for arm64 and amd64,
Linux server binaries, archives, and checksums. It does not publish them.

Architecture and remaining design boundaries are described in [DESIGN.md](DESIGN.md),
[scenarios](docs/SCENARIOS.md), and [Grok integration](docs/GROK.md).
See [live acceptance](docs/ACCEPTANCE.md), [the first 24-question baseline](evals/RESULTS.md),
and [the backup restore check](docs/BACKUP-ACCEPTANCE.md) for the observed results
and their limits. Successful retrieval does not establish answer accuracy.

## License

Copyright (C) 2026 King Star. soseek is free software under the
[GNU Affero General Public License, version 3](LICENSE). You may use, change, and
sell it. If you give it to others, or let them use a version you changed over a
network, you must offer them the source under the same license.

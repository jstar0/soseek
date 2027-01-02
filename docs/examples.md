# Use soseek in your agent

[简体中文](examples.zh-CN.md) · [Documentation](README.md) · [Get started](getting-started.md)

## Codex reads the relevant passage

> Use soseek to check the SQLite WAL documentation. Can readers and a writer run at the same time? How many writers can there be at once? Cite the section that answers both questions.

With a known source, Codex can run `read --about` directly. In this run, soseek returned §2.2, which explains that readers can run alongside a writer and only one writer can run at a time.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="images/agents/codex-en-dark.webp">
  <img src="images/agents/codex-en-light.webp" width="100%" alt="An excerpt of Codex's soseek command and the passage it found in the SQLite WAL documentation.">
</picture>

```sh
soseek read https://sqlite.org/wal.html --about 'can readers and a writer run at the same time and how many writers can there be simultaneously'
```

Use the page's language after `--about` so the terms match the original text. The figure shows the command and a formatted excerpt of the output. [Command and output](images/agents/sqlite-read.txt) · [SQLite §2.2](https://sqlite.org/wal.html#concurrency)

## Claude Code looks up five questions in one session

This figure summarizes one recorded Claude Code session. The agent searched for each question, opened the relevant page when it needed a quote, and used several providers on the two questions asking for multiple facts. The session added 6,676 tokens to Claude Code's context, including 609 to load the skill. Its answers matched all 13 predefined fact checks.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="images/agents/claude-code-en-dark.webp">
  <img src="images/agents/claude-code-en-light.webp" width="100%" alt="A Claude Code evaluation session with five questions on PostgreSQL, gallium, curl, paintings, and football. The session added 6,676 tokens and matched 13 expected facts.">
</picture>

To try the same workflow, give your agent one of the evaluation questions.

> What do curl's `--max-time` and `--connect-timeout` each limit? What's the default connection timeout? Use soseek and cite the curl documentation.

Here is the page-reading command from that session.

```sh
soseek read https://curl.se/libcurl/c/CURLOPT_CONNECTTIMEOUT.html --about "default connect timeout value and what the connection phase includes"
```

The figure is a summary of one session (`arm=soseek`, `group=0`, `pass=1`). For the other runs and the comparison with built-in tools, see the evaluation. [Questions](../evals/final-questions.json) · [Session results](../evals/sessions-2027-01-01.json) · [Method and comparison](../evals/COMPARISON.md)

## Choose when to search several providers

A plain `soseek search` tries one service at a time, starting with providers for which you've configured your own keys. If a request fails, it tries the next available service and reports which one answered. To select one provider and use only that provider for the search, use `--provider exa`.

If the first search misses facts or you want to see what several services find, choose a list of providers. Use `--providers all` to query up to six available search providers in parallel. It skips Grok when at least two other search providers are available. To include Grok, list it explicitly, for example `--providers exa,tavily,grok`.

```sh
soseek search "Go HTTP client timeout" --providers exa,tavily
soseek search "Go HTTP client timeout" --providers all
```

soseek merges duplicate pages, labels the services that found each result, and shows up to five results by default. Each provider's charges count separately. If one fails, soseek returns the available results and reports the failure. [Services and models](PROVIDERS.md#search-several-at-once) · [Search comparison](../evals/COMBINED.md)

## Connect a research model

For questions that take several searches and page reads, connect an OpenAI-compatible model that supports tool calls. The example uses OpenRouter. Replace `MODEL` with your model name and enter your OpenRouter key at the terminal prompt. You can also use a model running on your own computer. [Research model setup](PROVIDERS.md#research-models)

```sh
soseek local add openai --model MODEL --base-url https://openrouter.ai/api/v1
soseek research "What failure modes should a small job service test?"
soseek answer "What failure modes should a small job service test?"
```

`research` returns the evidence the model collected. `answer` also writes an answer with numbered citations. If you pass `--providers all`, the first search uses several providers and the model chooses what to look up next.

## CLI examples

By default, agents get a short text summary. Use `--json` for a single JSON result or `--stream` for NDJSON events followed by the result. See [CLI usage](USAGE.md) for all output modes and exit codes.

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

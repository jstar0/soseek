# Changelog

## Unreleased

### Added
- The console links to the source code, in the settings.
- Release packages include the licenses of the software they contain.

## 0.3.0

### Added
- `soseek local`: use your own keys on your own computer. Commands start the
  service on a loopback address when needed and it exits after 10 idle minutes.
- Research with any OpenAI-compatible model that supports function calling.
- Brave, SearXNG, and Jina, and a JSON file format for other search and read
  services. See [services and models](docs/PROVIDERS.md).
- `--about` for `read` and `runs source`: only the passages that relate to a
  question.
- A second research model takes over when the first one fails.
- An installer for Windows.
- A new web console in English and Chinese, light and dark, for desktop and phone. Ask
  on the first page and watch the websites come in. Every result shows what it rests
  on: one drop for each website, larger when more depends on it, joined when they say
  the same. Also spending by day, person, and service, and the state and recent
  failures of each service.
- `soseek open` opens the console signed in, also for the service on your own
  computer.
- `GET /v1/runs/{id}?wait=SECONDS` answers as soon as a task ends.
- Declared prices for credits and tokens, so estimates follow reported usage.

### Changed
- Plain output is much shorter and meant for agents as well as people. Use `--json`
  in programs.
- `answer` usually needs one round with the model instead of three or four. The goal
  is searched before the model starts, and the model writes the answer when it ends
  its research.
- The skill takes a third of its former size.
- A finished `answer` lists the sources it cites without their text. Read saved
  text with `runs source`, or use `--full`.
- A search reserves its own maximum cost instead of the general task budget, so
  parallel searches no longer block each other on the daily limit.
- Results arrive sooner. The CLI is told when a task ends instead of asking again and
  again, which takes about 150 ms off every command.
- Searches and page reads that a model asks for together run at the same time.
- An idle service uses no processor time, and large responses are compressed.
- A request the service refused is no longer reported as possibly accepted.
- When a connection breaks, the CLI connects again by itself. The same task is never
  started or charged twice.
- One very long page no longer leaves the pages read after it empty: `max_chars` now
  counts for each page.
- Research no longer stops early because a page was inspected before it was read.
- When every research model is refused or rate limited, soseek waits and asks again
  while enough time is left, instead of ending without an answer.
- Model requests refused with 502 or 503 no longer use up the budget for the answer.
- The result says when the service of a model refuses the text of a request, also when
  its gateway reports that as an outage.
- The installer picks the latest release.

### Fixed
- Reading pages failed on computers where proxy software answers DNS lookups with
  placeholder addresses.
- A model that stops before searching is asked once to try.
- A model that has just failed is no longer asked to write the answer.
- A model reply cut off by its output limit is reported instead of being taken for
  a finished plan.

## 0.2.0

Compact evidence view, saved source windows, and Exa excerpts in ordinary search.

## 0.1.0

First release: CLI, server, provider adapters, Grok research, and admin console.

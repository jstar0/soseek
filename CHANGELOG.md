# Changelog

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
- Results arrive sooner: the CLI checks more often in the first seconds.
- A request the service refused is no longer reported as possibly accepted.
- The installer picks the latest release.

### Fixed
- Reading pages failed on computers where proxy software answers DNS lookups with
  placeholder addresses.
- A model that stops before searching is asked once to try.
- A model reply cut off by its output limit is reported instead of being taken for
  a finished plan.

## 0.2.0

Compact evidence view, saved source windows, and Exa excerpts in ordinary search.

## 0.1.0

First release: CLI, server, provider adapters, Grok research, and admin console.

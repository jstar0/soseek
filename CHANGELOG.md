# Changelog

## Unreleased

### Added
- `soseek operations PROVIDER.OPERATION` shows the options of one operation.
- `soseek skill more` prints what an agent needs only now and then, such as set-up,
  options of a service, long tasks, and costs.

### Changed
- The skill is a third of its former size. Each agent session loads it once.
- `read --about` finds more of what a page says. It returns single rows of a table with the
  names of the columns, looks for whole names such as `gc.auto`, `--retry-delay`, or `%h`,
  and keeps the name of an option together with its description. Where documentation has a
  small table for each setting, it returns the line you ask for, such as the default.
- Pages are kept up to 400,000 bytes instead of 60,000, and `read` says when a page is
  longer. A `max_chars` in the settings of your own server stays as it is.
- Chinese, Japanese, and Korean characters count twice in excerpts, which makes these
  results about as long as English ones. Addresses show such letters instead of `%E4%BA%AC`.
- `soseek providers`, `operations`, and `usage` print short text. The list of services is
  about 90% shorter and the options of a service about 85% shorter than the JSON, which
  `--json` still returns.
- A combined search also looks at the question when services rank different pages equally.
  Before, the alphabetical order of their addresses decided.
- A combined search gives the other services eight more seconds after the first one has
  answered, and then returns what it has. Grok is still waited for.
- A search with `--providers all` is complete when one of the services cannot take part. A
  note names it. A search with named services still counts as partial.
- Costs say "at most" when a service reported neither a cost nor anything that has a price.
  They said "about", although the amount was the highest possible cost.

### Fixed
- In configuration files and scripts, lines that start with `#` counted as titles, and
  `read --about` left them out.
- One page with and without `.html` in its address counted as two results.
- Excerpts without the end of a sentence no longer stop in the middle of a word.
- Research stopped when the model asked for more than eight searches or pages at once. Now
  the first eight run, and the model is told to send the others again if it needs them.
- A complete answer counted as partial when a page could not be opened, or when the research
  model had made a call that could not run.
- Asking for a service that is not set up says so.

## 0.5.0

### Added
- `soseek setup` makes a new computer ready to search without a key, through Exa, Tavily,
  and Firecrawl, and opens a page where you can get and add your own keys.
- `soseek skill install` saves the skill where Claude Code, Codex, and other agents look
  for it.
- [Installation instructions for agents](docs/INSTALL.md), and [how to get API
  keys](docs/KEYS.md) at six services, with what is free.
- Parallel search across up to six services with `--providers all`. Results name the
  services that found the same page. Grok joins only when fewer than two other services
  are available, or when you name it, because its search is slower and costs more.
- `soseek answer` and `research` can start with a combined search.
- `store_results` sets for each channel whether its results are kept after the task.
- Search providers can now describe what they search with `about`. Agents can see these
  descriptions in `soseek providers` and in suggestions for other available services
  after a search.
- README in seven more languages, and the web console guide in English.

### Changed
- Changed settings apply without closing pages of the console that are open.
- Brave search results are no longer cached by default. They are removed about 10 minutes
  after the task or when the service stops. They were kept for seven days.
- Searches and reads fall back to the next available service when one rejects the key,
  runs out of quota, times out, or returns an error. The output names both. When
  services refuse without doing any work, every other one is asked.
- A limit that a service lifts within two seconds is waited out.
- The last line of a search names the service that answered. `queries[].providers` lists
  only the services that received the query.
- Rate-limited services are skipped when another service can answer.
- A model that searches more often than asked no longer stops the task, as long as its
  reported cost stays within the limit.
- Pages that differ only in `www.`, `http`, a trailing slash, or a text fragment are
  merged into one result.
- Searches and reads rejected with HTTP 401, 402, 403, or 429 are recorded as zero cost.
- A described service may state a cost of 0.
- Search with Grok lists the pages its answer cites first.

### Fixed
- Commands and pages that change settings at the same moment no longer undo each other.
- The service starts at the same port again, so an open page keeps working.
- A sign-in link that is used twice also ends the session it opened.
- Tavily's answer that a plan or pay-as-you-go limit is reached no longer counts as a
  wrong request.
- Adding a service again deletes the key that was set for it in the console.

## 0.4.0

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

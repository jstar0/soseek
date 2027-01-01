# More about soseek

## Setup and keys

Run `soseek doctor` to check access at no cost.

If nothing is configured, tell the user that Exa, Tavily, and Firecrawl accept limited requests without an account. Each receives the queries and page URLs it handles. Then run `soseek setup --no-browser`.

If the user has a soseek server, have them run `soseek auth login --server URL` in their own terminal instead. For server connection errors, compare the result with `SOSEEK_CONNECTION=direct soseek doctor`.

Keyless usage is limited by IP address. If all keyless services refuse requests, explain that the user can get a free API key. Run `soseek setup` to open the local settings page where they can get and enter it. Never ask for keys or tokens in chat.

Respect rate limits. Never switch keys to bypass them.

## Providers and options

- `soseek providers` lists available services. For a private collection, such as an internal wiki or team handbook, find a service that covers it and use `--provider NAME`. If a newly connected service is missing, add `--fresh`. Other listed services are options, not gaps in the results.
- By default, soseek tries one service, then the next if it fails. The output identifies which answered.
- `--providers A,B` searches specific services together. `--providers all` searches up to six in parallel and merges duplicate pages. Charges add up across services.
- Grok is slower. `--providers all` skips it when at least two other services are available. Name it explicitly to include it.
- A page found by several services still counts as one source.
- `soseek operations NAME` lists a service's options. Pass them with `--opt exa.category="research paper"`.
- `search` shows up to five results by default. Use `--limit` for more.

## Research and saved pages

- `answer` returns a cited answer. `research` returns the evidence. With either command, `--providers all` applies to the initial search. The model decides what to look up next.
- If no research model is configured, gather evidence with `search` and `read` and write the answer yourself.
- Before fetching a page again, check whether a previous run saved it. Use `soseek runs source RUN_ID S1 --about "…"` to retrieve other passages at no cost. `read` and `answer` print the run ID on their last line.

## Long tasks and costs

- `--budget-usd` and `--deadline 120s` lower the limits for one task. `soseek usage` shows spending. `--fresh` bypasses the cache and incurs a new charge.
- For long tasks, use `--detach`, then `soseek runs wait RUN_ID`. Ctrl-C and wait timeouts leave the task running. Use `runs cancel` to stop it.
- If you lose the response to a submission, use `soseek pending list` and `pending resume ID` to recover it without submitting another paid request.
- Add `--json` when a program needs to parse the output.

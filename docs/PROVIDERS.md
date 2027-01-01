# Search services and models

`soseek setup` opens a page for the services below that need only a key.
`soseek local add NAME` sets up any of them in a terminal. [Get API keys](KEYS.md)
explains how to sign up and what is free. A deployment uses the
same channel format in its `config.json`; see [self-hosting](../deploy/README.md).

| Name | Does | Key |
| --- | --- | --- |
| `exa` | search, read | [`EXA_API_KEY`](https://dashboard.exa.ai/api-keys) |
| `tavily` | search, read | [`TAVILY_API_KEY`](https://app.tavily.com/home) |
| `firecrawl` | search, read | [`FIRECRAWL_API_KEY`](https://www.firecrawl.dev/app/api-keys) |
| `serper` | search | [`SERPER_API_KEY`](https://serper.dev) |
| `brave` | search; results are [not kept](#results-that-are-not-kept) | [`BRAVE_API_KEY`](https://api-dashboard.search.brave.com/app/keys) |
| `searxng` | search | none; needs your own instance and `--base-url` |
| `jina` | read | [`JINA_API_KEY`](https://jina.ai/reader/), optional but some networks are refused without it |
| `grok` | search, research | [`XAI_API_KEY`](https://console.x.ai) and `--model` |
| `openai` | research | `OPENAI_API_KEY` or none, and `--model` |

All trademarks belong to their respective owners. soseek is not affiliated with or
endorsed by these services. Each has its own terms for what you may do with its results.

The first search service you add with a key becomes the default. If it rejects your key, reaches a
quota or rate limit, times out, or returns an error, soseek tries the next available
service. The output says which service failed and which one answered. The same applies to
`read`. When you select a service with `--provider`, soseek does not switch to another.

## Use without a key

Exa, Tavily, and Firecrawl answer some searches and page reads without an account. They
limit this for each network address and do not publish exact numbers. Some refuse VPNs,
proxies, and data centers.

```sh
soseek setup                      # turns all three on, the first time
soseek local add tavily --keyless
```

- soseek uses services with a key first. After a refusal it waits as long as the service
  says, or 10 minutes, and asks the next one meanwhile.
- Only `search` and `read` work this way. For Exa, soseek uses its public
  [MCP endpoint](https://docs.exa.ai/reference/exa-mcp), which knows fewer options and
  returns long pages in parts; soseek reads up to four of them.
- Nothing is charged, and usage shows a cost of 0.

On a server, set `"keyless": true` on the channel instead of a key. For Exa the
`base_url` is `https://mcp.exa.ai`.

## Search several at once

```sh
soseek search "query" --providers all
soseek search "query" --providers exa,tavily
soseek answer "question" --providers all
```

`--providers all` searches up to six available services in parallel. `--providers A,B`
selects some of them.

`all` leaves out Grok when two or more other services are available. Grok search is done
by a model, so it is slower and costs more. In our tests one search took 14 to 30 seconds
and cost about $0.09. To include it, name it: `--providers exa,tavily,grok`.

soseek merges duplicate pages and ranks results by their positions across services. Most
pages are found by one service only, so how well a page matches the question decides
between pages in the same position. When several services find the same page, the result
lists their names. By default, `search`
shows up to five results.

In a test with 49 questions, the text returned by three services together contained every
fact we looked for in 46 cases, and the text of each one alone in 41 to 44. The amount of
text was similar. The difference was largest for questions that ask for five or six facts
at once. [See the comparison](../evals/COMBINED.md).

A combined search incurs the charges of each of its services. If one fails, soseek returns
the results of the others and reports the failure. Once one service has answered, the
others have eight more seconds. Grok is exempt from this limit.

With `answer` and `research`, the selected services are used for the first search. The
research model decides what to look up next.

## Results that are not kept

By default, soseek does not cache Brave search results, because Brave's API terms allow
only transient storage. It removes them about 10 minutes after a task finishes, or
sooner if the service shuts down.

The question, usage records, the answer, and pages that another service also found or
read remain, and so do the addresses of pages the answer cites. Backups made before the
removal may still contain the results.

If your plan permits storage, set `"store_results": true` on the channel. Set it to
`false` for other services whose results may be kept only temporarily.

## SearXNG

SearXNG answers JSON only when `settings.yml` allows it:

```yaml
search:
  formats: [html, json]
```

This makes a search that needs no key and costs nothing.

## Research models

`openai` means the chat completions protocol, not only the company. Point it at
any endpoint that supports function calling:

```sh
soseek local add openai --model MODEL
soseek local add openai --model MODEL --base-url https://openrouter.ai/api/v1 --key-env OPENROUTER_API_KEY
soseek local add openai --model MODEL --base-url http://127.0.0.1:11434/v1
```

With `--base-url`, soseek does not pick up `OPENAI_API_KEY` by itself, so that key
is never sent to a different service. A model on your own computer needs no key.

Whether research works well depends on how well the model calls functions. An
endpoint that answers chat messages has not shown that yet; try one `answer` first.

If you add two models, the one added last leads. The other takes over when it fails,
and the result says so. On a server, list channel IDs in `planner_fallbacks`.

Models behind one gateway often go away together. When the last one is refused with
502 or 503, soseek asks it again after 3 seconds, then after 10, 20, and 30. When it is
rate limited, soseek waits as long as the service says. It stops waiting when less than
half of the time left would remain for the research. Models are paid by what they read
and write, so requests refused with 502, 503, or 429 are not counted. Other failures
may have been charged and stay reserved in the budget.

Some services refuse certain page text, for example about attacks. soseek then says that
the model's service refused the request. A second model from another service helps.

Most endpoints report tokens but no money. Give the model's list price so usage
and limits follow what you pay:

```sh
soseek local add openai --model MODEL --price-in 1.25 --price-out 10
```

Prices are USD per million tokens. Without them each model call counts as USD
0.10, usually more than it costs.

## Add another service without code

A service with a JSON API needs one file:

```json
{
  "name": "example",
  "title": "Example Search",
  "channel": {
    "about": "Example's product documentation",
    "base_url": "https://api.example.com/v1",
    "operations": ["search"],
    "cost_bounds_micros": {"search": 5000},
    "http": {
      "auth": "X-Api-Key: {key}",
      "search": {
        "path": "web/search",
        "input": "q",
        "limit": "count",
        "max_limit": 20,
        "params": {"country": "US"},
        "results": "web.results",
        "fields": {"url": "url", "title": "title", "snippet": "description", "published": "age"}
      }
    }
  }
}
```

```sh
soseek local add --from example.json --key-env EXAMPLE_KEY
soseek search "query" --provider example --opt example.country=DE
```

- `auth` is one header line; it defaults to `Authorization: Bearer {key}`. Add
  `"key": "none"` or `"key": "optional"` next to `title` for a service without one.
- `method` is `GET` with query parameters, or `POST` with a JSON body.
- `input` names the parameter that receives the query, or the page URL for `read`.
- `params` are fixed values. `--opt` can change these and no others.
- `results` is the dotted path to the result list. For `read` it is the page
  itself, and `fields.content` is required.
- `cost_bounds_micros` is the most one call can cost, in millionths of a USD. It
  counts as the cost when the service does not report one. Use `0` for a free service.
- `about` describes what the service searches, such as an internal wiki or a team
  handbook. Keep it to one line of up to 120 characters. Your agent can read it in
  `soseek providers`. After a search, soseek may also list available services
  that were not queried. You can set the description when adding a service:
  `soseek local add searxng --base-url URL --about "our internal wiki"`.
- A description cannot name a key file or variable. You pass the key yourself, so
  a file from someone else cannot choose which secret is sent to its address.

Services with asynchronous jobs or other formats need an adapter in
[`internal/provider`](../internal/provider). To make a described service available
by name for everyone, add the file to
[`internal/local/presets`](../internal/local/presets).

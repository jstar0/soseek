# Search services and models

`soseek local add NAME` sets up a service on your computer. A deployment uses the
same channel format in its `config.json`; see [self-hosting](../deploy/README.md).

| Name | Does | Key |
| --- | --- | --- |
| `exa` | search, read | [`EXA_API_KEY`](https://dashboard.exa.ai/api-keys) |
| `tavily` | search, read | [`TAVILY_API_KEY`](https://app.tavily.com/home) |
| `firecrawl` | search, read | [`FIRECRAWL_API_KEY`](https://www.firecrawl.dev/app/api-keys) |
| `serper` | search | [`SERPER_API_KEY`](https://serper.dev) |
| `brave` | search | [`BRAVE_API_KEY`](https://api-dashboard.search.brave.com/app/keys) |
| `searxng` | search | none; needs your own instance and `--base-url` |
| `jina` | read | [`JINA_API_KEY`](https://jina.ai/reader/), optional but some networks are refused without it |
| `grok` | search, research | [`XAI_API_KEY`](https://console.x.ai) and `--model` |
| `openai` | research | `OPENAI_API_KEY` or none, and `--model` |

The first search service you add is the default. The second is used when the first
fails in a way that is safe to retry. Pick others with `--provider` or combine
them with `--providers`.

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
  counts as the cost when the service does not report one.
- A description cannot name a key file or variable. You pass the key yourself, so
  a file from someone else cannot choose which secret is sent to its address.

Services with asynchronous jobs or other formats need an adapter in
[`internal/provider`](../internal/provider). To make a described service available
by name for everyone, add the file to
[`internal/local/presets`](../internal/local/presets).

# How to get an API key

**English** · [简体中文](KEYS.zh-CN.md)

You can try soseek without signing up. Exa, Tavily, and Firecrawl accept a limited number of requests without an API key. They limit usage by IP address and don't publish a fixed allowance. Some VPNs, proxies, and data center networks may be refused.

For more searches, get a free API key from one of the providers below.

## Which one should I choose?

Start with **Tavily** if you want to search and read web pages without adding a payment card. Its free allowance covers 1,000 ordinary searches a month.

**Firecrawl** also offers a monthly allowance without a card and can read pages that need a browser to load.

One search provider is enough to get started. Add another when you want to search several at once or have a fallback.

| Provider | Free allowance with an account | Payment card |
| --- | --- | --- |
| [Exa](#exa) | About 1,400 searches a month | May be needed for verification |
| [Tavily](#tavily) | 1,000 searches a month | No |
| [Firecrawl](#firecrawl) | 500 searches a month | No |
| [Serper](#serper) | 2,500 searches on signup | No |
| [Brave Search](#brave-search) | 1,000 searches a month | Credit card required |
| [Jina Reader](#jina-reader) | 10 million tokens on signup, for reading pages only | Not stated |

Allowances and card requirements were checked on the providers' websites on December 27, 2026. Search counts assume ordinary searches with up to 10 results. Reading pages and using additional features can draw on the same allowance.

Check the provider's current prices before buying credits or starting a paid plan.

## Add a key to soseek

1. Run `soseek setup` on your computer.
2. Open the provider's settings and choose **Get an API key**.
3. Follow the steps for that provider below.
4. Return to soseek, paste the key into the **API key** field, and choose **Save**.

soseek checks the key with one real search before saving it. For Jina Reader, it reads one page instead. The request counts toward your usage.

Paste the key into the local settings page. You don't need to send it to your agent.

You can now try a search.

```sh
soseek search "Go HTTP client timeout"
```

## Exa

Searches and reads web pages.

1. Sign in or create an account on the [API keys page](https://dashboard.exa.ai/api-keys).
2. Create an API key and copy it.
3. Return to soseek and save it under **Exa**.

Exa includes $10 in monthly credits. At $0.007 per ordinary search, that covers about 1,400 searches if you use the entire allowance for search. Exa may ask for a payment card to verify your account.

[Exa pricing](https://exa.ai/pricing)

## Tavily

Searches and reads web pages.

1. Sign in or create an account on the [Tavily dashboard](https://app.tavily.com/home).
2. Find your API key and copy it.
3. Return to soseek and save it under **Tavily**.

The free plan includes 1,000 credits a month. An ordinary search uses 1 credit. Reading pages also uses credits. No payment card is required for the free plan.

[Tavily pricing](https://www.tavily.com/pricing)

## Firecrawl

Searches and reads web pages, including pages that need a browser to load.

1. Sign in or create an account on the [API keys page](https://www.firecrawl.dev/app/api-keys).
2. Copy the key named **Default**. If no key is listed, create one.
3. Return to soseek and save it under **Firecrawl**.

The free plan includes 1,000 credits a month. An ordinary search uses 2 credits, so the allowance covers 500 searches. Reading a page uses 1 credit. No payment card is required for the free plan.

[Firecrawl pricing](https://www.firecrawl.dev/pricing)

## Serper

Searches Google through the Serper API.

1. [Create an account](https://serper.dev/signup) with your email address.
2. Copy your API key from the dashboard.
3. Return to soseek and save it under **Serper**.

New accounts get 2,500 free searches. Serper does not say whether this allowance renews. No payment card is required to sign up.

[Serper pricing](https://serper.dev)

## Brave Search

Searches Brave's own web index.

1. [Create an account](https://api-dashboard.search.brave.com/register).
2. Choose the Search plan and add a credit card.
3. Create and copy a key on the [API keys page](https://api-dashboard.search.brave.com/app/keys).
4. Return to soseek and save it under **Brave Search**.

The monthly allowance covers 1,000 ordinary searches. You need a credit card to activate the plan.

By default, soseek removes Brave search results about 10 minutes after a task finishes. [What stays in your history](PROVIDERS.md#results-that-are-not-kept)

[Brave Search pricing](https://api-dashboard.search.brave.com/documentation/pricing)

## Jina Reader

Reads a page when you already have its URL. To search the web, enable a search provider as well.

1. Open [Jina Reader](https://jina.ai/reader/) and choose the option to create an API key.
2. Copy the key.
3. Return to soseek and save it under **Jina Reader**.

New accounts get 10 million tokens. The number of pages you can read depends on their length.

[Jina Reader pricing](https://jina.ai/reader/)

## If your key doesn't work

- **Key rejected.** Check that you copied the entire key and pasted it under the right provider.
- **Usage limit reached.** Check the provider's dashboard. If the limit is temporary, wait and try again. If you've used your allowance, you can wait for it to renew, add another provider, or buy more credits.
- **Provider unavailable.** Try again later or use another provider.

To check one provider directly, specify its name.

```sh
soseek search "Go HTTP client timeout" --provider tavily
```

With `--provider`, soseek reports that provider's result or error without switching to another one.

## Without a browser

In your own terminal, run the command for the provider you want to add. For example:

```sh
soseek local add tavily
```

If `TAVILY_API_KEY` is already set, soseek uses it. Otherwise, it asks for the key without displaying it.

See [search services and models](PROVIDERS.md) for the other provider names, your own SearXNG instance, and research models.

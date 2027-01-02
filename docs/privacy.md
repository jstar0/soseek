# Data, keys and costs

[简体中文](privacy.zh-CN.md) · [Documentation](README.md)

## Who receives a request?

| Action | Who receives what |
| --- | --- |
| `soseek search` | Each selected search provider receives the search query. Without an explicit choice, soseek can try another configured provider if the first fails. |
| `soseek read` | The reading provider receives the page URL. With `--about`, soseek selects matching passages from the returned text without asking a model. |
| `soseek research` or `soseek answer` | The configured model endpoint receives the question and selected evidence, including source text. Search and reading providers receive the queries and URLs used for each step. |

In local mode, the soseek service runs on your computer and listens on a loopback address. It makes requests to the providers you use. The first `soseek setup` enables keyless access to Exa, Tavily and Firecrawl. You can turn them off individually in the settings page, or turn off all keyless access with `soseek setup --no-keyless`. Providers apply their own terms and retention policies. [Services and models](PROVIDERS.md)

If you connect to a team server, the CLI first sends the task and your soseek access token to that server. The server makes provider calls with keys configured by its administrator. Ordinary API tokens can read their own tasks. Administrators can view all tasks, queries and results. Ask the server operator which providers it uses and how long it keeps data. [Team administration](ADMIN.md)

## What does soseek keep?

| Item | Where to look |
| --- | --- |
| Local settings and provider keys | `~/.config/soseek/local`. Keys you save in local setup are kept in private files. |
| Local queries, retrieved pages, answers and usage | SQLite and derived exports under `~/.local/state/soseek/local`. |
| Team login | Client configuration under `~/.config/soseek` and a private token file. An administrator can revoke a team token on the server. |
| An unacknowledged submission | A private pending record under `~/.local/state/soseek` can hold the request for recovery. Acknowledging it removes the request body. Unacknowledged bodies expire after 24 hours. |

These are the default paths under your home folder, including on Windows. `XDG_CONFIG_HOME` and `XDG_STATE_HOME` can change the base directories. Keep them in a location accessible only to your account and administrators. Enter provider keys in the local settings page or the hidden terminal prompt. [Local configuration](USAGE.md#on-this-computer)

On a team server, SQLite holds task content and usage. soseek’s default content retention is seven days. Usage records may outlive the content, and server settings and backups can change how long the data remains available. Brave results usually expire sooner. [What is kept from providers](PROVIDERS.md#results-that-are-not-kept) · [Server backups](../deploy/README.md#backup-restore-upgrade)

## When does a call cost money?

- Keyless search and reading have no charge in soseek. Calls using your key can count against the provider’s free allowance or incur charges. Saving a key in local setup sends a verification request.
- A combined search can charge separately for each provider called. With `research` or `answer`, the model may charge for processing evidence and writing output as well.
- `soseek usage` and the Spending page distinguish reported, estimated and unconfirmed amounts. A timeout can leave the final charge unknown. Cancellation stops later work and asks active calls to stop. A provider may already have charged for them.

Use `--plan` on a task to see the plan and limits without calling upstream services, or `--budget-usd` to limit one run. The default local daily limit is $5 per UTC day. A team administrator sets the server’s limits. Compare actual charges with the provider’s billing records. [Set limits](USAGE.md#plan-and-bound-the-work) · [Costs and interrupted requests](COSTS-AND-RECOVERY.md)

To stop the local service or remove the CLI, Skill and your saved data, see [getting started](getting-started.md).

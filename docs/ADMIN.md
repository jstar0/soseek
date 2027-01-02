# Web console

[简体中文](ADMIN.zh-CN.md)

Use the web console to search, read a page, or ask a question. You can also review past tasks and spending, check service status, and manage access.

The console is built into `soseek` and `soseekd` and is available at `/admin/`. It requires no separate deployment. It works on phones and supports English and Chinese, with light and dark themes.

## Open it

```sh
soseek open
```

`soseek open` opens the console in your browser and signs you in. The link contains a single-use sign-in code that expires after one minute. It does not contain your access token.

If the CLI can’t open a browser, run `soseek open --print` and open the link in a browser that can reach the server. In local mode, open it on the same computer.

In local mode this works right away. On a server, your token needs administrator rights, as described below. You can also open `https://YOUR_SERVER/admin/` and enter an administrator’s access token.

## Make someone an administrator

**Administrators can read every user’s tasks and content.** Give these rights only to people who run the service.

Administrator rights are granted on the server itself. Existing access tokens keep working, and an upgrade never turns an ordinary user into an administrator.

```sh
# Find the principal ID of an existing token. The list never shows the tokens.
soseekd admin token-list --config /etc/soseek/config.json

# Grant administrator rights to that principal. Run this on the server.
soseekd admin grant --config /etc/soseek/config.json --id PRINCIPAL_ID
```

With containers, put `docker compose exec soseek` in front of the command. With systemd, run it as the `soseek` user, who may read the private database.

To create a new identity first, run this command. It shows the token once. Save it, then run `grant` with the principal ID it returns.

```sh
soseekd admin token-create --config /etc/soseek/config.json --name owner
```

A token or sign-in code is only used to start a session. After that the browser holds a session cookie (`HttpOnly`, `SameSite=Strict`, and `Secure` over HTTPS) that lasts 12 hours. The console does not keep tokens in localStorage, sessionStorage, or the URL. Signing out of the console ends that session only. It does not sign out the CLI or revoke a token.

The administration API accepts requests from its own origin only. Changes require the exact `Origin` and an administration header, and there is no CORS. Plain HTTP is allowed on loopback addresses only; use HTTPS for remote access. Do not host the page on another domain and call the API across origins.

## Follow a query through the console

The console below uses [sample data](images/ui/README.md). All amounts and accounts are illustrative.

### Find a search in the log

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="images/ui/log-en-dark.webp">
  <img src="images/ui/log-en-light.webp" width="100%" alt="Searches, page reads and answers in chronological order.">
</picture>

### Trace an answer to its sources

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="images/console-dark.webp">
  <img src="images/console-light.webp" width="100%" alt="An answer with three citations and the supporting sources.">
</picture>

### Compare spending by service

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="images/ui/spending-en-dark.webp">
  <img src="images/ui/spending-en-light.webp" width="100%" alt="Thirty days of sample spending broken down by service.">
</picture>

### Check services and members

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="images/ui/settings-en-dark.webp">
  <img src="images/ui/settings-en-light.webp" width="100%" alt="Service and member lists from the demonstration server.">
</picture>

## What you can do

| Page | Actions | Notes |
|---|---|---|
| Home | Ask, search, or read a page. Pasting an address switches to reading | The services used may charge for each request |
| Log | Review everyone’s tasks and filter them by type, person, or text. Open a task to see its answer and sources, and the service, time, and cost of each step. Run it again or cancel it | Running a task again sends a new request and may incur charges. Canceling a task cannot undo requests already sent to a provider |
| Spending | Review spending by day, user, or service over the past 7, 30, or 90 days | The console identifies estimated costs and shows unconfirmed amounts separately. Dates use UTC. Check your provider’s invoice for the final amount |
| Settings → Services | See whether each service works, with its calls and failures in the last 24 hours. Try it, change its key, turn it off, or go back to the original key | To add a service or change an address or model, use `soseek local add` or the server configuration |
| Search services (opened by `soseek setup`) | On your own computer: turn services on or off, get a key, and add it. soseek tries a key once before saving it | On a server, change its configuration |
| Settings → People | Add a person or an agent, set a daily limit and allowed services, create a new token, or remove access | A token is shown once. Administrator rights cannot be granted here |
| Settings → Changes | See who changed what, and when | Tokens and keys are not recorded |

Each colored drop represents a website. In an answer with citations, larger drops represent sites cited more often. Drops that touch were cited together. For search results without a written answer, size reflects ranking, and drops may touch when their excerpts share similar wording. Clear water means no website has been found yet.

Hover over a sentence to highlight its sources, or over a drop to highlight the sentences that cite it.

Press `n` to open the question form, `/` to search the Log, and `Esc` to return from a task to the Log.

Ordinary `/v1` requests stay separated by principal, so knowing a task ID does not give access to someone else’s record. An administrator session does not change that check for ordinary API tokens.

A new token keeps the identity and its tasks. The old token and any console sessions of that identity stop working. Removing access blocks new requests and asks unfinished tasks to cancel. In the console, administrators cannot replace or remove their own access, and the last administrator cannot be removed. Use the commands on the server for that.

## Service keys

The console manages keys through the references in the server configuration. If several channels share one key file or environment variable, changing the key, turning it off, or going back to the original affects all of them. The console lists which ones.

- **Change key** (or **Enter key**, when there is none yet) stores a new key and turns the reference on. The console shows whether a key is set, replaced, or turned off. It never shows the key or part of it.
- **Turn off** stores that state, so the service does not quietly go back to the original key.
- **Use the original key** removes the replacement and reads the original `key_file` or `key_env` again. It does not change the channel, and it does not turn on a channel that the configuration disables.

Replacements are stored in `dirname(database)/credentials`. With the default database `/var/lib/soseek/soseek.db`, that is `/var/lib/soseek/credentials`. The directory has mode `0700`, its files `0600`, and both belong to the service user. The server refuses unsafe permissions and symbolic links. `/etc/soseek/credentials` can stay mounted read-only, because the console never changes it.

Keep the `credentials` directory when you upgrade or roll back. It is part of the Compose `data` volume and of `/var/lib/soseek` under systemd. Without it you lose replaced keys and turned-off states. Keep the same key paths and variable names in the configuration too, because replacements are tied to them.

If you remove or change a reference in the configuration, its replacement file stays for a rollback but no longer applies. It is still a secret. Delete it yourself when you no longer need to roll back.

`soseekd backup` creates a snapshot of the SQLite database and **does not include the `credentials` directory**. A full restore needs the database snapshot, the server configuration with its original secrets, and the `credentials` directory. Back that directory up with your other secrets, not with images, source code, logs, or database files. After restoring a database, check for tokens revoked, administrators added, and limits changed since the snapshot.

## HTTPS reverse proxy

The console and the API use one external origin. With systemd and a proxy on the same machine, the existing setup works as it is. In a container, the server may see the address of the Docker gateway or of the proxy container instead. Mapping a port to `127.0.0.1` on the host does not make requests look local inside the container.

If the server needs to know that a request arrived over HTTPS, list the exact address of the proxy in `trusted_proxies`, with `/32` for IPv4 or `/128` for IPv6. By default only loopback is trusted, and `X-Forwarded-Proto` from other clients is ignored. Do not use `0.0.0.0/0`, `::/0`, or a whole private network.

Look up the gateway or proxy address of your own network instead of copying one:

```sh
docker network inspect NETWORK_NAME --format '{{range .IPAM.Config}}{{println .Gateway}}{{end}}'
docker inspect CADDY_CONTAINER --format '{{range .NetworkSettings.Networks}}{{println .IPAddress}}{{end}}'
```

A proxy on the host usually reaches the container through the gateway. A proxy container in the same Docker network may use its own address. Trust only the address the server really sees, and update it when it changes. Keep the server’s port on loopback or a protected internal network.

## Build and develop

Building the console needs Node.js 24 or later and the pnpm version pinned in `web/package.json`. A running `soseekd` needs neither.

```sh
# From the repository root: install, build, and copy the files that Go embeds.
./scripts/build-web.sh

# Then build a server that includes the console.
go build -o bin/soseekd ./cmd/soseekd
```

The script runs `pnpm install --frozen-lockfile` and `pnpm build` in `web/`, checks that the scripts the page refers to exist, and copies `web/dist` to `internal/adminui/dist`. Generated files are not committed; only `placeholder.txt` is. `go test` and `go build` work without Node.js, but such a server answers `/admin/` with 503 and a hint, so do not release it.

`scripts/release.sh` runs the script before it compiles for each platform. The Docker build creates the console in a Node.js stage and copies it into the Go stage. The final image contains the Go binaries, system certificates, and time zone data.

To see changes to the interface, run a server with sample data. It calls no real service and costs nothing. It prints its address and a sign-in token:

```sh
go run ./internal/devserver
```

See [web/DESIGN.md](../web/DESIGN.md) for the interface rules and [web/README.md](../web/README.md) for the code.

## Browser testing

On December 25, 2026, we tested the console in Chromium, Firefox, and Safari using a server with sample data.

- **Chromium:** signing in, asking a question, reading an answer and its sources, adding a person, creating a token, turning off a service, spending, and changes. We tested both languages and themes at widths of 1500 and 390 pixels, along with empty lists, expired content, failed requests, a lost connection, a one-second delay, reduced motion, and no WebGL.
- **Firefox:** asking a question, answers, Spending, and the Log.
- **Safari in the iPhone simulator:** signing in, the home page, and an answer.

axe reported no accessibility violations on the pages tested in either theme. With 3,796 tasks stored, the request for the Log took about 13 ms. The [Chinese page](ADMIN.zh-CN.md#验证记录) also records the checks of the first version.

# Troubleshooting soseek

[简体中文](troubleshooting.zh-CN.md) · [Documentation](README.md)

## The terminal cannot find soseek

- On macOS or Linux, try `~/.local/bin/soseek version`. If that works, add the install directory to your shell’s `PATH` or keep using the full path.
- In Windows PowerShell, open a new terminal after installing. You can also run `& "$env:LOCALAPPDATA\Programs\soseek\soseek.exe" version`.
- If the full path fails, check the installer output and your download connection. The installer verifies the matching release archive before copying the CLI. If it reports a checksum error, obtain a fresh copy from Releases. [Install or update](getting-started.md) · [Releases](https://github.com/jstar0/soseek/releases)

## Your agent does not see the skill

Run `soseek skill install --json` as the same user and in the same environment where the agent runs commands. Check the paths in the output, then open a new agent session. If detection misses your client, use `soseek skill install --dir PATH_TO_SKILLS` with the directory that contains its individual skills.

`managed_elsewhere` means soseek left a symbolic link or other special path in place. Update the linked skill through the tool that manages it. If you upgraded the CLI, run `soseek skill install` again to update the installed instructions. [Agent setup](getting-started.md)

## Search or reading fails

Start with `soseek doctor`. It checks the authenticated API connection without calling a search service or model. In local mode, run `soseek local` to see which providers you have configured. For a server, use `soseek providers --fresh` to check what your token can use.

| What you see | What to do |
| --- | --- |
| Local setup says `no_search_service` | Open `soseek setup` and enable a provider that supports search. Some services only read pages. |
| Every keyless provider refuses the request | Keyless access is limited by IP address. VPNs, proxies and data centers can be refused. Add a key on the local setup page or use your team server. [API key guide](KEYS.md) |
| A keyed provider refuses the request | Check its key, quota and dashboard. Save or test a new key only when ready to use one request from that provider’s allowance. |
| A parallel search comes back partial | Read the warning for the failed provider. The successful providers’ results are still available. An explicit `--provider NAME` keeps the request on that service. |
| Search works, but `research` or `answer` fails | Check that a research model is configured and supports tool calling. Search and page reading can run without it. [Research models](PROVIDERS.md#research-models) |

After changing search settings, verify with a public query and check that a result includes a usable link and excerpt.

```sh
soseek search "Go HTTP client timeout"
```

## The team server or browser console will not open

- If `doctor` reports an authentication error, confirm the server address and check with the administrator that your token is still active. Run `soseek auth login --server URL` to sign in again. Enter the token in the hidden prompt.
- If you see `EOF`, a timeout or a TLS error, check the network and proxy settings. The default `environment` mode uses the system’s proxy environment variables. Where your network allows direct access, try `SOSEEK_CONNECTION=direct soseek doctor --json` in a Unix shell to compare connection paths without submitting a search. Use your network’s required connection settings afterward. [Server connection](USAGE.md#login-and-discovery)
- Run `soseek open` again if its browser sign-in code expired. On a machine without a browser, `soseek open --print` gives you a short-lived private link. Open it on the same computer for local mode. The console on a team server requires administrator access. [Web console](ADMIN.md)

## A request stopped before it returned an answer

Use `soseek runs get RUN_ID` to check an existing task or `soseek runs wait RUN_ID` to keep waiting. If the CLI printed a pending ID, use the recovery command it printed, such as `soseek pending resume PENDING_ID --json`. This picks up your original submission with the same server and token identity. A fresh request can create another run and another charge. [Recovery and costs](COSTS-AND-RECOVERY.md)

## Report a problem

Include `soseek version`, your operating system, local or server mode, and the command and error message with private values removed. Replace private prompts and URLs with public examples. Keep API keys, tokens, sign-in links and full logs out of the issue. Report possible vulnerabilities privately. [Open an issue](https://github.com/jstar0/soseek/issues/new/choose) · [Security reporting](../SECURITY.md)

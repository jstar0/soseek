# Agent examples

The figures use the repository's public evidence and cover English, Simplified Chinese, light mode and dark mode. The command and result in the Codex figure are set as an excerpt. The Claude Code figure shows one conversation from the evaluation.

- **Codex.** Codex ran soseek 0.6.0 against SQLite's Write-Ahead Logging documentation. The selected lines describe concurrent readers and a single writer. The response also returned a passage on WAL growth. [Command and output](sqlite-read.txt) · [SQLite documentation](https://sqlite.org/wal.html#concurrency)
- **Claude Code.** The figure uses `arm=soseek`, `group=0`, `pass=1` in the January 1, 2027 data. The five rows summarize the recorded tool calls and show cumulative context growth. The skill took 609 tokens to load in that session. The checks matched 13 of 13 expected facts. [Test method](../../../evals/COMPARISON.md) · [Questions](../../../evals/final-questions.json) · [Results](../../../evals/sessions-2027-01-01.json)

## Regenerate

Install Source Han Serif SC and Maple Mono NF for matching typography. With Node.js, librsvg and WebP tools available, run this from the repository root.

```sh
node docs/images/agents/draw.mjs
```

The generator reads the local command record and evaluation data. It creates 1,440 × 792 WebP images.

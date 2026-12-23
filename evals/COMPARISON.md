# soseek and built-in web tools

Run on 2026-12-24 with Claude Code 2.1.346 and Sonnet, once per question.
[Questions and expected answers](compare-questions.json) ·
[all 39 answers](compare-2026-12-24.json) · [script](compare.mjs)

| | Correct | Median time | Median context added | Largest | Agent model cost |
| --- | --- | --- | --- | --- | --- |
| `soseek search` / `read` | 13/13 | 13 s | 2,993 tokens | 11,822 | $0.341 |
| Built-in web tools | 13/13 | 18 s | 1,579 tokens | 5,445 | $0.375 |
| `soseek answer` | 13/13 | 44 s | 1,730 tokens | 2,749 | $0.212 |

"Context added" is how much the agent's own context grew from its first to its last
turn. "Agent model cost" is what Claude Code reported. It leaves out search charges
and, for `soseek answer`, the research model.

## What this shows

- Correctness was equal, so these questions do not separate the three.
- `soseek search` was faster. It returns ranked excerpts, and the agent usually
  needed one call.
- soseek did not save context. The built-in tools return a short summary.
- `soseek answer` kept its context cost low on broad questions, but took longest.

## Limits

- One run, one agent, one model, and 13 questions about software releases. Timing
  depends on the network and the hour.
- Nine questions need one or two facts; four need five or six.
- Expected answers were taken from the linked official pages, and from
  endoflife.date for some release dates, before the run. The PostgreSQL version that
  added one parameter was not on the linked page and came from prior knowledge. Grading is by pattern, so
  it checks that the facts are present and not the rest of the answer.
- For `soseek answer`, the research model was Sonnet behind a small test adapter
  around Claude Code. It exercises the research loop with real searches. It is not
  a test of any model provider's endpoint, and it adds start-up time to each round.
- An earlier run found that `answer` added about 4,900 tokens, mostly source
  excerpts that repeated the answer. It now lists only the sources it cites.

## Repeat it

```sh
node evals/compare.mjs results.json sonnet 1
```

This makes real, billed calls and uses the `soseek` on your `PATH`.

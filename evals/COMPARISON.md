# soseek and built-in web tools

Run on 2026-12-24 with Claude Code 2.1.346 and Sonnet, twice per question.
[Questions and expected answers](compare-questions.json) ·
[all 78 answers](compare-2026-12-24.json) · [script](compare.mjs)

| | Correct | Median context added | Largest | Median time | Agent model cost |
| --- | --- | --- | --- | --- | --- |
| `soseek answer` | 26/26 | 765 tokens | 1,231 | 28 s | $0.291 |
| `soseek search` / `read` | 26/26 | 829 tokens | 3,494 | 14 s | $0.348 |
| Built-in web tools | 26/26 | 1,320 tokens | 6,464 | 24 s | $0.748 |

Median context added, by kind of question:

| | One or two facts (9 questions) | Five or six facts (4 questions) |
| --- | --- | --- |
| `soseek answer` | 725 | 964 |
| `soseek search` / `read` | 735 | 2,127 |
| Built-in web tools | 1,360 | 1,152 |

"Context added" is how much the agent's own context grew from its first to its last
turn. "Agent model cost" is what Claude Code reported. It leaves out search charges
and, for `soseek answer`, the research model.

## Limits

- One agent, one model, and 13 questions about software releases and settings. Four
  tasks ran at a time, so times are comparable with each other but not with a single
  run.
- Correctness was equal, so these questions do not separate the three on quality.
- The output of soseek was improved while looking at these same questions. Another set
  of questions may show a smaller difference.
- Expected answers were taken from the linked official pages, and from
  endoflife.date for some release dates. The PostgreSQL version that added one
  parameter came from prior knowledge. Grading is by pattern, so it checks that the
  facts are present and not the rest of the answer.
- For `soseek answer`, the research model was Sonnet behind a small test adapter
  around Claude Code. It exercises the research loop with real searches. It is not
  a test of any model provider's endpoint, and it adds start-up time to each round.

## What changed after the first run

The first run, with one pass per question, had soseek behind: `search` added 2,993
tokens and `answer` 1,730, against 1,579 for the built-in tools. `answer` took 44 s.
Most of the output was field names and repeated excerpts. Since then:

- plain output replaces JSON for reading, and `read --about` returns passages instead
  of the first 12,000 characters
- `answer` searches the goal before the model starts and lets the model write the
  answer when it ends its research, so 26 answers took 31 model calls instead of about
  four each

## Repeat it

```sh
node evals/compare.mjs results.json sonnet 2
```

This makes real, billed calls and uses the `soseek` on your `PATH`.

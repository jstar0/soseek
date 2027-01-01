# soseek and Claude Code’s built-in web tools

How much context does Claude Code use to look things up? We compared three ways of answering the same questions, including the cost of loading the soseek skill.

With five questions per session, median context growth was **68% lower with `soseek answer`** and **54% lower with `soseek search` and `read`** than with Claude Code’s built-in web tools.

The two soseek methods made different tradeoffs. `answer` used the least context in Claude Code and took the longest. `search` and `read` gave the fastest answers. With a single question per session, `search` and `read` used more context at the median than the built-in tools.

## January 1, 2027 — Five questions per session

Claude Code 2.1.358 with Sonnet and soseek 0.6.0.

[Questions and expected answers](final-questions.json) · [Results](sessions-2027-01-01.json) · [Single-question results](single-2027-01-01.json) · [Script](sessions.mjs)

### Context and answer checks

| Method | Answers passing checks | Sessions | Median tokens added per session | Fewest | Most |
| --- | ---: | ---: | ---: | ---: | ---: |
| `soseek answer` | 80/80 | 16 | 4,655 | 3,974 | 6,756 |
| `soseek search` and `read` | 80/80 | 16 | 6,678 | 5,346 | 9,174 |
| Built-in web tools | 80/80 | 16 | 14,413 | 7,630 | 21,661 |

“Context added” measures how much Claude Code’s own context grew over a session. Both soseek configurations include the roughly 619 tokens used to load the skill once per session.

With `soseek answer`, a separate research model searches and reads pages before returning a cited answer to Claude Code. The context figures exclude the research model's tokens.

### Time, tool calls, and cost

| Method | Median time per question | Longest | Mean tool calls per question | Claude Code model cost |
| --- | ---: | ---: | ---: | ---: |
| `soseek answer` | 35 s | 81 s | 1.2 | $1.04 |
| `soseek search` and `read` | 6 s | 18 s | 1.4 | $1.21 |
| Built-in web tools | 11 s | 42 s | 2.1 | $3.12 |

Tool calls are the calls Claude Code made to answer a question. A single call to `soseek answer` can involve several searches and page reads inside soseek.

The cost column gives the total Claude Code reported for its own model across 80 answers per method. It excludes search provider charges and the cost of the research model used by `soseek answer`. These figures cannot tell you which method costs least overall.

### How much did the results vary?

We compared median context growth with the built-in tools separately in each round.

| Round | Reduction with `soseek answer` | Reduction with `search` and `read` |
| --- | ---: | ---: |
| 1 | 61% | 38% |
| 2 | 66% | 53% |
| 3 | 68% | 57% |
| 4 | 72% | 53% |
| All sessions | 68% | 54% |

The last row compares the medians across all 16 sessions per method. It is not an average of the four percentages.

We also paired sessions that covered the same five questions in the same round. `soseek answer` used less of Claude Code’s context in all 16 pairs. `search` and `read` used less in 15 of 16.

### What happens if you ask one question?

We tested `soseek search` and `read` against the built-in web tools again, starting a new session for every question. We ran each of the 20 questions twice per method.

| Questions | soseek median | Built-in median | soseek mean | Built-in mean |
| --- | ---: | ---: | ---: | ---: |
| All 20 | 1,724 | 1,555 | 1,911 | 2,243 |
| One or two facts (10 questions) | 1,409 | 1,322 | 1,567 | 1,489 |
| Four or five facts (10 questions) | 2,007 | 1,814 | 2,254 | 2,997 |

All figures in this table are tokens added per session.

Claude Code used about 640 tokens to load the soseek skill in each of these sessions. With a single question, that entire cost falls on one answer. In a longer session, the skill stays in context for the questions that follow.

The built-in tools used less context at the median in both groups. On questions with four or five parts, some runs with the built-in tools used considerably more context, bringing their mean above that of `search` and `read`.

| Method | Answers passing checks | Most tokens added | Time per question | Claude Code model cost |
| --- | ---: | ---: | ---: | ---: |
| `soseek search` and `read` | 40/40 | 3,990 | 10.5 s | $1.29 |
| Built-in web tools | 40/40 | 8,229 | 12.5 s | $1.42 |

The single-question test did not include `soseek answer`.

### How we tested

We prepared 20 new questions and their expected answers. Ten asked for one or two facts each, and ten asked for four or five. Five questions were in Chinese. We had never used these questions to tune the skill, adjust search rankings, or improve any other part of soseek.

We ran three configurations.

- **`soseek answer`.** Claude Code loaded the installed skill and delegated the question to soseek. Grok 4.6 served as the research model.
- **`soseek search` and `read`.** Claude Code loaded the installed skill, gathered the evidence, and wrote the answer itself. It could choose between searching one provider and searching several together. This configuration required no separate research model.
- **Built-in web tools.** Claude Code used its own web search and page reading tools.

In each round, we asked all 20 questions across four sessions, with five consecutive questions per session. We repeated this four times for each configuration.

We checked each answer programmatically against facts specified in advance. All 80 answers per method passed those checks.

### Limits

- **Agent and model.** We tested one agent with one model. Other agents may load skills differently or make different choices about when to search, read, or delegate a question.
- **What the checks cover.** Passing means the answer contained the expected facts. We did not grade the rest of the answer. These questions do not distinguish the three methods on answer quality.
- **Session length.** The main comparison covers five questions per session. The single-question results show how much the cost of loading the skill can matter in a shorter session.
- **Variation.** Context use with the built-in tools varied across runs. The reported percentages describe these particular sessions.
- **Cost.** We measured Claude Code’s context and model charges. Delegating research moves work to another model, which has its own context and cost.
- **Earlier development test.** A separate [set of 20 questions](unseen-questions.json) exposed problems with reading configuration defaults and handling research requests. Before those fixes, median context growth was 13,468 tokens with the built-in tools, 8,076 with `search` and `read`, and 4,856 with `answer` over two rounds for that method. All answers passed the checks. We kept those questions out of the main comparison.
- **Changes after testing `answer`.** Two of the 80 runs encountered a limit on the number of queries the research model could request in one round. Both answers passed the checks. We subsequently changed how soseek handles excess queries and when it reports an answer as partial. We did not rerun the `answer` comparison after those changes.

### Repeat the session tests

Run the following commands from the repository root. Each command writes its results to the specified file. Use different output filenames if you want to keep all three runs.

For the built-in tools and `soseek search` and `read`:

```sh
node evals/sessions.mjs results.json final-questions.json 5 4
```

For `soseek answer`, configure a research model in soseek before running:

```sh
node evals/sessions.mjs results.json final-questions.json 5 4 answer
```

For one question per session:

```sh
node evals/sessions.mjs results.json final-questions.json 1 2
```

The two numbers specify the number of questions per session and the number of rounds. These tests make real model and search requests and may incur charges.

## January 1, 2027 — Reading passages from web pages

We tested `soseek read --about` separately from Claude Code. The question here was whether the passages returned by soseek contained the facts we wanted from a page.

[Questions](page-questions.json) · [Results](pages-2027-01-01.json) · [Script](pages.mjs)

Across 56 real web pages, we identified 130 facts present in the page content. Version 0.5.0 returned passages containing 89 of them. Version 0.6.0 returned **123 of 130**, averaging 1,313 characters per page.

| Pages | Facts present on the pages | Found by 0.5.0 | Found by 0.6.0 |
| --- | ---: | ---: | ---: |
| Original 38 pages | 85 | 65 | 80 |
| 18 additional configuration reference pages | 45 | 24 | 43 |
| All 56 pages | 130 | 89 | 123 |

We compared 0.5.0 offline using the same page content as 0.6.0. In normal operation, 0.5.0 retained up to 60,000 bytes per page, compared with 400,000 in 0.6.0. Giving both versions the same content removes the additional disadvantage the older version had on long pages.

### Changes to passage selection

- When a relevant fact is in a table, soseek can return the matching row with its column headings.
- Many configuration references give each setting a small table listing its type, default value, and range. Earlier versions could find the setting's name but miss the row containing its default. `read --about` now selects the requested row.
- It recognizes names such as `gc.auto`, `--retry-delay`, and `%h` when selecting passages.
- Lines beginning with `#` in configuration files no longer cause relevant text to disappear because a comment was mistaken for a heading.

### How the pages were selected

We used 21 of the original 38 pages to develop the passage selection changes. We selected the other 17 after that work.

Those 17 pages contained 34 facts. Version 0.5.0 returned 23. The revised selector initially returned 28. We then made two further fixes based on these pages, bringing the count to 32.

The 18 additional pages came from configuration references for MySQL, Kafka, Spark, Django, Celery, nginx, PHP, and other software. We used three of these pages to develop the changes and consulted one more while working on them. The remaining 14 had not been examined during development.

The final count of 123 out of 130 includes pages used during development and pages selected later. It should not be treated as a result on entirely unseen pages.

### Repeat the page test

```sh
node evals/pages.mjs results.json
```

## December 24, 2026 — One software question per session

Claude Code 2.1.346 with Sonnet, twice per question.

[Questions and expected answers](compare-questions.json) · [All 78 answers](compare-2026-12-24.json) · [Script](compare.mjs)

This earlier test put the instructions for using soseek in the system prompt. It excluded the cost of loading the skill. In normal use, the current skill adds about 610 to 640 tokens once per session.

The 42% reduction reported for `soseek answer` compares the 765 and 1,320 tokens in the table below, before accounting for skill loading.

| Method | Answers passing checks | Median context added | Largest | Median time | Agent model cost |
| --- | ---: | ---: | ---: | ---: | ---: |
| `soseek answer` | 26/26 | 765 tokens | 1,231 | 28 s | $0.291 |
| `soseek search` / `read` | 26/26 | 829 tokens | 3,494 | 14 s | $0.348 |
| Built-in web tools | 26/26 | 1,320 tokens | 6,464 | 24 s | $0.748 |

Median context added by kind of question:

| Method | One or two facts (9 questions) | Five or six facts (4 questions) |
| --- | ---: | ---: |
| `soseek answer` | 725 | 964 |
| `soseek search` / `read` | 735 | 2,127 |
| Built-in web tools | 1,360 | 1,152 |

“Context added” measures how much the agent's own context grew between the beginning and end of the task. “Agent model cost” is what Claude Code reported. It excludes search charges and, for `soseek answer`, the research model.

### Limits

- We tested one agent, one model, and 13 questions about software releases and settings. Four tasks ran at a time, so the times are comparable with each other but may differ from a single run.
- All three methods passed every predefined check. These questions do not distinguish the methods on answer quality.
- We used the same questions to improve soseek's output. Another set of questions may show a smaller difference.
- Expected answers came from the linked official pages and, for some release dates, from endoflife.date. The PostgreSQL version that introduced one parameter came from prior knowledge. Pattern-based grading checks for the expected facts and leaves the rest of the answer unassessed.
- For `soseek answer`, the research model was Sonnet behind a small test adapter around Claude Code. This exercised the research loop with real searches. It did not test a model provider's endpoint, and the adapter added start-up time to each round.
- The December and January tests used different questions, versions, session lengths, instructions, and research models. Their context figures are not directly comparable.

### What changed after the initial run

In an earlier run with one pass per question, `search` added 2,993 tokens and `answer` added 1,730, compared with 1,579 for the built-in tools. `answer` took 44 seconds. Much of the output consisted of field names and repeated excerpts.

We made two changes before the December 24 comparison.

- Plain text replaced JSON for output intended for agents to read. `read --about` began returning relevant passages in place of the opening 12,000 characters.
- `answer` began searching the goal before starting the model and letting the model write the answer as it finished its research. The 26 answers took 31 model calls, down from about four calls per answer.

### Repeat the earlier test

```sh
node evals/compare.mjs results.json sonnet 2
```

This makes real, billed calls and uses the `soseek` executable on your `PATH`.

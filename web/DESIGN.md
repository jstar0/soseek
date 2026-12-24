# Console design

The console answers four questions for the person who runs soseek: what was looked
up, what it cost, which service is in trouble, and who may use it. It is a tool that
stays open next to a terminal, so it is quiet until something needs attention.

## Idea: ink and highlighter

Dark ink on white, and one highlighter. The yellow marks **one kind of thing: what
you should look at now** — the current page, the selected task, the sources an answer
rests on, and a token that is shown once. It is never decoration, a status, or the
color of an ordinary button.

The second recurring element is the **trace**: a strip that shows what a task did over
time. Blue looks for pages, green reads them, violet is the model. A failed call is a
hollow red bar. All rows of a list share one time scale, so a long bar is a long task.

## Tokens

All values are in [`src/index.css`](src/index.css); components use the names only.

| Name | Light | Dark | Use |
| --- | --- | --- | --- |
| `ground`, `panel`, `raised` | `#ffffff` `#f5f6f8` `#ffffff` | `#15171c` `#1c1f26` `#20242c` | page, quiet areas, menus |
| `ink`, `ink-2`, `ink-3` | `#14171f` `#4f5665` `#6b7282` | `#eceef2` `#b0b6c3` `#8d94a3` | text, supporting text, least important text |
| `rail` | `#171b26` | `#0e1014` | navigation |
| `mark` | `#ffe14d` | `#ffe14d` | the highlighter, always with `mark-ink` text |
| `search`, `read`, `model` | `#257de0` `#00a888` `#6a4ce2` | `#338ced` `#00a888` `#9887ef` | kinds of calls, always next to a word |
| `good`, `warn`, `bad` | `#0b7a4b` `#a84a00` `#c62828` | `#4cc38a` `#f0a04b` `#f2787a` | state, always next to a word |

The three call colors were checked for color blindness and contrast on both grounds.

- **Type:** Instrument Sans, with the system font for Chinese. Body 14 px, supporting
  text 13 px, page titles 20 px. Figures have equal width so columns line up.
- **Shape:** 6 px corners on controls and 8 px on panels. Lines separate rows. Only
  things that float have a shadow.
- **Motion:** opacity and small movements on dialogs and messages. Everything stops
  when the system asks for reduced motion.

## Rules

- Rows and lines, not cards. A box is used only for something that floats or a problem.
- Success is quiet: a gray check mark. Color is for what needs a look.
- Say what happened in plain words. Codes and raw data are one click away.
- Money shows what the services reported, what is estimated (`≈`), and what is not
  confirmed. Never add up a number that looks more exact than it is.
- A refresh never empties a page. Loading for the first time holds the place of the
  list; later loads replace the content in place.
- Every list says what to do when it is empty.
- Each text exists in English and Chinese, next to each other: `t("Tasks", "任务")`.

## Sizes

| Width | Layout |
| --- | --- |
| from 1280 px | navigation, list, and task side by side |
| 768–1279 px | navigation and list; an open task takes the place of the list |
| below 768 px | navigation at the bottom, one column |

The list drops columns by its own width, not the window's: the trace first, then cost
and duration. The question and the time always stay.

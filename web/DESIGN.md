# Console design

The console answers a few questions for the person who runs soseek: what was looked
up and what it rests on, what it cost, which service is in trouble, and who may use
it. It stays open next to a terminal, so it is quiet, uses few words, and moves only
when something happens.

## Idea: a result is made of its sources

The page has no color of its own. All color comes from **drops**, and a drop always
means the same thing: one website that a result rests on.

| What you see | What it means |
| --- | --- |
| a drop | one website; its color belongs to that website on every page |
| its size | how much of the result rests on it |
| drops that run into each other | they back the same statement, or say much the same |
| drops that stay apart | nothing connects them; they never touch |
| clear water | no website yet, or none at all |

So every answer has a shape of its own, and the list shows the same shapes small. On
the spending page a drop is a service and its size is the money it cost. On the setup
page it is a service that is in use: large with a key, small without one, and all of them
joined, because they can be searched together.

For a written answer the server counts the statements that cite a website. For a search
it uses the order of the results, and joins websites whose excerpts share at least a
quarter of their words. This is in [`internal/store/drops.go`](../internal/store/drops.go);
[`src/lib/drops.ts`](src/lib/drops.ts) only turns it into sizes and places. The same
result always gets the same shape.

Never use a drop as decoration, and never give a color a meaning of its own ("green is
good"). Everything a drop says is also there as text.

## Ink

A drop is ink with light going through it: deep where the light enters, brighter where
it gathers on the far side, with a few broad folds. Inks run into each other only where
their drops touch. The shadow is short and faint.

- Each ink has three depths and one very dark tone for the words on it. The names keep
  a contrast of at least 4.5 to 1; a test checks this.
- The inks were chosen to stay apart for people with red or green color blindness as
  well, which is why the blue is dark and the violet is light.
- Not too much: no glow around the drops, no fine texture, no highlight that looks like
  glass, no flat candy color. All of these were tried and rejected.

## Type and page

Values are in [`src/index.css`](src/index.css); components use the names only.

- The system font in medium weight. A question is as large as its length allows: up to
  44 letters large, up to 110 medium, longer ones small. A Chinese character counts as
  two letters.
- Words are on the left and drops on the right. On a phone the order is title, drops,
  words.
- No cards, borders, or colored buttons. Rows are separated by space. Only something
  that floats has a shadow.
- An action is a word. The one main action of a place is a black pill.
- `bad` is the only color for text, for something that did not work and always next to
  words that say what.

## Motion

- One body of drops lives behind all pages and moves from place to place. A small
  picture in the list grows into the page of its task and returns to its own row.
- After asking, the question stays in sight and moves to the top. The drops of the day
  run into clear water, and the websites come out of it as they are found.
- Springs, not timed curves. Nothing flashes, nothing jumps, and pointing at something
  never moves text.
- At rest nothing is drawn at all: about five seconds after the last event the page
  costs no processor time.
- With reduced motion everything is in its place at once. Without WebGL the drops are
  plain circles.

## Words

- Say what happened in plain words, one short line for each state. Codes and raw data
  are under "How it was done".
- Say each thing once. A number that is in the list is not on the drop as well, and an
  excerpt does not repeat the answer above it.
- What is as it should be needs no word: a service that works has no label. Who asked,
  how long it took, and every step are one click away.
- Money shows what the services reported, what is estimated (`≈`), and what is not
  confirmed. Never add up a number that looks more exact than it is.
- A refresh never empties a page, and every empty page says what to do.
- Each text exists in English and Chinese, next to each other: `t("Log", "记录")`.

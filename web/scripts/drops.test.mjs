import test from "node:test";
import assert from "node:assert/strict";
import { APART, arrange, dropsOf, INKS, swell } from "../src/lib/drops.ts";
import fs from "node:fs";
import { breakable, isAddress, lengthOf, plain, shown, siteOf, tidy, unwrap } from "../src/lib/text.ts";
import { gapName } from "../src/lib/words.ts";

const found = [
  { site: "go.dev", weight: 3, with: [1, 2] },
  { site: "github.com", weight: 2, with: [3] },
  { site: "pkg.go.dev", weight: 1.5 },
  { site: "wikipedia.org", weight: 1 },
  { site: "example.org", weight: 1 },
  { site: "example.cn", weight: 0.4 },
];
const joined = (a, b) => found[a].with?.includes(b) || found[b].with?.includes(a);

test("drops touch when they back the same thing, and never otherwise", () => {
  for (let run = 0; run < 60; run++) {
    const drops = dropsOf(found);
    const shape = arrange(drops, `run_${run}`);
    for (const places of [shape.places, swell(shape, drops, new Set(["example.cn"]))])
      for (let a = 0; a < places.length; a++)
        for (let b = a + 1; b < places.length; b++) {
          const gap = Math.hypot(places[a].x - places[b].x, places[a].y - places[b].y) - places[a].r - places[b].r;
          if (!joined(a, b)) assert.ok(gap > APART * 0.9, `run ${run}: ${a} and ${b} are ${gap.toFixed(3)} apart`);
          else if (places === shape.places) assert.ok(gap < APART, `run ${run}: ${a} and ${b} came apart: ${gap.toFixed(3)}`);
        }
  }
});

test("the same result always has the same shape, and a website its own color", () => {
  const drops = dropsOf(found);
  assert.deepEqual(arrange(drops, "a"), arrange(dropsOf(found), "a"));
  assert.notDeepEqual(arrange(drops, "a").places, arrange(drops, "b").places);
  assert.equal(new Set(drops.map((d) => d.ink)).size, drops.length);
  assert.equal(dropsOf([{ site: "go.dev", weight: 9 }])[0].ink, drops[0].ink);
  assert.ok(arrange([], "empty").places.length === 0);
});

test("a website with a name in another script is found by its address", () => {
  const [drop] = dropsOf([{ site: "bücher.example", weight: 1 }]);
  assert.equal(drop.id, siteOf("https://bücher.example/a"));
  assert.equal(drop.label, "bücher.example");
});

test("a name can be read on every ink", () => {
  const light = (hex) => {
    const [r, g, b] = [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16) / 255).map((c) => (c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4));
    return 0.2126 * r + 0.7152 * g + 0.0722 * b;
  };
  for (const [, ink, , words] of INKS) assert.ok((light(ink) + 0.05) / (light(words) + 0.05) >= 4.5, ink);
});

test("addresses and excerpts read like text", () => {
  assert.equal(shown("https://www.example.com/a%20b/"), "example.com/a b");
  assert.equal(shown("https://example.com/%E0%A4%A"), "example.com/%E0%A4%A");
  assert.equal(siteOf("https://www.Example.com:8080/x"), "example.com");
  assert.equal(siteOf("not an address"), "not an address");
  assert.equal(plain("## Title\n\n**Bold** and [a link](https://example.com) ![x](y.png)\n- `code`"), "Title Bold and a link code");
  assert.ok(isAddress(" https://example.com/page "));
  assert.ok(!isAddress("what is https://example.com about"));
  assert.equal(lengthOf("想查什么？"), "short");
  assert.equal(lengthOf("x".repeat(200)), "long");
});

test("names in excerpts stay as they are", () => {
  assert.equal(plain("PRAGMA wal_autocheckpoint and sqlite3_step() are _not_ the *same*, 2 * 3"), "PRAGMA wal_autocheckpoint and sqlite3_step() are not the same, 2 * 3");
  assert.equal(plain("1\\. Overview of \\_names\\_"), "1. Overview of _names_");
});

test("a page is shown without what is not text", () => {
  assert.equal(tidy('[![SQLite](https://a.example/b_(1).svg)](https://a.example/)\n\nSmall.'), "Small.");
  assert.equal(tidy("One\n\n* * *\n\n- \n\n[](https://a.example/x)\n\nTwo"), "One\n\nTwo");
  assert.equal(tidy('See [the page](https://a.example/w_(x) "Title"), [above](#top) and ![x](<Base64-Image-Removed>)here<br>now'), "See [the page](https://a.example/w_(x)), above and here now");
  assert.equal(tidy("```\n![kept](x.png)\n* * *\n```"), "```\n![kept](x.png)\n* * *\n```");
  assert.equal(tidy("A claim [S1][S2].\n| a | b |\n|---|---|\n| 1 | 2 |"), "A claim [S1][S2].\n| a | b |\n|---|---|\n| 1 | 2 |");
  assert.equal(tidy("- [Age Rating\\\n\\\n4+\\\n\\\nYears](https://a.example/x)\n\nEnd\\"), "- [Age Rating · 4+ · Years](https://a.example/x)\n\nEnd");
  assert.equal(tidy("> said\n>\n> more"), "> said\n>\n> more");
  assert.equal(tidy("```\nnever closed\n* * *"), "```\nnever closed\n* * *");
  assert.equal(breakable("src/main/A.java and 24/7 / x").replaceAll("\u200b", "|"), "src/|main/|A.java and 24/|7 / x");
  assert.equal(tidy(tidy("a\n\n\n\n![x](y)\nb")), "a\n\nb");
});

test("every reason that the server writes has words for people", () => {
  const source = ["agent", "execute"].map((f) => fs.readFileSync(new URL(`../../internal/engine/${f}.go`, import.meta.url), "utf8")).join("\n");
  const reasons = [...source.matchAll(/s\.gaps = append\(s\.gaps, "([^"]+)"/g)].map((m) => m[1]);
  assert.ok(reasons.length >= 10);
  for (const reason of reasons) assert.ok(gapName(reason), reason);
  assert.equal(gapName("No second independent source was found."), "");
});

test("a hostile page cannot freeze the console", () => {
  const start = performance.now();
  for (const part of ["[", "![", "[\\\n", "[a](", "![a](", "```\n", "*a ", "_a ", "- ", "| ", "<", "\\"]) {
    tidy(part.repeat(60_000 / part.length));
    plain(part.repeat(3000 / part.length));
  }
  assert.ok(performance.now() - start < 1500, `${Math.round(performance.now() - start)} ms`);
});

test("lines broken to fit a width run on", () => {
  assert.deepEqual(unwrap(["To convert to WAL mode, use the pragma that is shown here on", "the next line."]), ["To convert to WAL mode, use the pragma that is shown here on the next line."]);
  assert.deepEqual(unwrap(["Small.", "Fast."]), ["Small.", "Fast."]);
  const statements = ["A long statement that stands on a line of its own. ".repeat(4), "Another one."];
  assert.deepEqual(unwrap(statements), statements);
});

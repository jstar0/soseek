import test from "node:test";
import assert from "node:assert/strict";
import { APART, arrange, dropsOf, INKS, swell } from "../src/lib/drops.ts";
import { isAddress, lengthOf, plain, shown, siteOf } from "../src/lib/text.ts";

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

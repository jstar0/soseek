import { siteOf } from "./text.ts";

/**
 * What a result rests on, as drops of color. One drop is one website: its size is
 * how much of the result it carries, and drops that back the same thing touch.
 * This file only decides sizes, colors and places; paint.ts draws them.
 */
export type Found = { site: string; weight: number; sources?: string[]; with?: number[] };
export type Drop = { id: string; label: string; note?: string; weight: number; ink: number; with?: number[] };
export type Place = { x: number; y: number; r: number };

/** Each ink in three depths: where light gathers, as it is, and where it is deep. The last is for words on it. */
export const INKS = [
  ["#ffb09c", "#f4533c", "#b81a4c", "#3a0310"],
  ["#a9d3ff", "#4d74fa", "#2f33c9", "#05082f"],
  ["#fff0a0", "#ffc42e", "#f0761a", "#472000"],
  ["#ffd0e4", "#ff7ab8", "#b9309f", "#420230"],
  ["#c8f7b4", "#23c18d", "#08798c", "#002a30"],
  ["#f0d4ff", "#b98fff", "#6443dc", "#1c0a55"],
  ["#ffd9a4", "#ff8c2e", "#d43d38", "#431200"],
  ["#d2fbf8", "#5accff", "#1f6fdc", "#032255"],
] as const;
/** Clear water: a result without any website, or none yet. On a light page, and on a dark one. */
export const CLEAR = [
  ["#ffffff", "#e6eaf0", "#a9b3c4", "#5f6269"],
  ["#99a2b5", "#434954", "#20232a", "#a6a8af"],
] as const;
export const WATER = INKS.length;
export const water: Drop[] = [
  { id: "water-1", label: "", weight: 5, ink: WATER, with: [1, 2] },
  { id: "water-2", label: "", weight: 2.4, ink: WATER, with: [2] },
  { id: "water-3", label: "", weight: 1.4, ink: WATER },
];

/** The same ink for a bar: deep at the start and light at the end. */
export const fill = (ink: number) => `linear-gradient(to right, ${INKS[ink][2]}, ${INKS[ink][1]} 38%, ${INKS[ink][1]} 62%, ${INKS[ink][0]} 125%)`;

export function hash(text: string) {
  let h = 2166136261;
  for (let i = 0; i < text.length; i++) h = Math.imul(h ^ text.charCodeAt(i), 16777619);
  return h >>> 0;
}

/** A website has the same color everywhere. Within one picture colors repeat only when all are used. */
export function inksOf(names: string[]) {
  const used = new Set<number>();
  return names.map((name) => {
    let ink = hash(name) % INKS.length;
    if (used.size < INKS.length) while (used.has(ink)) ink = (ink + 1) % INKS.length;
    used.add(ink);
    return ink;
  });
}

export function dropsOf(found: Found[]): Drop[] {
  const inks = inksOf(found.map((f) => f.site));
  return found.map((f, i) => ({ id: siteOf(`https://${f.site}`), label: f.site, weight: f.weight, ink: inks[i], with: f.with }));
}

/** How soft the skin between two drops is, relative to a drop that is the whole result. */
export const SKIN = 0.125;
export const APART = SKIN * 2.3; // closer than this, two drops would run together
const touching = (drops: Drop[], a: number, b: number) => !!(drops[a].with?.includes(b) || drops[b].with?.includes(a));

function relax(places: Place[], drops: Drop[], rounds: number) {
  const v = places.map(() => ({ x: 0, y: 0 }));
  const dt = 1 / 60;
  for (let n = 0; n < rounds; n++) {
    const force = places.map((p) => ({ x: -p.x * 8, y: -p.y * 8 }));
    for (let i = 0; i < places.length; i++)
      for (let j = i + 1; j < places.length; j++) {
        const a = places[i], b = places[j];
        const dx = b.x - a.x || 0.01, dy = b.y - a.y || 0.01, d = Math.hypot(dx, dy);
        const joined = touching(drops, i, j);
        const want = joined ? (a.r + b.r) * 0.86 : a.r + b.r + APART;
        const pull = (d - want) * (d < want ? 40 : joined ? 20 : 0);
        force[i].x += (dx / d) * pull;
        force[i].y += (dy / d) * pull;
        force[j].x -= (dx / d) * pull;
        force[j].y -= (dy / d) * pull;
      }
    const drag = Math.exp(-4.6 * dt);
    places.forEach((p, i) => {
      v[i].x = (v[i].x + force[i].x * dt) * drag;
      v[i].y = (v[i].y + force[i].y * dt) * drag;
      p.x += v[i].x * dt * 2;
      p.y += v[i].y * dt * 2;
    });
  }
  // Drops that have nothing to do with each other must not touch, whatever pulls at them.
  for (let n = 0; n < 60; n++)
    for (let i = 0; i < places.length; i++)
      for (let j = i + 1; j < places.length; j++) {
        if (touching(drops, i, j)) continue;
        const a = places[i], b = places[j];
        const dx = b.x - a.x || 0.01, dy = b.y - a.y || 0.01, d = Math.hypot(dx, dy);
        const short = (a.r + b.r + APART - d) / 2;
        if (short <= 0) continue;
        a.x -= (dx / d) * short;
        a.y -= (dy / d) * short;
        b.x += (dx / d) * short;
        b.y += (dy / d) * short;
      }
  return places;
}

export type Arrangement = { places: Place[]; width: number; height: number };
const known = new Map<string, Arrangement>();

/** Places drops around 0,0. The same result always gets the same shape, at any size. */
export function arrange(drops: Drop[], seed: string): Arrangement {
  const key = seed + drops.map((d) => `|${d.weight}:${d.with ?? ""}`).join("");
  const old = known.get(key);
  if (old) return old;
  const total = drops.reduce((sum, d) => sum + d.weight, 0) || 1;
  const start = (hash(seed) % 628) / 100;
  const places = relax(
    drops.map((d, i) => ({ r: Math.max(0.1, Math.sqrt(d.weight / total)), x: Math.cos(start + i * 2.399) * 0.5, y: Math.sin(start + i * 2.399) * 0.5 })),
    drops,
    360,
  );
  const [left, top, right, bottom] = bounds(places);
  for (const p of places) {
    p.x -= (left + right) / 2;
    p.y -= (top + bottom) / 2;
  }
  const made = { places, width: right - left, height: bottom - top };
  if (known.size > 500) known.clear();
  known.set(key, made);
  return made;
}

/** The same shape while some drops are looked at: those swell and the others make room. */
export function swell({ places }: Arrangement, drops: Drop[], ids: Set<string>) {
  return relax(places.map((p, i) => ({ ...p, r: p.r * (ids.has(drops[i].id) ? 1.16 : 0.82) })), drops, 60);
}

export function bounds(places: Place[]) {
  return places.reduce((b, p) => [Math.min(b[0], p.x - p.r), Math.min(b[1], p.y - p.r), Math.max(b[2], p.x + p.r), Math.max(b[3], p.y + p.r)], [Infinity, Infinity, -Infinity, -Infinity]);
}

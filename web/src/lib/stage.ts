import { arrange, INKS, SKIN, swell, WATER, type Arrangement, type Drop } from "./drops.ts";
import { painter, seedOf, zoomToFit } from "./paint.ts";

type Part = { drop: Drop; name: HTMLSpanElement; x: number; y: number; r: number; vx: number; vy: number; vr: number; tx: number; ty: number; tr: number; gone: boolean; grown: boolean };
type Frame = { left: number; top: number; width: number; height: number };
export type Show = {
  /** Names stay on the drops, or appear only for the one that is pointed at. */
  names: "always" | "pointed";
  /** Where the same drops were drawn small, so that they grow out of that place. */
  from?: Frame;
  /** New drops come in from outside because they were found just now. */
  arriving?: boolean;
  /** Keep moving a little, because work is going on. */
  busy?: boolean;
};

const still = () => matchMedia("(prefers-reduced-motion: reduce)").matches;
const OPEN = 0.86; // share of the free space that the drops may take
const LONE = 0.31; // radius of a result that rests on one website, relative to the space
const CALM = 0.17; // the same for clear water

/** A website without the part in front of its own name: "docs.python.org" is "python.org". */
const brief = (site: string) => {
  const parts = site.split(".");
  return parts.slice(parts.length > 2 && parts.at(-1)!.length === 2 && parts.at(-2)!.length <= 3 ? -3 : -2).join(".");
};

/**
 * The one large body of drops behind the page. Pages say what it shows and
 * where; it moves there from wherever it was, and stops drawing once it rests.
 */
class Stage {
  private canvas?: HTMLCanvasElement;
  private names?: HTMLElement;
  private paint?: ReturnType<typeof painter>;
  private scale = 1;
  private width = 1;
  private height = 1;
  private parts: Part[] = [];
  private spot: HTMLElement | null = null;
  private drops: Drop[] = [];
  private shape: Arrangement = { places: [], width: 1, height: 1 };
  private seed = "";
  private show_: Show = { names: "always" };
  private zoom = 0;
  private wanted = 1;
  private pointed: Set<string> | null = null;
  private life = 0;
  private lively = 0;
  private time = 0;
  private goal = { x: 0, y: 0, width: 0, height: 0 };
  private x = 0;
  private y = 0;
  private last = 0;
  private frame = 0;
  private leaving = 0;
  private landed?: () => void;

  mount(canvas: HTMLCanvasElement, names: HTMLElement) {
    this.canvas = canvas;
    this.names = names;
    this.paint = painter(canvas);
    const again = () => (this.measure(), this.aim(), this.settle(), this.draw());
    const watch = new ResizeObserver(again);
    watch.observe(canvas);
    const grown = new ResizeObserver(() => this.follow());
    grown.observe(document.body);
    const scroll = () => {
      if (this.spot && getComputedStyle(canvas).position === "fixed") again();
    };
    const wake = () => !document.hidden && this.wake();
    addEventListener("scroll", scroll, { passive: true });
    addEventListener("soseek:repaint", again);
    document.addEventListener("visibilitychange", wake);
    again();
    return () => {
      watch.disconnect();
      grown.disconnect();
      removeEventListener("scroll", scroll);
      removeEventListener("soseek:repaint", again);
      document.removeEventListener("visibilitychange", wake);
      cancelAnimationFrame(this.frame);
      this.frame = 0;
    };
  }

  show(spot: HTMLElement, drops: Drop[], seed: string, how: Show) {
    clearTimeout(this.leaving);
    this.landed = undefined;
    const first = !this.parts.some((p) => !p.gone);
    this.spot = spot;
    this.drops = drops;
    this.seed = seed;
    this.show_ = how;
    this.shape = arrange(drops, seed);
    this.pointed = null;
    this.measure();
    const ids = new Map(drops.map((d) => [d.id, d]));
    for (const p of this.parts) p.gone = !ids.has(p.drop.id);
    const area = this.area();
    const from = how.from && drops.length ? this.within(how.from) : undefined;
    const small = from ? zoomToFit(drops, seed, from.width * 0.94, from.height * 0.94) : 0;
    if (from) {
      this.parts.forEach((p) => p.name.remove());
      this.parts = [];
      this.zoom = small;
      this.x = from.left + from.width / 2;
      this.y = from.top + from.height / 2;
    }
    drops.forEach((drop, i) => {
      const old = this.parts.find((p) => p.drop.id === drop.id);
      if (old) {
        old.drop = drop;
        old.gone = false;
        return;
      }
      const place = this.shape.places[i];
      const name = document.createElement("span");
      name.style.opacity = "0";
      this.names?.append(name);
      const part: Part = { drop, name, x: area.x, y: area.y, r: 0, vx: 0, vy: 0, vr: 0, tx: 0, ty: 0, tr: 0, gone: false, grown: !!from };
      if (from) Object.assign(part, { x: from.left + from.width / 2 + place.x * small, y: from.top + from.height / 2 + place.y * small, r: place.r * small });
      else if (drop.ink === WATER || (how.arriving && this.parts.some((p) => p.gone && p.drop.ink === WATER))) Object.assign(part, { r: 2 }); // water gathers in the middle, and what is found comes out of it
      else if (how.arriving && !first) {
        const angle = Math.atan2(place.y || 0.1, place.x || 0.1), far = Math.max(area.width, area.height) * 0.62;
        Object.assign(part, { x: area.x + Math.cos(angle) * far, y: area.y + Math.sin(angle) * far, r: 3 });
      } else Object.assign(part, { x: area.x + place.x * this.wanted * 0.8, y: area.y + place.y * this.wanted * 0.8 });
      this.parts.push(part);
    });
    this.aim();
    if (!this.zoom || (first && !from)) {
      this.zoom = this.wanted;
      this.x = this.goal.x;
      this.y = this.goal.y;
    }
    this.stir();
    if (still()) this.settle();
    this.wake();
  }

  /** The page around the place may have changed, and the place with it. */
  follow() {
    if (!this.spot || this.landed) return;
    const now = this.area();
    if (Math.abs(now.x - this.goal.x) + Math.abs(now.y - this.goal.y) + Math.abs(now.width - this.goal.width) + Math.abs(now.height - this.goal.height) < 1) return;
    this.aim();
    if (still()) this.settle();
    this.wake();
  }

  /** Another page may take over in the same moment; only then nothing has to leave. */
  leave(spot: HTMLElement) {
    if (this.spot !== spot) return;
    this.spot = null;
    this.wait(0);
  }

  /** Keeps the drops a moment longer, for a list that is still loading. */
  wait(ms: number) {
    clearTimeout(this.leaving);
    this.leaving = window.setTimeout(() => {
      for (const p of this.parts) p.gone = true;
      this.aim();
      if (still()) this.settle();
      this.wake();
    }, ms);
  }

  /** Shrinks the drops into their small picture in a list. */
  land(frame: Frame, done: () => void) {
    clearTimeout(this.leaving);
    if (!this.parts.length || still()) {
      this.parts.forEach((p) => p.name.remove());
      this.parts = [];
      this.draw();
      return done();
    }
    const to = this.within(frame);
    const small = zoomToFit(this.drops, this.seed, to.width * 0.94, to.height * 0.94);
    this.spot = null;
    this.goal = { x: to.left + to.width / 2, y: to.top + to.height / 2, width: to.width, height: to.height };
    this.wanted = small;
    this.pointed = null;
    for (const p of this.parts) {
      const i = this.drops.findIndex((d) => d.id === p.drop.id), place = this.shape.places[i];
      if (!place) p.gone = true;
      p.name.style.opacity = "0";
      Object.assign(p, place ? { tx: to.left + to.width / 2 + place.x * small, ty: to.top + to.height / 2 + place.y * small, tr: place.r * small } : { tr: 0 });
    }
    this.landed = done;
    this.lively = 0;
    this.wake();
  }

  point(ids: string[] | null) {
    const next = ids?.length ? new Set(ids) : null;
    if (!next && !this.pointed) return;
    if (next && this.pointed && next.size === this.pointed.size && [...next].every((id) => this.pointed!.has(id))) return;
    this.pointed = next;
    this.aim();
    if (still()) this.settle();
    this.wake();
  }

  /** The drop at a point of the window. */
  at(x: number, y: number) {
    if (!this.canvas) return undefined;
    const box = this.canvas.getBoundingClientRect();
    return this.parts.find((p) => !p.gone && Math.hypot(p.x - x + box.left, p.y - y + box.top) < p.r)?.drop.id;
  }

  /** A press pushes the drops away for a moment. */
  poke(x: number, y: number) {
    if (!this.canvas || still()) return;
    const box = this.canvas.getBoundingClientRect();
    for (const p of this.parts) {
      const dx = p.x - (x - box.left), dy = p.y - (y - box.top), d = Math.hypot(dx, dy) || 1, push = 520 * Math.exp(-d / (p.r + 90));
      p.vx += (dx / d) * push;
      p.vy += (dy / d) * push;
      p.vr -= push * 0.16;
    }
    this.stir();
    this.wake();
  }

  /** Typing makes the drops tremble a little. */
  nudge() {
    if (still()) return;
    for (const p of this.parts) {
      p.vx += (Math.random() - 0.5) * 90;
      p.vy += (Math.random() - 0.5) * 90;
    }
    this.stir();
    this.wake();
  }

  private stir() {
    this.lively = performance.now() + 2500;
  }

  private measure() {
    if (!this.canvas) return;
    this.scale = Math.min(2, devicePixelRatio || 1);
    this.width = this.canvas.clientWidth || 1;
    this.height = this.canvas.clientHeight || 1;
    const w = Math.round(this.width * this.scale), h = Math.round(this.height * this.scale);
    if (this.canvas.width !== w || this.canvas.height !== h) Object.assign(this.canvas, { width: w, height: h });
  }

  private within(frame: Frame): Frame {
    const box = this.canvas!.getBoundingClientRect();
    return { left: frame.left - box.left, top: frame.top - box.top, width: frame.width, height: frame.height };
  }

  private area() {
    if (!this.spot || !this.canvas) return { x: this.width / 2, y: this.height / 2, width: this.width, height: this.height };
    const f = this.within(this.spot.getBoundingClientRect());
    return { x: f.left + f.width / 2, y: f.top + f.height / 2, width: f.width, height: f.height };
  }

  private aim() {
    if (this.spot) {
      const area = this.area();
      this.goal = area;
      this.wanted = Math.min((area.width * OPEN) / this.shape.width, (area.height * OPEN) / this.shape.height, Math.min(area.width, area.height) * (this.drops[0]?.ink === WATER ? CALM : LONE));
      if (!this.drops.length) this.wanted = this.zoom || 1; // what leaves keeps its look
      const places = this.pointed ? swell(this.shape, this.drops, this.pointed) : this.shape.places;
      this.drops.forEach((drop, i) => {
        const p = this.parts.find((p) => p.drop.id === drop.id);
        if (p) Object.assign(p, { tx: area.x + places[i].x * this.wanted, ty: area.y + places[i].y * this.wanted, tr: places[i].r * this.wanted });
      });
    }
    // What leaves flows towards the middle, into whatever comes next.
    const pull = this.spot && this.drops.length ? 0.75 : 0;
    for (const p of this.parts) if (p.gone) Object.assign(p, { tx: p.x + (this.goal.x - p.x) * pull, ty: p.y + (this.goal.y - p.y) * pull, tr: 0 });
    this.label();
  }

  /** Puts everything where it belongs at once. */
  private settle() {
    if (this.landed) return;
    this.parts = this.parts.filter((p) => !p.gone || (p.name.remove(), false));
    for (const p of this.parts) Object.assign(p, { x: p.tx, y: p.ty, r: p.tr, vx: 0, vy: 0, vr: 0, grown: true });
    this.label();
    this.zoom = this.wanted;
    this.x = this.goal.x;
    this.y = this.goal.y;
  }

  private label() {
    for (const p of this.parts) {
      const always = this.show_.names === "always", on = this.pointed?.has(p.drop.id);
      const full = p.drop.label, short = brief(full);
      const room = p.tr * 1.62, size = (text: string) => Math.min(19, room / (text.length * 0.56));
      const text = [full, short, short.split(".")[0]].find((name, i) => size(name) >= (i ? 12.5 : 15)) ?? "";
      const note = p.tr > 52 ? p.drop.note : "";
      if (p.name.dataset.text !== text + (note ?? "")) {
        p.name.dataset.text = text + (note ?? "");
        p.name.replaceChildren(text, ...(note && text ? [Object.assign(document.createElement("small"), { textContent: note })] : []));
      }
      p.name.style.color = INKS[p.drop.ink]?.[3] ?? "";
      if (text) p.name.style.fontSize = Math.max(12.5, size(text)).toFixed(1) + "px";
      p.name.style.opacity = !text || p.gone || !p.grown || (!always && !on) ? "0" : this.pointed && !on ? "0.3" : "1";
    }
  }

  private wake() {
    if (this.frame || !this.canvas) return;
    this.last = performance.now();
    this.frame = requestAnimationFrame(this.tick);
  }

  private tick = (now: number) => {
    this.frame = 0;
    const passed = Math.max(0.001, (now - this.last) / 1000), dt = Math.min(0.032, passed);
    this.last = now;
    const quiet = still();
    const alive = !quiet && (this.show_.busy || now < this.lively) && !this.landed ? 1 : 0;
    this.life += (alive - this.life) * (1 - Math.exp(-passed * 2)); // by the clock, so that a slow window rests as soon as a fast one
    this.time += dt * this.life;
    const pull = this.landed ? 150 : 74, drag = Math.exp(-(this.landed ? 23 : 12.5) * dt);
    let rest = this.life < 0.015 && !alive;
    for (const p of this.parts) {
      let { tx, ty } = p;
      if (p.drop.ink === WATER && this.life && !p.gone && !this.landed) {
        // Water tumbles slowly while it waits.
        const turn = this.time * (0.5 + p.tr / 90), dx = tx - this.goal.x, dy = ty - this.goal.y;
        tx = this.goal.x + dx * Math.cos(turn) - dy * Math.sin(turn);
        ty = this.goal.y + dx * Math.sin(turn) + dy * Math.cos(turn);
      }
      p.vx = (p.vx + (tx - p.x) * pull * dt) * drag;
      p.vy = (p.vy + (ty - p.y) * pull * dt) * drag;
      p.vr = (p.vr + (p.tr - p.r) * pull * dt) * drag;
      p.x += p.vx * dt;
      p.y += p.vy * dt;
      p.r = Math.max(0, p.r + p.vr * dt);
      if (Math.abs(tx - p.x) + Math.abs(ty - p.y) + Math.abs(p.tr - p.r) > 0.35 || Math.abs(p.vx) + Math.abs(p.vy) + Math.abs(p.vr) > 2) rest = false;
    }
    const grown = this.parts.filter((p) => !p.grown && p.r > p.tr * 0.72);
    if (grown.length) {
      for (const p of grown) p.grown = true;
      this.label();
    }
    this.x += (this.goal.x - this.x) * (1 - Math.exp(-dt * 7));
    this.y += (this.goal.y - this.y) * (1 - Math.exp(-dt * 7));
    this.zoom += (this.wanted - this.zoom) * (1 - Math.exp(-dt * 7));
    this.parts = this.parts.filter((p) => !p.gone || p.r > 0.4 || (p.name.remove(), false));
    if (rest) {
      this.life = 0;
      const done = this.landed;
      if (done) {
        this.landed = undefined;
        this.parts.forEach((p) => p.name.remove());
        this.parts = [];
        this.draw();
        return done();
      }
      if (this.drops[0]?.ink !== WATER) this.settle(); // water stays as it has turned
    }
    this.draw();
    if (!rest && !document.hidden) this.frame = requestAnimationFrame(this.tick);
  };

  private draw() {
    this.paint?.(this.parts.map((p) => ({ x: p.x, y: p.y, r: p.r, ink: p.drop.ink })), { skin: SKIN * this.zoom, time: this.time, scale: this.scale, shadow: this.landed ? 0 : 1, x: this.x, y: this.y, seed: seedOf(this.seed) });
    for (const p of this.parts) p.name.style.transform = `translate(${p.x.toFixed(1)}px,${p.y.toFixed(1)}px) translate(-50%,-50%)`;
  }
}

export const stage = new Stage();

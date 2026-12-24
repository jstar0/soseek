import { useEffect, useLayoutEffect, useRef, useSyncExternalStore } from "react";
import { water, type Drop } from "@/lib/drops";
import { emblem } from "@/lib/paint";
import { stage, type Show } from "@/lib/stage";
import { cn } from "@/lib/utils";

let painted = 0;
const useRepaint = () =>
  useSyncExternalStore(
    (f) => {
      const again = () => (painted++, f());
      addEventListener("soseek:repaint", again);
      return () => removeEventListener("soseek:repaint", again);
    },
    () => painted,
  );

/** The surface behind all pages. Everything it shows is also there as text. */
export function StageSurface() {
  const canvas = useRef<HTMLCanvasElement>(null);
  const names = useRef<HTMLDivElement>(null);
  useLayoutEffect(() => stage.mount(canvas.current!, names.current!), []);
  return (
    <>
      <canvas ref={canvas} aria-hidden className="stage" />
      <div ref={names} aria-hidden className="stage stage-names" />
    </>
  );
}

type SpotProps = { drops: Drop[]; seed: string; pointed?: string[] | null; onPoint?: (id: string | null) => void; onPick?: (id: string) => void; className?: string } & Partial<Show>;

/** The place on a page where the large drops belong. */
export function Spot({ drops, seed, names = "always", from, arriving, busy, pointed, onPoint, onPick, className }: SpotProps) {
  const spot = useRef<HTMLDivElement>(null);
  const start = useRef(from);
  const key = drops.map((d) => `${d.id}:${d.weight}:${d.note ?? ""}:${d.with ?? ""}`).join("|");
  useLayoutEffect(() => {
    stage.show(spot.current!, drops, seed, { names, from: start.current, arriving, busy });
    start.current = undefined;
    // the key stands for the drops
  }, [key, seed, names, arriving, busy]);
  useLayoutEffect(() => {
    const element = spot.current!;
    return () => stage.leave(element);
  }, []);
  useLayoutEffect(() => stage.follow());
  useEffect(() => stage.point(pointed ?? null), [pointed, key]);
  return (
    <div
      ref={spot}
      aria-hidden
      className={className}
      onPointerMove={(e) => e.pointerType === "mouse" && onPoint?.(stage.at(e.clientX, e.clientY) ?? null)}
      onPointerLeave={() => onPoint?.(null)}
      onPointerDown={(e) => stage.poke(e.clientX, e.clientY)}
      onClick={(e) => {
        const id = stage.at(e.clientX, e.clientY);
        if (!id) return;
        e.stopPropagation(); // a click anywhere else lets go of what is held
        onPick?.(id);
      }}
    />
  );
}

/** The same drops, small and still. A result without any is clear water, and smaller. */
export function Emblem({ drops, seed, size, id, waiting, className }: { drops: Drop[]; seed: string; size: number; id?: string; waiting?: boolean; className?: string }) {
  const canvas = useRef<HTMLCanvasElement>(null);
  const version = useRepaint();
  const shown = drops.length ? drops : water, wide = drops.length ? size : Math.round(size * 0.56);
  const key = shown.map((d) => `${d.id}:${d.weight}:${d.with ?? ""}`).join("|");
  useLayoutEffect(() => {
    if (canvas.current) emblem(canvas.current, shown, seed, wide);
  }, [key, seed, wide, version]);
  return (
    <span aria-hidden className={cn("grid shrink-0 place-items-center", waiting && "waiting", className)} style={{ width: size, height: size }}>
      <canvas ref={canvas} data-emblem={id} style={{ width: wide, height: wide }} />
    </span>
  );
}

export const Dot = ({ ink, size = 26, off }: { ink: number; size?: number; off?: boolean }) =>
  off ? (
    <span aria-hidden className="grid shrink-0 place-items-center" style={{ width: size, height: size }}>
      <span className="size-[52%] rounded-full border-[1.5px] border-line-strong" />
    </span>
  ) : (
    <Emblem drops={[{ id: "dot", label: "", weight: 1, ink }]} seed="dot" size={size} />
  );

/** A few drops in a row, as the mark at the end of a sentence. */
export function Marks({ inks }: { inks: (number | undefined)[] }) {
  return (
    <span aria-hidden className="inline-flex align-[-0.1em]">
      {inks.slice(0, 4).map((ink, i) => (
        <span key={i} className={cn("inline-block", i > 0 && "-ml-[0.22em]")}>
          <Dot ink={ink ?? 0} off={ink === undefined} size={16} />
        </span>
      ))}
    </span>
  );
}


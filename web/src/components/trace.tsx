import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";
import type { Step } from "@/lib/api";
import { duration } from "@/lib/format";
import { t } from "@/lib/i18n";
import { cn } from "@/lib/utils";
import { kindName, kindOf, providerName, type Kind } from "@/lib/words";

export const kindColor: Record<Kind, string> = { search: "bg-search", read: "bg-read", model: "bg-model" };

/** Puts calls that overlap in time on separate lines. */
export function lanes(steps: Step[]) {
  const ends: number[] = [];
  return steps.map((step) => {
    let lane = ends.findIndex((end) => end <= step.start_ms);
    if (lane < 0) lane = ends.push(0) - 1;
    ends[lane] = step.start_ms + step.length_ms;
    return lane;
  });
}

export function describe(steps: Step[]) {
  const groups = new Map<string, number>();
  for (const step of steps) {
    const name = kindName(kindOf(step.operation));
    groups.set(name, (groups.get(name) ?? 0) + 1);
  }
  const failed = steps.filter((s) => s.status !== "succeeded" && s.status !== "in_flight").length;
  return [...groups].map(([name, n]) => (n > 1 ? `${name} ×${n}` : name)).join(t(", ", "、")) + (failed ? t(`; ${failed} failed`, `；${failed} 次失败`) : "");
}

/** One time scale for a list of tasks, so a long bar means a long task. */
export function scaleOf(lengths: number[]) {
  const sorted = lengths.filter((n) => n > 0).sort((a, b) => a - b);
  return Math.max(4000, sorted[Math.floor(sorted.length * 0.95)] ?? 0);
}

/**
 * What a task did over time: blue looks for pages, green reads them, violet
 * thinks. A hollow red bar failed. A task longer than the scale fills the width.
 */
export function Trace({ steps, total, scale }: { steps: Step[]; total: number; scale: number }) {
  if (!steps.length) return null;
  const span = Math.max(scale, total, ...steps.map((s) => s.start_ms + s.length_ms), 1);
  const placed = lanes(steps);
  const count = Math.min(3, Math.max(...placed) + 1);
  return (
    <Tooltip>
      <TooltipTrigger asChild>
        <span className="relative block h-5 w-full" role="img" aria-label={describe(steps)}>
          {steps.map((step, i) => {
            const bad = step.status !== "succeeded" && step.status !== "in_flight";
            const height = count === 1 ? 8 : count === 2 ? 6 : 4;
            return (
              <span
                key={i}
                className={cn("absolute rounded-[2px]", bad ? "border-[1.5px] border-bad bg-ground" : kindColor[kindOf(step.operation)], step.status === "in_flight" && "animate-pulse")}
                style={{ left: `${(step.start_ms / span) * 100}%`, width: `max(5px, calc(${(step.length_ms / span) * 100}% - 1px))`, height, top: 10 - (count * (height + 1)) / 2 + Math.min(placed[i], 2) * (height + 1) }}
              />
            );
          })}
        </span>
      </TooltipTrigger>
      <TooltipContent side="top" className="px-3 py-2">
        <ul className="grid grid-cols-[auto_auto_auto] items-center gap-x-3 gap-y-1">
          {steps.slice(0, 12).map((step, i) => (
            <li key={i} className="contents">
              <span className="flex items-center gap-1.5">
                <span className={cn("h-2 w-2 rounded-[2px]", kindColor[kindOf(step.operation)])} />
                {kindName(kindOf(step.operation))}
              </span>
              <span className="text-rail-ink">{providerName(step.provider)}</span>
              <span className="text-right">{step.status === "succeeded" || step.status === "in_flight" ? duration(step.length_ms) : t("failed", "失败")}</span>
            </li>
          ))}
        </ul>
      </TooltipContent>
    </Tooltip>
  );
}

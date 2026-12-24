import type { Found } from "./drops.ts";
import type { Status, Task } from "./api.ts";

/** What is already known about a task when it is opened, so its page starts complete. */
export type Known = { subject: string; operation: string; drops: Found[]; status: Status };
const known = new Map<string, Known>();
export const remember = (id: string, what: Known) => {
  if (known.size > 300) known.clear();
  known.set(id, what);
};
export const recall = (id: string) => known.get(id);
export const rememberTask = (task: Task) => remember(task.run_id, { subject: task.query || task.url || "", operation: task.operation, drops: task.drops, status: task.status });

/** Where on the screen something was a moment ago, to continue from there. */
type Origin = { id: string; frame: DOMRect };
let picture: Origin | undefined;
let words: Origin | undefined;
let last: string | undefined;

export const openFrom = (id: string, frame: DOMRect) => (picture = { id, frame });
export const takePicture = (id: string) => {
  const found = picture?.id === id ? picture.frame : undefined;
  picture = undefined;
  return found;
};
export const askedFrom = (id: string, frame: DOMRect) => (words = { id, frame });
export const takeWords = (id: string) => {
  const found = words?.id === id ? words.frame : undefined;
  words = undefined;
  return found;
};
/** The task that was open, so that the list can take its drops back. */
export const leftTask = (id: string) => (last = id);
export const takeLeft = () => {
  const id = last;
  last = undefined;
  return id;
};

/** Opens a task from its small picture, if there is one in this link. */
export function rise(event: React.MouseEvent<HTMLElement>, id: string) {
  const canvas = event.currentTarget.querySelector("canvas");
  if (canvas && !event.metaKey && !event.ctrlKey && !event.shiftKey) openFrom(id, canvas.getBoundingClientRect());
}

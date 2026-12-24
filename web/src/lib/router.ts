import { useSyncExternalStore } from "react";

export const pages = ["tasks", "spending", "services", "people", "history"] as const;
export type Page = (typeof pages)[number];

const decoded = (id: string) => {
  try {
    return decodeURIComponent(id);
  } catch {
    return id; // a damaged link shows "not found" instead of an empty page
  }
};

/** The address is #/page or #/tasks/ID, so back, reload and links work. */
export function parse(hash: string): { page: Page; id?: string } {
  const [page, id] = hash.replace(/^#\/?/, "").split("/");
  return { page: pages.includes(page as Page) ? (page as Page) : "tasks", id: id ? decoded(id) : undefined };
}
export const link = (page: Page, id?: string) => `#/${page}${id ? "/" + encodeURIComponent(id) : ""}`;
export const go = (page: Page, id?: string) => {
  location.hash = link(page, id);
};
export function useRoute() {
  const hash = useSyncExternalStore(
    (f) => (addEventListener("hashchange", f), () => removeEventListener("hashchange", f)),
    () => location.hash,
  );
  return parse(hash);
}

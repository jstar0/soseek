import { useSyncExternalStore } from "react";

export type Page = "ask" | "tasks" | "spending" | "settings" | "setup";
export type Route = { page: Page; id?: string };

const decoded = (id: string) => {
  try {
    return decodeURIComponent(id);
  } catch {
    return id; // a damaged link shows "not found" instead of an empty page
  }
};

/**
 * The address is #/ to ask, #/tasks for the log, #/tasks/ID, #/spending,
 * #/settings/PART or #/setup/SERVICE, so back, reload and links work. Parts of the settings used to
 * be pages of their own; their addresses still work.
 */
export function parse(hash: string): Route {
  const [page, id] = hash.replace(/^#\/?/, "").split("/");
  if (page === "tasks" || page === "settings" || page === "setup") return { page, id: id ? decoded(id) : undefined };
  if (page === "spending") return { page, id: undefined };
  if (page === "services" || page === "people" || page === "history") return { page: "settings", id: page };
  return { page: "ask", id: undefined };
}
export const link = (page: Page, id?: string) => (page === "ask" ? "#/" : `#/${page}${id ? "/" + encodeURIComponent(id) : ""}`);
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

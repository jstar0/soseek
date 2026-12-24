/** Counts what a reader sees: a Chinese character is as wide as two letters. */
export const width = (text: string) => [...text].reduce((n, c) => n + (c.charCodeAt(0) > 0x2e80 ? 2 : 1), 0);
export const lengthOf = (text: string) => (width(text) <= 44 ? "short" : width(text) <= 110 ? "medium" : "long");

/** Excerpts come from pages with their markup; people read the words. */
export function plain(text: string) {
  return text
    .replace(/!\[[^\]]*\]\([^)]*\)/g, " ")
    .replace(/\[([^\]]*)\]\([^)]*\)/g, "$1")
    .replace(/^[\s>#*+|:-]+/gm, " ")
    .replace(/[*_`|]{1,3}/g, " ")
    .replace(/<[^>]{1,200}>/g, " ")
    .replace(/\s+/g, " ")
    .trim();
}
export const siteOf = (url?: string) => {
  try {
    return new URL(url ?? "").hostname.replace(/^www\./, "");
  } catch {
    return url ?? "";
  }
};
export const isAddress = (text: string) => /^https?:\/\/\S+\.\S+$/i.test(text.trim());
/** An address the way people say it: without the technical beginning. */
export const shown = (url: string) => {
  const short = url.replace(/^https?:\/\/(www\.)?/i, "").replace(/\/$/, "");
  try {
    return decodeURI(short);
  } catch {
    return short;
  }
};

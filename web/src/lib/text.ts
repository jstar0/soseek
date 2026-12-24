/** Counts what a reader sees: a Chinese character is as wide as two letters. */
export const width = (text: string) => [...text].reduce((n, c) => n + (c.charCodeAt(0) > 0x2e80 ? 2 : 1), 0);
export const lengthOf = (text: string) => (width(text) <= 44 ? "short" : width(text) <= 110 ? "medium" : "long");

/** Markdown writes a backslash before a sign that is meant as itself. */
export const unescape = (text: string) => text.replace(/\\([\\`*_{}[\]()#+\-.!|<>~])/g, "$1");

/** Excerpts come from pages with their markup; people read the words. */
export function plain(text: string) {
  const words = text
    .replace(/!\[[^\[\]]*\]\([^()]*\)/g, " ")
    .replace(/\[([^\[\]]*)\]\([^()]*\)/g, "$1")
    .replace(/(\*{1,3}|`{1,3})(\S(?:[^*`\n]*\S)?)\1/g, "$2")
    .replace(/(?<![\p{L}\p{N}_\\])(_{1,2})(\S(?:[^_\n]*\S)?)\1(?![\p{L}\p{N}_])/gu, "$2") // but not the _ inside a name
    .replace(/^[\s>#*+|:-]+/gm, " ")
    .replace(/(?<!\\)\|/g, " ")
    .replace(/<[^>]{1,200}>/g, " ");
  return unescape(words).replace(/\s+/g, " ").trim();
}

/** Takes out of a page what cannot be shown as text: pictures, empty links, lines, and links within the page. */
export function tidy(text: string) {
  // The odd parts are code, which stays as it is.
  const parts = text.replaceAll("\r", "").split(/^(```[^\n]*\n[\s\S]*?(?:^```[^\n]*$|(?![\s\S])))/m);
  return parts
    .map((part, i) => (i % 2 ? part : tidyWords(part)))
    .join("")
    .replace(/^\n+/, "")
    .trimEnd();
}

const target = String.raw`\((?:<[^>\n]*>|(?:[^\s()]|\([^\s()]*\))*)(?:\s+"[^"\n]*")?\)`;
const picture = new RegExp(String.raw`!\[(?:\\.|[^\[\]\\\n])*\]${target}`, "g");
/** A card on a page often becomes one link over several lines, each ending in a backslash. */
const link = new RegExp(String.raw`\[((?:\\[^]|[^\[\]\\\n])*)\]${target}`, "g");
const rule = /^\s*([-*_]\s*){3,}$/;

function tidyWords(text: string) {
  return text
    .replace(picture, "")
    .replace(link, (all, inner: string) => {
      const words = inner.split(/\\\n/).map((line) => line.trim()).filter(Boolean).join(" · ");
      const address = /\]\((https?:\/\/(?:[^\s()]|\([^\s()]*\))+)/.exec(all)?.[1];
      return !words ? "" : address ? `[${words}](${address})` : words;
    })
    .split("\n")
    .flatMap((line) => {
      const next = line.replace(/<br\s*\/?>/gi, " ").replace(/(?<!\\)\\$/, "");
      if (rule.test(next)) return [""];
      return line.trim() && /^\s*([-*+]|\d+[.)])?\s*$/.test(next) ? [] : [next];
    })
    .join("\n")
    .replace(/\n{3,}/g, "\n\n");
}
/** Lines that were only broken to fit a width run on; other line breaks were meant. */
export function unwrap(lines: string[]) {
  const longest = Math.max(...lines.map((line) => plain(line.slice(0, 1000)).length));
  if (lines.length < 2 || longest < 50 || longest > 110) return lines;
  return [lines.map((line) => line.trim()).join(" ").replace(/(?<=[\u3000-\u9fff\uff00-\uffef]) (?=[\u3000-\u9fff\uff00-\uffef])/g, "")];
}

/** Long names and addresses break after a slash, not in the middle of a word. */
export const breakable = (text: string) => text.replace(/([/?&])(?=[^\s/])/g, "$1\u200b");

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

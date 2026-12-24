import { Fragment, type ReactNode } from "react";
import { safeLink } from "@/lib/api";

/**
 * Shows the small part of Markdown that models use, as React elements. Nothing
 * from an answer or a page is ever inserted as HTML.
 */
export function Prose({ text, cite, className = "" }: { text: string; cite?: (id: string) => void; className?: string }) {
  const blocks: ReactNode[] = [];
  const lines = text.replaceAll("\r", "").split("\n");
  for (let i = 0; i < lines.length; ) {
    const line = lines[i];
    const key = blocks.length;
    if (!line.trim()) {
      i++;
    } else if (line.startsWith("```")) {
      const body: string[] = [];
      for (i++; i < lines.length && !lines[i].startsWith("```"); i++) body.push(lines[i]);
      i++;
      blocks.push(<pre key={key} className="overflow-x-auto rounded-md bg-panel p-3 font-mono text-xs leading-5">{body.join("\n")}</pre>);
    } else if (/^#{1,6}\s/.test(line)) {
      blocks.push(<h3 key={key} className="pt-2 font-semibold">{inline(line.replace(/^#+\s*/, ""), cite)}</h3>);
      i++;
    } else if (/^\s*([-*]|\d+[.)])\s/.test(line)) {
      const items: string[] = [];
      const ordered = /^\s*\d/.test(line);
      for (; i < lines.length && (/^\s*([-*]|\d+[.)])\s/.test(lines[i]) || (/^\s{2,}\S/.test(lines[i]) && items.length)); i++) {
        if (/^\s*([-*]|\d+[.)])\s/.test(lines[i])) items.push(lines[i].replace(/^\s*([-*]|\d+[.)])\s+/, ""));
        else items[items.length - 1] += " " + lines[i].trim();
      }
      const List = ordered ? "ol" : "ul";
      blocks.push(<List key={key} className={`space-y-1.5 pl-5 ${ordered ? "list-decimal" : "list-disc"} marker:text-ink-3`}>{items.map((item, n) => <li key={n}>{inline(item, cite)}</li>)}</List>);
    } else {
      const body = [line];
      for (i++; i < lines.length && lines[i].trim() && !/^(#{1,6}\s|```|\s*([-*]|\d+[.)])\s)/.test(lines[i]); i++) body.push(lines[i]);
      blocks.push(<p key={key}>{body.map((part, n) => <Fragment key={n}>{n > 0 && <br />}{inline(part, cite)}</Fragment>)}</p>);
    }
  }
  return <div className={`max-w-[68ch] space-y-3 break-words ${className}`}>{blocks}</div>;
}

const pattern = /(\[S\d+\])|(`[^`]+`)|(\*\*[^*]+\*\*)|\[([^\]]+)\]\((https?:\/\/[^\s)]+)\)|(https?:\/\/[^\s<>()\]]+[^\s<>()\].,;:!?])/g;

function inline(text: string, cite?: (id: string) => void): ReactNode[] {
  const out: ReactNode[] = [];
  let last = 0;
  for (const m of text.matchAll(pattern)) {
    if (m.index > last) out.push(text.slice(last, m.index));
    const key = out.length;
    if (m[1]) {
      const id = m[1].slice(1, -1);
      out.push(<button key={key} type="button" onClick={() => cite?.(id)} className="mx-0.5 rounded-[3px] bg-mark px-1 text-[0.8em] leading-[1.35] font-semibold text-mark-ink">{id}</button>);
    } else if (m[2]) out.push(<code key={key} className="rounded-sm bg-panel px-1 py-px font-mono text-[0.92em]">{m[2].slice(1, -1)}</code>);
    else if (m[3]) out.push(<strong key={key} className="font-semibold">{inline(m[3].slice(2, -2), cite)}</strong>);
    else {
      const href = safeLink(m[5] ?? m[6]);
      out.push(href ? <a key={key} href={href} target="_blank" rel="noreferrer noopener" className="link">{m[4] ?? m[6]}</a> : m[0]);
    }
    last = m.index + m[0].length;
  }
  if (last < text.length) out.push(text.slice(last));
  return out;
}

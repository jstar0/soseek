import { Fragment, type ReactNode } from "react";
import { Marks } from "@/components/drops";
import { safeLink } from "@/lib/api";
import { t } from "@/lib/i18n";
import { tidy, unescape, unwrap } from "@/lib/text";
import { cn } from "@/lib/utils";

/** How a text shows what it rests on. */
export type Citing = {
  /** Undefined for a website that is not among the drops, of which there are eight at most. */
  ink: (source: string) => number | undefined;
  /** Empty for a source that does not exist. */
  name: (source: string) => string;
  pointed: string[] | null;
  point: (sources: string[] | null) => void;
  pick: (sources: string[], said: HTMLElement) => void;
};

/**
 * Shows the small part of Markdown that models use, as React elements. Nothing
 * from an answer or a page is ever inserted as HTML.
 */
export function Prose({ text, citing, className }: { text: string; citing?: Citing; className?: string }) {
  const blocks: ReactNode[] = [];
  const lines = tidy(text).split("\n");
  for (let i = 0; i < lines.length; ) {
    const line = lines[i];
    const key = blocks.length;
    if (!line.trim()) {
      i++;
    } else if (line.startsWith("```")) {
      const body: string[] = [];
      for (i++; i < lines.length && !lines[i].startsWith("```"); i++) body.push(lines[i]);
      i++;
      blocks.push(<pre key={key} tabIndex={0} className="overflow-x-auto rounded-md bg-panel p-4 font-mono text-[0.78em] leading-relaxed">{body.join("\n")}</pre>);
    } else if (row.test(line)) {
      const rows: string[][] = [];
      for (; i < lines.length && row.test(lines[i]); i++) if (!/^[\s|:-]+$/.test(lines[i])) rows.push(lines[i].trim().slice(1, -1).split(/(?<!\\)\|/));
      // A column that held only pictures is empty now.
      const used = (rows[0] ?? []).map((_, n) => n).filter((n) => rows.some((cells) => cells[n]?.trim()));
      const [head, ...body] = rows.map((cells) => used.map((n) => (cells[n] ?? "").trim()));
      if (head)
        blocks.push(
          <div key={key} tabIndex={0} role="group" aria-label={t("Table", "表格")} className="overflow-x-auto text-[0.86em] leading-relaxed">
            <table>
              <thead><tr>{head.map((cell, n) => <th key={n} className="py-1.5 pr-6 text-left align-top font-semibold">{inline(cell)}</th>)}</tr></thead>
              <tbody>{body.map((cells, n) => <tr key={n}>{cells.map((cell, m) => <td key={m} className="max-w-[24em] min-w-[5em] py-1.5 pr-6 align-top">{statements(cell, citing)}</td>)}</tr>)}</tbody>
            </table>
          </div>,
        );
    } else if (line.startsWith(">")) {
      const body: string[] = [];
      for (; i < lines.length && lines[i].startsWith(">"); i++) body.push(lines[i].replace(/^>\s?/, ""));
      if (body.some((said) => said.trim())) blocks.push(<blockquote key={key} className="pl-[1.3em] text-ink-2"><Prose text={body.join("\n")} citing={citing} /></blockquote>);
    } else if (/^#{1,6}\s/.test(line)) {
      blocks.push(<h2 key={key} className="pt-3 text-[1.08em] leading-snug font-semibold tracking-[-0.015em]">{inline(line.replace(/^#+\s*/, ""))}</h2>);
      i++;
    } else if (/^\s*([-*]|\d+[.)])\s/.test(line)) {
      const items: string[] = [];
      const ordered = /^\s*\d/.test(line);
      for (; i < lines.length && (/^\s*([-*]|\d+[.)])\s/.test(lines[i]) || (/^\s{2,}\S/.test(lines[i]) && items.length)); i++) {
        if (/^\s*([-*]|\d+[.)])\s/.test(lines[i])) items.push(lines[i].replace(/^\s*([-*]|\d+[.)])\s+/, ""));
        else items[items.length - 1] += " " + lines[i].trim();
      }
      const List = ordered ? "ol" : "ul";
      blocks.push(<List key={key} className={cn("space-y-2 pl-[1.3em] marker:text-ink-3", ordered ? "list-decimal" : "list-disc")}>{items.map((item, n) => <li key={n}>{statements(item, citing)}</li>)}</List>);
    } else {
      const body = [line];
      for (i++; i < lines.length && lines[i].trim() && !/^(#{1,6}\s|```|>|\s*([-*]|\d+[.)])\s)/.test(lines[i]) && !row.test(lines[i]); i++) body.push(lines[i]);
      blocks.push(<p key={key}>{unwrap(body).map((part, n) => <Fragment key={n}>{n > 0 && <br />}{statements(part, citing)}</Fragment>)}</p>);
    }
  }
  return <div className={cn("space-y-[0.9em] break-words [text-wrap:pretty]", citing?.pointed && "pointing", className)}>{blocks}</div>;
}

const row = /^\s*\|.*\|\s*$/;
const cited = /\s*\[S\d+\](?:[\s,;，、；]*\[S\d+\])*/g;

/** Cuts a paragraph at its citations: each piece is what those sources back. */
function statements(text: string, citing?: Citing): ReactNode {
  if (!citing) return inline(text.replace(cited, ""));
  const out: ReactNode[] = [];
  let last = 0;
  for (const m of text.matchAll(cited)) {
    const ids = [...new Set(m[0].match(/S\d+/g)!)].filter(citing.name);
    let said = text.slice(last, m.index);
    last = m.index + m[0].length;
    // A full stop after the citation belongs to the sentence before it.
    const stop = /^[.。,，;；:：!！?？)）]+/.exec(text.slice(last))?.[0] ?? "";
    said += stop;
    last += stop.length;
    if (!ids.length) {
      out.push(<span key={out.length} className="unsaid">{inline(said)}</span>);
      continue;
    }
    const inks = [...new Set(ids.map(citing.ink))];
    const names = [...new Set(ids.map(citing.name))].join(t(", ", "、"));
    out.push(
      <span
        key={out.length}
        className="said"
        data-on={!!citing.pointed && ids.some((id) => citing.pointed!.includes(id))}
        onPointerEnter={(e) => e.pointerType === "mouse" && citing.point(ids)}
        onPointerLeave={() => citing.point(null)}
        onClick={(e) => !getSelection()?.toString() && citing.pick(ids, e.currentTarget)}
      >
        {inline(said)}
        <span className="whitespace-nowrap">{"\u2060\u00a0"}<button type="button" aria-label={t(`Sources: ${names}`, `来源：${names}`)} className="relative after:absolute after:-inset-1.5" onFocus={(e) => e.currentTarget.matches(":focus-visible") && citing.point(ids)} onBlur={() => citing.point(null)}><Marks inks={inks} /></button></span>
      </span>,
    );
  }
  if (last < text.length) out.push(<span key={out.length} className="unsaid">{inline(text.slice(last))}</span>);
  return out;
}

const pattern = /(`[^`]+`)|(\*\*[^*]+\*\*)|\[((?:\\.|[^\]\\])+)\]\((https?:\/\/(?:[^\s()]|\([^\s()]*\))+)\)|(https?:\/\/[^\s<>()\]]+[^\s<>()\].,;:!?])|(?<![\w*\\])([*_])(?=\S)([^*_\n]*[^*_\s\\])\6(?![\w*])/g;

function inline(text: string): ReactNode[] {
  const out: ReactNode[] = [];
  let last = 0;
  for (const m of text.matchAll(pattern)) {
    if (m.index > last) out.push(unescape(text.slice(last, m.index)));
    const key = out.length;
    if (m[1]) out.push(<code key={key} className="rounded-[6px] bg-panel px-1.5 py-px font-mono text-[0.86em]">{m[1].slice(1, -1)}</code>);
    else if (m[2]) out.push(<strong key={key} className="font-semibold">{inline(m[2].slice(2, -2))}</strong>);
    else if (m[6]) out.push(<em key={key}>{inline(m[7])}</em>);
    else {
      const href = safeLink(m[4] ?? m[5]);
      out.push(href ? <a key={key} href={href} target="_blank" rel="noreferrer noopener" className="quiet-link">{m[3] ? inline(m[3]) : m[5]}</a> : m[0]);
    }
    last = m.index + m[0].length;
  }
  if (last < text.length) out.push(unescape(text.slice(last)));
  return out;
}

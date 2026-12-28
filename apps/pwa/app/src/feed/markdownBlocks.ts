/** One block of a message's Markdown. Inline marks stay in the text. */
export type Block =
  | { kind: "heading"; level: number; text: string }
  | { kind: "para"; text: string }
  | { kind: "list"; items: Item[] }
  | { kind: "code"; lang: string; text: string }
  | { kind: "quote"; blocks: Block[] }
  | { kind: "table"; head: string[]; align: Align[]; rows: string[][] }
  | { kind: "rule" }
  | { kind: "image"; alt: string; src: string; text: string };

type Align = "left" | "center" | "right";

export interface Item {
  /** 0 for the list itself, 1 and up for a list inside an item. */
  level: number;
  /** "•" or the number with its dot. */
  marker: string;
  text: string;
  /** A task: done or not. Undefined for an ordinary item. */
  check?: boolean;
}

/** Words that are one row where there is room for them: a sentence, a heading, a list of one. */
export function isRow(all: Block[]): boolean {
  const [b, more] = all;
  if (!b || more) return false;
  if (b.kind === "list") return b.items.length === 1;
  return (b.kind === "para" || b.kind === "heading") && !b.text.includes("\n");
}

const isRule = (l: string) => /^(?:-\s*){3,}$|^(?:\*\s*){3,}$|^(?:_\s*){3,}$/.test(l);

function item(raw: string): Item | undefined {
  const m = /^(\s*)([-*+]|\d{1,3}[.)])\s+(.*)$/.exec(raw);
  if (!m) return undefined;
  const lead = m[1] ?? "";
  const indent = lead.length + 3 * (lead.split("\t").length - 1);
  const mark = m[2] ?? "";
  const task = /^\[([ xX])\]\s+(.*)$/.exec(m[3] ?? "");
  return {
    level: Math.min(Math.floor(indent / 2), 3),
    marker: /\d/.test(mark) ? `${mark.slice(0, -1)}.` : "•",
    text: task ? (task[2] ?? "") : (m[3] ?? ""),
    check: task ? task[1] !== " " : undefined,
  };
}

function cells(line: string): string[] {
  let l = line.trim();
  if (l.startsWith("|")) l = l.slice(1);
  if (l.endsWith("|") && !l.endsWith("\\|")) l = l.slice(0, -1);
  return l
    .replaceAll("\\|", "\u0001")
    .split("|")
    .map((c) => c.replaceAll("\u0001", "|").trim());
}

function aligns(line: string): Align[] | undefined {
  if (!line.includes("-")) return undefined;
  const out: Align[] = [];
  for (const c of cells(line)) {
    if (!/^:?-+:?$/.test(c)) return undefined;
    out.push(c.startsWith(":") && c.endsWith(":") ? "center" : c.endsWith(":") ? "right" : "left");
  }
  return out.length > 0 ? out : undefined;
}

const picture = /^!\[([^\]\n]*)\]\(([^)\s]+)(?:\s+"[^"\n]*")?\)$/;

/** The Markdown agents write in chat, line by line: not all of CommonMark. `images`: a line that is only a picture
 * is its own block, for a document whose pictures are its own files. */
export function blocks(text: string, images = false): Block[] {
  const lines = text.split("\n");
  const out: Block[] = [];
  let para: string[] = [];
  const flush = () => {
    if (para.length > 0) out.push({ kind: "para", text: para.join("\n") });
    para = [];
  };
  let i = 0;
  while (i < lines.length) {
    const raw = lines[i] ?? "";
    const l = raw.trim();
    const heading = /^(#{1,6})\s+(.*?)(?:\s+#+)?$/.exec(l);
    const under = lines[i + 1];
    const align = l.includes("|") && under !== undefined ? aligns(under) : undefined;
    const pic = images ? picture.exec(l) : null;
    if (l === "") {
      flush();
      i++;
    } else if (l.startsWith("```") || l.startsWith("~~~")) {
      flush();
      const mark = l.slice(0, 3);
      const body: string[] = [];
      i++;
      // To the closing fence, or to the end while the text is still arriving.
      while (i < lines.length && !(lines[i] ?? "").trim().startsWith(mark)) body.push(lines[i++] ?? "");
      i++;
      out.push({ kind: "code", lang: l.slice(3).trim(), text: body.join("\n") });
    } else if (heading) {
      flush();
      out.push({ kind: "heading", level: (heading[1] ?? "").length, text: heading[2] ?? "" });
      i++;
    } else if (pic) {
      flush();
      out.push({ kind: "image", alt: pic[1] ?? "", src: pic[2] ?? "", text: l });
      i++;
    } else if (isRule(l)) {
      flush();
      out.push({ kind: "rule" });
      i++;
    } else if (l.startsWith(">")) {
      flush();
      const body: string[] = [];
      while (i < lines.length && (lines[i] ?? "").trim().startsWith(">")) {
        body.push((lines[i++] ?? "").trim().replace(/^> ?/, ""));
      }
      out.push({ kind: "quote", blocks: blocks(body.join("\n"), images) });
    } else if (align && cells(l).length === align.length) {
      flush();
      const head = cells(l);
      const rows: string[][] = [];
      i += 2;
      while (i < lines.length && (lines[i] ?? "").trim() !== "" && (lines[i] ?? "").includes("|")) {
        const c = cells(lines[i++] ?? "");
        while (c.length < head.length) c.push("");
        rows.push(c.slice(0, head.length));
      }
      out.push({ kind: "table", head, align, rows });
    } else if (item(raw)) {
      flush();
      const items: Item[] = [];
      while (i < lines.length) {
        const r = lines[i] ?? "";
        const t = r.trim();
        const it = isRule(t) ? undefined : item(r);
        const last = items.at(-1);
        if (it) items.push(it);
        // A line indented under an item goes on with it.
        else if (t !== "" && /^(?: {2}|\t)/.test(r) && last) last.text = `${last.text} ${t}`;
        // One empty line between items does not end the list.
        else if (!(t === "" && item(lines[i + 1] ?? ""))) break;
        i++;
      }
      const base = Math.min(...items.map((x) => x.level));
      for (const x of items) x.level -= base;
      out.push({ kind: "list", items });
    } else {
      para.push(l);
      i++;
    }
  }
  flush();
  return out;
}

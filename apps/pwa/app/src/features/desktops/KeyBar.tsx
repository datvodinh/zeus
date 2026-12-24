import { cx } from "@app/ui";
import { type KeyboardEvent, type MouseEvent, useEffect, useRef, useState } from "react";
import type { Input } from "./control.ts";

const arrows = [
  ["←", "left"],
  ["↑", "up"],
  ["↓", "down"],
  ["→", "right"],
] as const;

const MOST = 64;
const letters = (words: string) => Array.from(new Intl.Segmenter().segment(words), (s) => s.segment);

export async function pasteFrom(send: (e: Input) => void) {
  const text = await navigator.clipboard.readText().catch(() => "");
  if (text) send({ action: "paste", text });
}

export interface Mods {
  held: Set<string>;
  locked: Set<string>;
}

export function KeyBar({
  mods,
  onMods,
  send,
}: {
  mods: Mods;
  onMods: (mods: Mods) => void;
  send: (e: Input) => void;
}) {
  const { held, locked } = mods;
  const [typed, setTyped] = useState("");
  const field = useRef<HTMLInputElement>(null);
  useEffect(() => field.current?.focus(), []);
  const key = (label: string, text: string) => (
    <button
      key={text}
      type="button"
      className="key"
      onClick={() => send({ action: "key", text })}
      data-testid={`key-${text}`}
    >
      {label}
    </button>
  );
  const mod = (name: string, label: string) => {
    const on = held.has(name) || locked.has(name);
    const without = (s: Set<string>) => new Set([...s].filter((m) => m !== name));
    const tap = () => {
      if (locked.has(name)) onMods({ held, locked: without(locked) });
      else if (held.has(name)) onMods({ held: without(held), locked });
      else onMods({ held: new Set([...held, name]), locked });
    };
    return (
      <button
        type="button"
        className={cx("key", on && "on", locked.has(name) && "stays")}
        aria-label={name}
        aria-pressed={on}
        onClick={tap}
        onDoubleClick={() => onMods({ held: without(held), locked: new Set([...locked, name]) })}
        data-testid={`key-${name}`}
      >
        {label}
      </button>
    );
  };
  const typing = (now: string) => {
    const was = letters(typed);
    const next = letters(now);
    let same = 0;
    while (same < was.length && was[same] === next[same]) same++;
    for (let i = same; i < was.length; i++) send({ action: "key", text: "backspace" });
    if (next.length > same) send({ action: "type", text: next.slice(same).join("") });
    setTyped(now.length > MOST ? "" : now);
  };
  const keepFocus = (e: MouseEvent) => {
    if (e.target !== field.current) e.preventDefault();
  };
  const keyDown = (e: KeyboardEvent) => {
    if (e.key === "Enter") {
      e.preventDefault();
      send({ action: "key", text: "enter" });
      setTyped("");
    } else if (e.key === "Backspace" && typed === "") send({ action: "key", text: "backspace" });
  };
  return (
    <div className="glass keybar" onMouseDown={keepFocus} data-testid="key-bar">
      <div className="run">
        {key("esc", "esc")}
        {key("tab", "tab")}
        {mod("ctrl", "ctrl")}
        {mod("option", "⌥")}
        {mod("cmd", "⌘")}
        {arrows.map(([label, text]) => key(label, text))}
        <button type="button" className="key" onClick={() => void pasteFrom(send)} data-testid="key-paste">
          Paste
        </button>
      </div>
      <input
        ref={field}
        className="typed"
        aria-label="Keys"
        value={typed}
        onChange={(e) => typing(e.target.value)}
        onKeyDown={keyDown}
        autoCapitalize="off"
        autoCorrect="off"
        spellCheck={false}
        data-testid="screen-keys"
      />
    </div>
  );
}

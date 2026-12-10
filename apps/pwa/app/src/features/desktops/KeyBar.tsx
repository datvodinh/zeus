import { type KeyboardEvent, type MouseEvent, useEffect, useRef, useState } from "react";
import type { Input } from "./control.ts";

const arrows = [
  ["←", "left"],
  ["↑", "up"],
  ["↓", "down"],
  ["→", "right"],
] as const;

/** Reads the clipboard and pastes it on the desktop; nothing when it is empty or the browser says no. */
export async function pasteFrom(send: (e: Input) => void) {
  const text = await navigator.clipboard.readText().catch(() => "");
  if (text) send({ action: "paste", text });
}

/** The keys a phone keyboard lacks: esc, tab, modifiers (a tap holds one for the next key, a double tap locks it),
 * arrows and Paste on the right. Typing goes to the desktop through a hidden field that keeps the keyboard up. */
export function KeyBar({
  held,
  locked,
  onMods,
  send,
}: {
  held: Set<string>;
  locked: Set<string>;
  onMods: (held: Set<string>, locked: Set<string>) => void;
  send: (e: Input) => void;
}) {
  const [typed, setTyped] = useState("");
  const field = useRef<HTMLInputElement>(null);
  useEffect(() => field.current?.focus(), []);
  const key = (label: string, text: string) => (
    <button
      key={text}
      type="button"
      className="kkey"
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
      if (locked.has(name)) onMods(held, without(locked));
      else if (held.has(name)) onMods(without(held), locked);
      else onMods(new Set([...held, name]), locked);
    };
    return (
      <button
        type="button"
        className={`kkey${on ? " on" : ""}${locked.has(name) ? " lk" : ""}`}
        aria-label={name}
        aria-pressed={on}
        onClick={tap}
        onDoubleClick={() => onMods(without(held), new Set([...locked, name]))}
        data-testid={`key-${name}`}
      >
        {label}
      </button>
    );
  };
  const typing = (now: string) => {
    if (now.length > typed.length && now.startsWith(typed))
      send({ action: "type", text: now.slice(typed.length) });
    else for (let i = now.length; i < typed.length; i++) send({ action: "key", text: "backspace" });
    setTyped(now.length > 64 ? "" : now);
  };
  // A tap on a key must not take the focus from the field, or the phone's keyboard goes down.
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
    <div className="kbar" onMouseDown={keepFocus} data-testid="key-bar">
      <div className="krow">
        {key("esc", "esc")}
        {key("tab", "tab")}
        {mod("ctrl", "ctrl")}
        {mod("option", "⌥")}
        {mod("cmd", "⌘")}
        {arrows.map(([label, text]) => key(label, text))}
      </div>
      <button type="button" className="kkey" onClick={() => void pasteFrom(send)} data-testid="key-paste">
        Paste
      </button>
      <input
        ref={field}
        className="ktype"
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

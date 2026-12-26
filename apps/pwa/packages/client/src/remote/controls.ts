// What a person does on a remote desktop they drive, as the RemoteInput messages its data channels carry.
import { RemoteInputSchema } from "@app/protocol";
import type { MessageInitShape } from "@bufbuild/protobuf";
import { isMeta, isModifier, usageOf } from "./keys.ts";

export type RemoteEvent = MessageInitShape<typeof RemoteInputSchema>;
export type RemoteButton = "left" | "right" | "middle" | "back" | "forward";

/** The most UTF-8 bytes one text message types. */
const MAX_TEXT = 1024;
/** Pixels a browser scrolls for one notch of a wheel, and what the wire calls a notch. */
const NOTCH_PX = 100;
const NOTCH = 120;

const edge = (v: number) => Math.round(Math.min(Math.max(v, 0), 1) * 65535);
const short = (v: number) => Math.min(Math.max(v, -32768), 32767);

/** Splits text so each part fits one message and no character is cut. */
export function textParts(text: string): string[] {
  const size = new TextEncoder();
  const parts: string[] = [];
  let part = "";
  let bytes = 0;
  for (const ch of text) {
    const n = size.encode(ch).length;
    if (bytes + n > MAX_TEXT) {
      parts.push(part);
      part = "";
      bytes = 0;
    }
    part += ch;
    bytes += n;
  }
  if (part) parts.push(part);
  return parts;
}

export class RemoteControls {
  private keys = new Set<number>();
  private buttons = new Set<RemoteButton>();
  private restX = 0;
  private restY = 0;

  private at: RemoteEvent | null = null;

  constructor(private put: (e: RemoteEvent, sure?: boolean) => void) {}

  /** The pointer over the screen, each a fraction from 0 to 1. */
  move(x: number, y: number): void {
    this.at = { op: "move", x: edge(x), y: edge(y) };
    this.put(this.at);
  }

  press(button: RemoteButton): void {
    this.buttons.add(button);
    this.place();
    this.put({ op: "button_down", button });
  }

  lift(button: RemoteButton): void {
    if (!this.buttons.delete(button)) return;
    this.place();
    this.put({ op: "button_up", button });
  }

  /** Moves can be lost on the way: where a button goes down or up is sent again so that it arrives, and first. */
  private place(): void {
    if (this.at) this.put(this.at, true);
  }

  /** A key by its KeyboardEvent.code; a held key's repeats are sent, since the computer makes none of its own.
   * False when no such key can be sent. */
  keyDown(code: string): boolean {
    const key = usageOf(code);
    if (key === undefined) return false;
    this.keys.add(key);
    this.put({ op: "key_down", key });
    return true;
  }

  keyUp(code: string): void {
    const key = usageOf(code);
    if (key === undefined) return;
    this.up(key);
    // A Mac's browser says nothing of a key let go while Command is held, so Command takes them with it.
    if (isMeta(key)) for (const k of this.keys) if (!isModifier(k)) this.up(k);
  }

  private up(key: number) {
    if (this.keys.delete(key)) this.put({ op: "key_up", key });
  }

  /** A wheel's travel in the browser's pixels, right and down above zero; what is less than one step is kept. */
  wheel(dx: number, dy: number): void {
    this.restX += (dx * NOTCH) / NOTCH_PX;
    this.restY -= (dy * NOTCH) / NOTCH_PX;
    const x = Math.trunc(this.restX);
    const y = Math.trunc(this.restY);
    if (!x && !y) return;
    this.restX -= x;
    this.restY -= y;
    this.put({ op: "wheel", dx: short(x), dy: short(y) });
  }

  text(text: string): void {
    for (const part of textParts(text)) this.put({ op: "text", text: part });
  }

  /** Lets go of every key and button still held. */
  release(): void {
    if (!this.keys.size && !this.buttons.size) return;
    this.keys.clear();
    this.buttons.clear();
    this.put({ op: "release_all" });
  }
}

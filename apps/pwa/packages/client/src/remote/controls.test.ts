import { expect, test } from "vitest";
import { RemoteControls, type RemoteEvent, textParts } from "./controls.ts";

function controls() {
  const sent: RemoteEvent[] = [];
  return { c: new RemoteControls((e) => sent.push(e)), sent };
}

test("a held key repeats, an unknown one is not sent, and Command lets go of the keys a Mac forgets", () => {
  const { c, sent } = controls();
  c.keyDown("MetaLeft");
  c.keyDown("ShiftLeft");
  c.keyDown("KeyC");
  c.keyDown("KeyC");
  expect(c.keyDown("MediaPlayPause")).toBe(false);
  c.keyUp("MetaLeft");
  c.keyUp("KeyC");
  expect(sent).toEqual([
    { op: "key_down", key: 0xe3 },
    { op: "key_down", key: 0xe1 },
    { op: "key_down", key: 6 },
    { op: "key_down", key: 6 },
    { op: "key_up", key: 0xe3 },
    { op: "key_up", key: 6 },
  ]);
  c.release();
  c.release();
  expect(sent.slice(6)).toEqual([{ op: "release_all" }]);
});

test("a wheel's small steps add up: down is below zero on the wire", () => {
  const { c, sent } = controls();
  for (let i = 0; i < 4; i++) c.wheel(0, 1.25);
  c.wheel(100, 0);
  const sum = (k: "dx" | "dy") => sent.reduce((n, e) => n + (e[k] ?? 0), 0);
  expect([sum("dx"), sum("dy")]).toEqual([120, -6]);
});

test.each(["", "short", "a".repeat(1025), "é😀".repeat(700)])(
  "text is sent whole in parts that fit",
  (text) => {
    const parts = textParts(text);
    expect(parts.join("")).toBe(text);
    for (const p of parts) expect(new TextEncoder().encode(p).length).toBeLessThanOrEqual(1024);
  },
);

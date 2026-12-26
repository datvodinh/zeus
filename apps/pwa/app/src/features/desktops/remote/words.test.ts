import { MachineSchema } from "@app/protocol";
import { create } from "@bufbuild/protobuf";
import { expect, test } from "vitest";
import { cannot } from "./words.ts";

test.each([
  ["macos", "Allow it on studio", "System Settings"],
  ["windows", "Waiting for studio’s screen", "Sign in on the computer"],
])("before its first picture, a %s computer says what it waits for", (os, title, text) => {
  const m = create(MachineSchema, {
    name: "studio",
    os,
    online: true,
    screen: { remote: { state: "allow" } },
  });
  const said = cannot(m, "ports", "");
  expect(said.title).toBe(title);
  expect(said.text).toContain(text);
});

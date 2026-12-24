import { type FileEntry, FileEntrySchema } from "@app/protocol";
import { create, type MessageInitShape } from "@bufbuild/protobuf";
import { vi } from "vitest";
import type { FakeClient } from "./fakeClient.ts";

type Over = MessageInitShape<typeof FileEntrySchema>;

const nameOf = (path: string) => path.slice(path.lastIndexOf("/") + 1);

export const file = (path: string, over: Over = {}): FileEntry =>
  create(FileEntrySchema, {
    path,
    name: nameOf(path),
    kind: "file",
    size: 2048n,
    version: 1,
    mime: path.endsWith(".md") ? "text/markdown" : "",
    by: { kind: "coordinator" },
    ...over,
  } as Over);

export const dir = (path: string, childCount = 1, over: Over = {}): FileEntry =>
  create(FileEntrySchema, { path, name: nameOf(path), kind: "dir", childCount, ...over });

export interface Asked {
  prefix?: string;
  recursive?: boolean;
}

export const lists = (c: FakeClient, files: (asked: Asked) => FileEntry[]) =>
  c.on("filesList", (asked: Asked) => ({ case: "files", value: { files: files(asked) } }));

export function rawFiles() {
  const bodies = new Map<string, { body: string; type: string }>();
  const fetched: string[] = [];
  vi.stubGlobal(
    "fetch",
    vi.fn((url: string) => {
      fetched.push(url);
      const b = bodies.get(new URL(url, "http://x").searchParams.get("path") ?? "");
      if (!b) return Promise.resolve(new Response("no", { status: 404 }));
      return Promise.resolve(new Response(b.body, { headers: { "Content-Type": b.type } }));
    }),
  );
  URL.createObjectURL = vi.fn(() => "blob:local");
  URL.revokeObjectURL = vi.fn();
  return { bodies, fetched };
}

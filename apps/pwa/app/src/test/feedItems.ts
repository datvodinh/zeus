// Builders for the items of a chat or thread feed, as client-core hands them over.
import type { Item, OutputVm } from "@app/client";

type Of<T extends Item["type"]> = Extract<Item, { type: T }>;
let seq = 0;
const base = () => ({ id: `i${++seq}`, tsMs: 0 });

export const messageItem = (over: Partial<Of<"message">> = {}): Of<"message"> => ({
  ...base(),
  type: "message",
  author: "coordinator",
  authorName: "",
  text: "",
  threadRefs: [],
  approvalRefs: [],
  outputs: [],
  files: [],
  artifacts: [],
  thread: "",
  threadTitle: "",
  ...over,
});

export const youItem = (over: Partial<Of<"you">> = {}): Of<"you"> => ({
  ...base(),
  type: "you",
  text: "",
  authorName: "",
  author: "human",
  quote: { path: "", startLine: 0, endLine: 0, side: "new" },
  ...over,
});

export const agentItem = (text: string, over: Partial<Of<"agent">> = {}): Of<"agent"> => ({
  ...base(),
  type: "agent",
  text,
  ...over,
});

export const toolItem = (over: Partial<Of<"tool">> = {}): Of<"tool"> => ({
  ...base(),
  type: "tool",
  status: "completed",
  category: "",
  title: "",
  native: "Read",
  input: "",
  output: "",
  exitCode: 0,
  content: [],
  ...over,
});

export const relayItem = (over: Partial<Of<"relay">> = {}): Of<"relay"> => ({
  ...base(),
  type: "relay",
  thread: "",
  threadTitle: "",
  text: "",
  ...over,
});

export const outputVm = (over: Partial<OutputVm> = {}): OutputVm => ({
  id: "o1",
  kind: "file",
  name: "report.pdf",
  url: "https://example.com/report.pdf",
  blob: "",
  ...over,
});

/** Any other item kind: the type and its own fields. */
export function item<T extends Item["type"]>(type: T, fields: Omit<Of<T>, "id" | "tsMs" | "type">): Of<T> {
  return { ...base(), type, ...fields } as unknown as Of<T>;
}

export const startedItem = (over: Partial<Of<"started">> = {}): Of<"started"> => ({
  ...base(),
  type: "started",
  by: "coordinator",
  title: "Started from the project chat",
  from: [],
  briefLabel: "Coordinator's brief",
  brief: "",
  ...over,
});

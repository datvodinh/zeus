import type { Mood } from "./moods.ts";

export type Work = "think" | "read" | "search" | "run" | "write" | "screen" | "tool" | "send" | "wait";

export const work: Record<Work, { mood: Mood; item: string; words: string }> = {
  think: { mood: "think", item: "", words: "Thinking" },
  read: { mood: "read", item: "books", words: "Reading" },
  search: { mood: "search", item: "magnifier", words: "Searching" },
  run: { mood: "work", item: "laptop", words: "Running" },
  write: { mood: "write", item: "pencil", words: "Writing" },
  screen: { mood: "screen", item: "gamepad", words: "Using an app" },
  tool: { mood: "work", item: "wrench", words: "Using a tool" },
  send: { mood: "ship", item: "", words: "Sending" },
  wait: { mood: "queue", item: "mug", words: "Waiting" },
};

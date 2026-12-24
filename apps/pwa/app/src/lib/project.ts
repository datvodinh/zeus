import type { Project } from "@app/protocol";
import { preview } from "../components/search/preview.ts";

export const asks = (p: Project) => p.openQuestions > 0 || p.needsYou > 0;

export function moodOf(p: Project): "ask" | "work" | undefined {
  if (asks(p)) return "ask";
  return p.activeThreads > 0 ? "work" : undefined;
}

export const lastAt = (p: Project) => Number(p.lastMessage?.atMs ?? 0) || Number(p.createdMs);

export function lastWords(p: Project): string {
  const m = p.lastMessage;
  const words = preview(m?.text ?? "");
  if (!m || !words) return p.repository;
  if (m.from === "user") return `You: ${words}`;
  return m.from === "thread" && m.threadTitle ? `${m.threadTitle}: ${words}` : words;
}

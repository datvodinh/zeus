/** What you typed in each chat's and thread's box, kept while you move around the app. */
const drafts = new Map<string, string>();

export function draftOf(stream: string): string {
  return drafts.get(stream) ?? "";
}

export function keepDraft(stream: string, text: string) {
  if (text) drafts.set(stream, text);
  else drafts.delete(stream);
}

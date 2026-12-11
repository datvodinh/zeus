// Stands in for ./core.ts (the wasm core) under Vitest: records what the client folds and answers as the test says.
interface State {
  /** What ingest returns: the stream an event changed, or null for a duplicate. */
  ingest: (json: string) => string | null;
  cursors: { stream: string; sinceSeq: string }[];
  ingested: string[];
  loaded: string[];
  loads: number;
  /** Each `thread.steps` page folded, by thread, and where the next one starts. */
  pages: { thread: string; page: string }[];
  after: number;
}

export const core: State = {
  ingest: () => null,
  cursors: [],
  ingested: [],
  loaded: [],
  loads: 0,
  pages: [],
  after: 0,
};

export function resetCore(): void {
  core.ingest = (json) => (JSON.parse(json) as { stream?: string }).stream ?? null;
  core.cursors = [];
  core.ingested = [];
  core.loaded = [];
  core.loads = 0;
  core.pages = [];
  core.after = 0;
}

export class Core {
  ingest(json: string): string | null {
    core.ingested.push(json);
    return core.ingest(json);
  }
  markLoaded(stream: string): void {
    core.loaded.push(stream);
  }
  cursors(): { stream: string; sinceSeq: string }[] {
    return core.cursors;
  }
  steps(thread: string): { thread: string; after: number } {
    return { thread, after: core.after };
  }
  addSteps(thread: string, page: string): void {
    core.pages.push({ thread, page });
  }
  removedProjects(): string[] {
    return [];
  }
}

export function loadCore(): Promise<unknown> {
  core.loads++;
  return Promise.resolve();
}

// The browser build of client-core (apps/shared/wasm, written to ../wasm by `cargo xtask wasm`).
import init, { Core as WasmCore } from "../wasm/core.js";
import type {
  ArtifactVm,
  ChatView,
  FleetView,
  InboxView,
  PullVm,
  StepsView,
  ThreadView,
  ThreadVm,
} from "./types.ts";

let ready: Promise<unknown> | null = null;

/** Loads the wasm module once. */
export function loadCore(): Promise<unknown> {
  ready ??= init();
  return ready;
}

/** Typed wrapper over the wasm Core: events in, views out. */
export class Core {
  private c = new WasmCore();

  /** Folds one stream event (protojson text). Returns the stream it changed, or null for a duplicate. */
  ingest(json: string): string | null {
    return this.c.ingest(json) ?? null;
  }
  markLoaded(stream: string): void {
    this.c.markLoaded(stream);
  }
  dropStream(stream: string): void {
    this.c.dropStream(stream);
  }
  cursors(): { stream: string; sinceSeq: string }[] {
    return JSON.parse(this.c.cursors());
  }
  chat(project: string): ChatView {
    return JSON.parse(this.c.chat(project));
  }
  thread(id: string): ThreadView {
    return JSON.parse(this.c.thread(id));
  }
  /** A thread's steps: what `thread.steps` paged, with the live steps of its stream. */
  steps(thread: string): StepsView {
    return JSON.parse(this.c.steps(thread));
  }
  /** Folds one `thread.steps` page (the `Steps` result as protojson text). */
  addSteps(thread: string, page: string): void {
    this.c.addSteps(thread, page);
  }
  threads(project: string): ThreadVm[] {
    return JSON.parse(this.c.threads(project));
  }
  pulls(project: string): PullVm[] {
    return JSON.parse(this.c.pulls(project));
  }
  /** The project's artifacts, newest first. */
  artifacts(project: string): ArtifactVm[] {
    return JSON.parse(this.c.artifacts(project));
  }
  /** One artifact's newest record, or null when this client does not have it. */
  artifact(project: string, name: string): ArtifactVm | null {
    return JSON.parse(this.c.artifact(project, name));
  }
  inbox(): InboxView {
    return JSON.parse(this.c.inbox());
  }
  fleet(): FleetView {
    return JSON.parse(this.c.fleet());
  }
  /** The projects deleted so far (project.removed), oldest first. */
  removedProjects(): string[] {
    return JSON.parse(this.c.removedProjects());
  }
}

// The browser build of client-core (apps/shared/wasm, written to ../wasm by `cargo xtask wasm`).
import init, { Core as WasmCore, artifactBody as wasmBody } from "../wasm/core.js";
import type { ArtifactBodyVm, ArtifactCommentsVm } from "./kinds.ts";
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

/** Typed wrapper over the wasm Core: events in, views out. A view is folded from its whole stream, and a page draws far
 * more often than the stream changes, so each view is kept until the core takes something new. */
export class Core {
  private c = new WasmCore();
  private views = new Map<string, unknown>();

  private view(name: string, build: () => string): unknown {
    if (!this.views.has(name)) this.views.set(name, JSON.parse(build()));
    return this.views.get(name);
  }

  /** Folds one stream event (protojson text). Returns the stream it changed, or null for a duplicate. */
  ingest(json: string): string | null {
    this.views.clear();
    return this.c.ingest(json) ?? null;
  }
  markLoaded(stream: string): void {
    this.views.clear();
    this.c.markLoaded(stream);
  }
  dropStream(stream: string): void {
    this.views.clear();
    this.c.dropStream(stream);
  }
  cursors(): { stream: string; sinceSeq: string }[] {
    return JSON.parse(this.c.cursors());
  }
  chat(project: string): ChatView {
    return this.view(`chat:${project}`, () => this.c.chat(project)) as ChatView;
  }
  thread(id: string): ThreadView {
    return this.view(`thread:${id}`, () => this.c.thread(id)) as ThreadView;
  }
  /** A thread's steps: what `thread.steps` paged, with the live steps of its stream. */
  steps(thread: string): StepsView {
    return this.view(`steps:${thread}`, () => this.c.steps(thread)) as StepsView;
  }
  /** Folds one `thread.steps` page (the `Steps` result as protojson text). */
  addSteps(thread: string, page: string): void {
    this.views.clear();
    this.c.addSteps(thread, page);
  }
  threads(project: string): ThreadVm[] {
    return this.view(`threads:${project}`, () => this.c.threads(project)) as ThreadVm[];
  }
  pulls(project: string): PullVm[] {
    return this.view(`pulls:${project}`, () => this.c.pulls(project)) as PullVm[];
  }
  /** The project's artifacts, newest first. */
  artifacts(project: string): ArtifactVm[] {
    return this.view(`artifacts:${project}`, () => this.c.artifacts(project)) as ArtifactVm[];
  }
  /** One artifact's newest record, or null when this client does not have it. */
  artifact(project: string, name: string): ArtifactVm | null {
    return JSON.parse(this.c.artifact(project, name));
  }
  /** What an app draws for a version's entry, read here so every app draws the same. */
  artifactBody(kind: string, entry: string, text: string): ArtifactBodyVm {
    return JSON.parse(wasmBody(kind, entry, text));
  }
  /** An artifact's comments and pins; `present` names the anchors of the version on screen. */
  artifactComments(project: string, name: string, present: string[]): ArtifactCommentsVm {
    return JSON.parse(this.c.artifactComments(project, name, JSON.stringify(present)));
  }
  inbox(): InboxView {
    return this.view("inbox", () => this.c.inbox()) as InboxView;
  }
  fleet(): FleetView {
    return this.view("fleet", () => this.c.fleet()) as FleetView;
  }
  /** The projects deleted so far (project.removed), oldest first. */
  removedProjects(): string[] {
    return JSON.parse(this.c.removedProjects());
  }
}

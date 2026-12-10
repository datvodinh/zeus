// Files on their way into a chat message (the Apple apps' Attachments): uploaded the moment you add them, or files
// already in the project (Project Files, Ask in Chat). The composer shows the project's tray; Send takes the tray.
import { useSyncExternalStore } from "react";

export type UpState = "uploading" | "ready" | "failed";

export interface UpItem {
  id: string;
  project: string;
  name: string;
  size: number;
  mime: string;
  /** The file's path in the project: once the upload is done, or from the start for a project file. */
  path: string;
  uploadId: string;
  state: UpState;
  progress: number;
  error: string;
  /** A local picture of an image, for the tray. */
  preview: string;
}

/** A message waiting for its uploads: shown as Sending in the chat. */
export interface Pending {
  id: string;
  project: string;
  text: string;
  files: string[];
}

export interface Uploaded {
  upload_id: string;
  path: string;
  size: number;
  mime: string;
}

/** Sends one file to `POST /v1/files/{project}/upload`; rejects with the broker's words. */
export type Transport = (
  project: string,
  body: Blob,
  name: string,
  mime: string,
  progress: (p: number) => void,
) => Promise<Uploaded>;

export const maxBytes = 25 * 1024 * 1024;
export const tooBig = "Files are up to 25 MB";

let seq = 0;
const newId = (p: string) => `${p}-${Date.now().toString(36)}-${++seq}`;

export class Uploads {
  items: UpItem[] = [];
  pending: Pending[] = [];
  private held = new Set<string>();
  private bodies = new Map<string, File>();
  private listeners = new Set<() => void>();
  private waiters = new Set<() => void>();

  constructor(private transport: Transport) {}

  subscribe = (f: () => void) => {
    this.listeners.add(f);
    return () => {
      this.listeners.delete(f);
    };
  };

  private tell() {
    for (const f of this.listeners) f();
    for (const f of this.waiters) f();
  }

  private set(id: string, f: (it: UpItem) => UpItem) {
    this.items = this.items.map((it) => (it.id === id ? f(it) : it));
    this.tell();
  }

  /** What the project's composer shows over the text. */
  tray(project: string): UpItem[] {
    return this.items.filter((it) => it.project === project && !this.held.has(it.id));
  }

  of(ids: string[]): UpItem[] {
    return ids.flatMap((id) => this.items.filter((it) => it.id === id));
  }

  /** Starts uploading a file into the project; returns why it was refused (over 25 MB), or "". */
  upload(project: string, file: File): string {
    if (file.size > maxBytes) return tooBig;
    const id = newId("a");
    const mime = file.type || "application/octet-stream";
    const preview = mime.startsWith("image/") ? URL.createObjectURL(file) : "";
    this.items = [
      ...this.items,
      {
        id,
        project,
        name: file.name,
        size: file.size,
        mime,
        path: "",
        uploadId: "",
        state: "uploading",
        progress: 0,
        error: "",
        preview,
      },
    ];
    this.bodies.set(id, file);
    this.start(id);
    return "";
  }

  /** Adds a file already in the project, once per file. */
  reference(project: string, path: string, size: number, mime: string) {
    if (this.tray(project).some((it) => it.path === path)) return;
    this.items = [
      ...this.items,
      {
        id: newId("a"),
        project,
        name: path.split("/").at(-1) ?? path,
        size,
        mime,
        path,
        uploadId: "",
        state: "ready",
        progress: 1,
        error: "",
        preview: "",
      },
    ];
    this.tell();
  }

  retry(id: string) {
    if (this.items.find((it) => it.id === id)?.state === "failed") this.start(id);
  }

  remove(id: string) {
    const it = this.items.find((x) => x.id === id);
    if (it?.preview) URL.revokeObjectURL(it.preview);
    this.bodies.delete(id);
    this.held.delete(id);
    this.items = this.items.filter((x) => x.id !== id);
    this.tell();
  }

  /** Moves the project's tray into a message. */
  take(project: string): string[] {
    const ids = this.tray(project).map((it) => it.id);
    for (const id of ids) this.held.add(id);
    this.items = [...this.items];
    this.tell();
    return ids;
  }

  /** The message went: its files leave. */
  release(ids: string[]) {
    for (const id of ids) this.remove(id);
  }

  /** The message did not go: its files go back to the tray. */
  giveBack(ids: string[]) {
    for (const id of ids) this.held.delete(id);
    this.items = [...this.items];
    this.tell();
  }

  /** Waits until none of these is uploading; "" when all are ready, else the first failure's words. */
  settled(ids: string[]): Promise<string> {
    return new Promise((done) => {
      const check = () => {
        const its = this.of(ids);
        if (its.some((it) => it.state === "uploading")) return;
        this.waiters.delete(check);
        const bad = its.find((it) => it.state === "failed");
        done(bad ? bad.error || "Upload failed" : its.length < ids.length ? "Upload failed" : "");
      };
      this.waiters.add(check);
      check();
    });
  }

  addPending(project: string, text: string, files: string[]): Pending {
    const p = { id: newId("m"), project, text, files };
    this.pending = [...this.pending, p];
    this.tell();
    return p;
  }

  dropPending(id: string) {
    this.pending = this.pending.filter((p) => p.id !== id);
    this.tell();
  }

  /** Puts a file straight into the project's uploads/ (the Overview's Add File), without the tray. */
  async put(project: string, file: File): Promise<Uploaded> {
    if (file.size > maxBytes) throw new Error(tooBig);
    return this.transport(project, file, file.name, file.type || "application/octet-stream", () => {});
  }

  private start(id: string) {
    const body = this.bodies.get(id);
    const it = this.items.find((x) => x.id === id);
    if (!body || !it) return;
    this.set(id, (x) => ({ ...x, state: "uploading", progress: 0, error: "" }));
    this.transport(it.project, body, it.name, it.mime, (p) => {
      this.set(id, (x) => (x.state === "uploading" ? { ...x, progress: p } : x));
    }).then(
      (out) => {
        this.bodies.delete(id);
        this.set(id, (x) => ({ ...x, path: out.path, uploadId: out.upload_id, state: "ready", progress: 1 }));
      },
      (e: Error) => this.set(id, (x) => ({ ...x, state: "failed", error: e.message || "Upload failed" })),
    );
  }
}

/** The browser's upload, with progress. */
export const xhrTransport: Transport = (project, body, name, mime, progress) =>
  new Promise((ok, fail) => {
    const x = new XMLHttpRequest();
    x.open("POST", `/v1/files/${encodeURIComponent(project)}/upload?name=${encodeURIComponent(name)}`);
    x.setRequestHeader("Content-Type", mime);
    x.upload.addEventListener("progress", (e) => {
      if (e.lengthComputable && e.total > 0) progress(e.loaded / e.total);
    });
    x.addEventListener("load", () => {
      if (x.status === 200) ok(JSON.parse(x.responseText) as Uploaded);
      else fail(new Error(x.status === 413 ? tooBig : x.responseText.trim() || "Upload failed"));
    });
    x.addEventListener("error", () => fail(new Error("Upload failed")));
    x.send(body);
  });

export const uploads = new Uploads(xhrTransport);

/** The project's tray and its messages waiting to send, live. */
export function useUploads(project: string, u: Uploads = uploads): { tray: UpItem[]; pending: Pending[] } {
  const items = useSyncExternalStore(u.subscribe, () => u.items);
  const pending = useSyncExternalStore(u.subscribe, () => u.pending);
  return {
    tray: items.filter((it) => it.project === project && u.tray(project).includes(it)),
    pending: pending.filter((p) => p.project === project),
  };
}

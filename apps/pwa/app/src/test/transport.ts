// Uploads a test finishes by hand: each call waits until `ok` or `fail`.
import type { Transport, Uploaded } from "../components/upload/uploads.ts";

interface Call {
  project: string;
  name: string;
  mime: string;
  progress: (p: number) => void;
  ok: (u?: Partial<Uploaded>) => void;
  fail: (why: string) => void;
}

export function manual() {
  const calls: Call[] = [];
  const t: Transport = (project, _body, name, mime, progress) =>
    new Promise((ok, fail) => {
      calls.push({
        project,
        name,
        mime,
        progress,
        ok: (u) => ok({ upload_id: `up-${name}`, path: `uploads/d/${name}`, size: 1, mime, ...u }),
        fail: (why) => fail(new Error(why)),
      });
    });
  return { t, calls };
}

export const textFile = (name: string, type = "text/plain", bytes = 4) =>
  new File([new Uint8Array(bytes)], name, { type });

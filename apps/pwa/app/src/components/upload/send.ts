import type { Uploads } from "./uploads.ts";

export interface Attachment {
  ref: { case: "uploadId"; value: string } | { case: "path"; value: string };
}

export function refs(u: Uploads, ids: string[]): Attachment[] {
  return u
    .of(ids)
    .map(
      (it): Attachment =>
        it.uploadId
          ? { ref: { case: "uploadId", value: it.uploadId } }
          : { ref: { case: "path", value: it.path } },
    );
}

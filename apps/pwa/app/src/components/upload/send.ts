import type { Uploads } from "./uploads.ts";

/** One file on a message, as `chat.send` takes it. */
export interface Attachment {
  ref: { case: "uploadId"; value: string } | { case: "path"; value: string };
}

/** What a message carries: an upload by its id, a project file by its path. */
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

// While a file still uploads the message waits as Sending and the box empties; a failure then gives the files and
// words back (`back`). A file that already failed refuses at once, so the composer keeps the words.
export async function sendWithFiles(
  u: Uploads,
  project: string,
  text: string,
  post: (attachments: Attachment[]) => Promise<void>,
  back: (text: string, why: string) => void,
): Promise<void> {
  const failed = u.tray(project).find((it) => it.state === "failed");
  if (failed) throw new Error(failed.error || "Upload failed");
  const ids = u.take(project);
  if (!ids.length) return post([]);
  const go = async () => {
    try {
      await post(refs(u, ids));
      u.release(ids);
    } catch (e) {
      u.giveBack(ids);
      throw e;
    }
  };
  if (!u.of(ids).some((it) => it.state !== "ready")) return go();
  const p = u.addPending(project, text, ids);
  void u.settled(ids).then(async (why) => {
    if (why) {
      u.dropPending(p.id);
      u.giveBack(ids);
      back(text, why);
      return;
    }
    try {
      await go();
    } catch (e) {
      back(text, (e as Error).message);
    } finally {
      u.dropPending(p.id);
    }
  });
}

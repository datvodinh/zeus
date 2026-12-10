import { beforeEach, expect, test, vi } from "vitest";
import { refs, sendWithFiles } from "./send.ts";
import { maxBytes, type Transport, tooBig, type Uploaded, Uploads } from "./uploads.ts";

/** A transport the test finishes by hand: each call waits until `ok` or `fail`. */
function manual() {
  const calls: {
    project: string;
    name: string;
    mime: string;
    progress: (p: number) => void;
    ok: (u: Partial<Uploaded>) => void;
    fail: (why: string) => void;
  }[] = [];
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

beforeEach(() => {
  URL.createObjectURL = vi.fn(() => "blob:preview");
  URL.revokeObjectURL = vi.fn();
});

const file = (name: string, type = "text/plain", bytes = 4) =>
  new File([new Uint8Array(bytes)], name, { type });
const tick = () => new Promise((r) => setTimeout(r, 0));

test("a file uploads the moment it is added, with its progress, then is ready with its path", async () => {
  const { t, calls } = manual();
  const u = new Uploads(t);
  expect(u.upload("p1", file("notes.txt"))).toBe("");
  expect(calls.map((c) => [c.project, c.name, c.mime])).toEqual([["p1", "notes.txt", "text/plain"]]);
  expect(u.tray("p1")[0]?.state).toBe("uploading");
  calls[0]?.progress(0.5);
  expect(u.tray("p1")[0]?.progress).toBe(0.5);
  calls[0]?.ok({});
  await tick();
  expect(u.tray("p1")[0]).toMatchObject({
    state: "ready",
    path: "uploads/d/notes.txt",
    uploadId: "up-notes.txt",
  });
  expect(u.tray("p2")).toEqual([]);
});

test("over 25 MB is refused before anything is sent", () => {
  const { t, calls } = manual();
  const u = new Uploads(t);
  const big = file("big.bin");
  Object.defineProperty(big, "size", { value: maxBytes + 1 });
  expect(u.upload("p1", big)).toBe(tooBig);
  expect(calls).toEqual([]);
  expect(u.tray("p1")).toEqual([]);
});

test("a refused upload shows the broker's words and retries from its ×", async () => {
  const { t, calls } = manual();
  const u = new Uploads(t);
  u.upload("p1", file("a.txt"));
  calls[0]?.fail("no such project");
  await tick();
  const it = u.tray("p1")[0];
  expect(it).toMatchObject({ state: "failed", error: "no such project" });
  u.retry(it?.id ?? "");
  expect(calls).toHaveLength(2);
  expect(u.tray("p1")[0]?.state).toBe("uploading");
});

test("a project file goes in once, ready, by its path", () => {
  const u = new Uploads(manual().t);
  u.reference("p1", "outputs/plan.md", 10, "text/markdown");
  u.reference("p1", "outputs/plan.md", 10, "text/markdown");
  expect(u.tray("p1")).toHaveLength(1);
  expect(
    refs(
      u,
      u.tray("p1").map((x) => x.id),
    ),
  ).toEqual([{ ref: { case: "path", value: "outputs/plan.md" } }]);
});

test("Send with everything ready goes at once with the attachments and empties the tray", async () => {
  const { t, calls } = manual();
  const u = new Uploads(t);
  u.upload("p1", file("a.txt"));
  calls[0]?.ok({});
  await tick();
  u.reference("p1", "outputs/plan.md", 10, "text/markdown");
  const post = vi.fn(async () => {});
  await sendWithFiles(u, "p1", "look", post, () => {});
  expect(post).toHaveBeenCalledWith([
    { ref: { case: "uploadId", value: "up-a.txt" } },
    { ref: { case: "path", value: "outputs/plan.md" } },
  ]);
  expect(u.items).toEqual([]);
});

test("Send while a file uploads waits as Sending, then goes when it is done", async () => {
  const { t, calls } = manual();
  const u = new Uploads(t);
  u.upload("p1", file("shot.png", "image/png"));
  const post = vi.fn(async () => {});
  await sendWithFiles(u, "p1", "see", post, () => {});
  expect(post).not.toHaveBeenCalled();
  expect(u.pending.map((p) => p.text)).toEqual(["see"]);
  expect(u.tray("p1")).toEqual([]);
  calls[0]?.ok({});
  await vi.waitFor(() =>
    expect(post).toHaveBeenCalledWith([{ ref: { case: "uploadId", value: "up-shot.png" } }]),
  );
  await vi.waitFor(() => expect(u.pending).toEqual([]));
  expect(u.items).toEqual([]);
});

test("refused: an upload the broker refuses sends nothing, gives the words back and keeps the file to retry", async () => {
  const { t, calls } = manual();
  const u = new Uploads(t);
  u.upload("p1", file("a.txt"));
  const post = vi.fn(async () => {});
  const back = vi.fn();
  await sendWithFiles(u, "p1", "here", post, back);
  calls[0]?.fail("Files are up to 25 MB");
  await vi.waitFor(() => expect(back).toHaveBeenCalledWith("here", "Files are up to 25 MB"));
  expect(post).not.toHaveBeenCalled();
  expect(u.pending).toEqual([]);
  expect(u.tray("p1")[0]?.state).toBe("failed");
});

test("refused: with a failed upload in the tray Send refuses at once with its words and sends nothing", async () => {
  const { t, calls } = manual();
  const u = new Uploads(t);
  u.upload("p1", file("a.txt"));
  calls[0]?.fail("Files are up to 25 MB");
  await tick();
  const post = vi.fn(() => Promise.resolve());
  await expect(sendWithFiles(u, "p1", "x", post, () => {})).rejects.toThrow("Files are up to 25 MB");
  expect(post).not.toHaveBeenCalled();
  expect(u.pending).toEqual([]);
  expect(u.tray("p1")).toHaveLength(1);
});

test("a refused send keeps the files in the tray", async () => {
  const u = new Uploads(manual().t);
  u.reference("p1", "a.md", 1, "text/markdown");
  await expect(
    sendWithFiles(
      u,
      "p1",
      "x",
      () => Promise.reject(new Error("no")),
      () => {},
    ),
  ).rejects.toThrow("no");
  expect(u.tray("p1")).toHaveLength(1);
});

test("Add File puts a file straight in, and a refusal throws the broker's words", async () => {
  const { t, calls } = manual();
  const u = new Uploads(t);
  const done = u.put("p1", file("plan.md", "text/markdown"));
  calls[0]?.ok({ path: "uploads/d/plan.md" });
  expect((await done).path).toBe("uploads/d/plan.md");
  const bad = u.put("p1", file("x.md"));
  calls[1]?.fail("no such project");
  await expect(bad).rejects.toThrow("no such project");
  expect(u.tray("p1")).toEqual([]);
});

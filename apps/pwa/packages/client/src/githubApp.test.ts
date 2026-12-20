import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import { stepUp } from "./auth.ts";
import { githubApp } from "./githubApp.ts";

vi.mock("./core.ts", () => import("./test/fakeCore.ts"));
vi.mock("./auth.ts", () => ({ stepUp: vi.fn(() => Promise.resolve()) }));

const answer = (status: number, body: unknown) =>
  new Response(typeof body === "string" ? body : JSON.stringify(body), { status });

beforeEach(() => vi.mocked(stepUp).mockReset().mockResolvedValue());
afterEach(() => vi.unstubAllGlobals());

describe("githubApp.status", () => {
  test("reads the broker's App with the session cookie", async () => {
    const fetch = vi.fn(() =>
      Promise.resolve(
        answer(200, {
          configured: true,
          install_url: "https://github.com/apps/x/installations/new",
          installations: 1,
        }),
      ),
    );
    vi.stubGlobal("fetch", fetch);
    await expect(githubApp.status()).resolves.toEqual({
      configured: true,
      installUrl: "https://github.com/apps/x/installations/new",
      installations: 1,
    });
    expect(fetch).toHaveBeenCalledWith("/v1/github/app", { credentials: "same-origin" });
  });

  test("a refusal rejects with the broker's words", async () => {
    vi.stubGlobal("fetch", () => Promise.resolve(answer(403, "only the broker's owner\n")));
    await expect(githubApp.status()).rejects.toThrow("only the broker's owner");
  });
});

describe("githubApp.begin", () => {
  test("posts the choice and gives the one-use link", async () => {
    const fetch = vi.fn(() =>
      Promise.resolve(answer(200, { url: "https://broker/v1/github/app/new?state=s" })),
    );
    vi.stubGlobal("fetch", fetch);
    await expect(githubApp.begin({ org: "acme", name: "zeus" })).resolves.toBe(
      "https://broker/v1/github/app/new?state=s",
    );
    const [path, init] = fetch.mock.calls[0] as unknown as [string, RequestInit];
    expect(path).toBe("/v1/github/app/begin");
    expect(init.method).toBe("POST");
    expect(JSON.parse(init.body as string)).toEqual({ org: "acme", name: "zeus" });
  });

  test("a 428 steps up with the passkey and sends once more", async () => {
    const fetch = vi
      .fn()
      .mockResolvedValueOnce(answer(428, "confirm with your passkey"))
      .mockResolvedValueOnce(answer(200, { url: "u" }));
    vi.stubGlobal("fetch", fetch);
    await expect(githubApp.begin({})).resolves.toBe("u");
    expect(stepUp).toHaveBeenCalledTimes(1);
    expect(fetch).toHaveBeenCalledTimes(2);
  });

  test("a dismissed passkey prompt sends nothing again", async () => {
    vi.mocked(stepUp).mockRejectedValueOnce(new DOMException("no", "NotAllowedError"));
    const fetch = vi.fn().mockResolvedValue(answer(428, "confirm with your passkey"));
    vi.stubGlobal("fetch", fetch);
    await expect(githubApp.begin({})).rejects.toThrow("confirm with your passkey");
    expect(fetch).toHaveBeenCalledTimes(1);
  });

  test.each([
    [403, "only the owner"],
    [409, "another link is waiting"],
  ])("a %i rejects with the broker's words and asks for no passkey", async (status, words) => {
    vi.stubGlobal("fetch", () => Promise.resolve(answer(status, words)));
    await expect(githubApp.begin({})).rejects.toThrow(words);
    expect(stepUp).not.toHaveBeenCalled();
  });
});

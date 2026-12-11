import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import { stepUp } from "./auth.ts";
import { RequestError } from "./client.ts";
import { needsPasskey, stepped } from "./stepped.ts";
import { opened, outcome, settle, setup, teardown } from "./test/harness.ts";

vi.mock("./core.ts", () => import("./test/fakeCore.ts"));
vi.mock("./auth.ts", () => ({ stepUp: vi.fn(() => Promise.resolve()) }));

beforeEach(() => vi.mocked(stepUp).mockReset().mockResolvedValue());

const passkey = () => new RequestError("forbidden", "confirm with your passkey", "passkey");

describe("needsPasskey", () => {
  test.each([
    ["forbidden for the passkey", passkey(), true],
    ["forbidden for another reason", new RequestError("forbidden", "no", "depth"), false],
    ["the reason on another code", new RequestError("conflict", "no", "passkey"), false],
    ["a plain error", new Error("passkey"), false],
    ["nothing", undefined, false],
  ])("%s: %s", (_, e, want) => {
    expect(needsPasskey(e)).toBe(want);
  });
});

describe("stepped", () => {
  test("a request the broker takes is sent once, with no passkey asked", async () => {
    const call = vi.fn(() => Promise.resolve("ok"));
    await expect(stepped(call)).resolves.toBe("ok");
    expect(call).toHaveBeenCalledTimes(1);
    expect(stepUp).not.toHaveBeenCalled();
  });

  test("a passkey refusal steps up and sends once more", async () => {
    const call = vi.fn().mockRejectedValueOnce(passkey()).mockResolvedValueOnce("done");
    await expect(stepped(call)).resolves.toBe("done");
    expect(stepUp).toHaveBeenCalledTimes(1);
    expect(call).toHaveBeenCalledTimes(2);
  });

  test("a cancelled passkey rejects with the browser's words and sends nothing again", async () => {
    vi.mocked(stepUp).mockRejectedValueOnce(new Error("The operation was cancelled"));
    const call = vi.fn().mockRejectedValue(passkey());
    await expect(stepped(call)).rejects.toThrow("The operation was cancelled");
    expect(call).toHaveBeenCalledTimes(1);
  });

  test.each([["NotAllowedError"], ["AbortError"]])(
    "a passkey prompt dismissed (%s) rejects with the broker's words, not the browser's",
    async (name) => {
      vi.mocked(stepUp).mockRejectedValueOnce(
        new DOMException("The operation either timed out or was not allowed.", name),
      );
      const call = vi.fn().mockRejectedValue(passkey());
      await expect(stepped(call)).rejects.toMatchObject({
        message: "confirm with your passkey",
        reason: "passkey",
      });
      expect(call).toHaveBeenCalledTimes(1);
    },
  );

  test("a second refusal after the step-up is the caller's to show; it steps up only once", async () => {
    const call = vi.fn().mockRejectedValue(passkey());
    await expect(stepped(call)).rejects.toMatchObject({ reason: "passkey" });
    expect(stepUp).toHaveBeenCalledTimes(1);
    expect(call).toHaveBeenCalledTimes(2);
  });

  test("any other refusal passes through without a passkey", async () => {
    const call = vi.fn().mockRejectedValue(new RequestError("conflict", "turn on the real screen first"));
    await expect(stepped(call)).rejects.toThrow("turn on the real screen first");
    expect(stepUp).not.toHaveBeenCalled();
  });
});

describe("the broker's reason reaches the error", () => {
  beforeEach(setup);
  afterEach(teardown);

  test("a refusal with a reason keeps it; one without has none", async () => {
    const { c, ws } = await opened();
    const a = outcome(c.request("machineDecide", { machine: "m1", decision: "update" }));
    const b = outcome(c.request("machineDecide", { machine: "m1", decision: "update" }));
    await settle();
    ws.refuse("q1", { code: "forbidden", message: "confirm with your passkey", reason: "passkey" });
    ws.refuse("q2", { code: "forbidden", message: "no" });
    await settle();
    expect(a.error).toMatchObject({ code: "forbidden", reason: "passkey" });
    expect(needsPasskey(a.error)).toBe(true);
    expect(b.error).toMatchObject({ code: "forbidden", reason: "" });
  });
});

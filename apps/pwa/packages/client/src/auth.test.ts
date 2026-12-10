import { beforeEach, describe, expect, test, vi } from "vitest";
import {
  addPasskey,
  authState,
  emailFinish,
  emailStart,
  newRecoveryCodes,
  oauthURL,
  passkeySignIn,
  recoverPasskey,
  signOut,
  stepUp,
  useRecoveryCode,
} from "./auth.ts";

interface Call {
  path: string;
  method: string;
  body: unknown;
  credentials: unknown;
  contentType: unknown;
}
let calls: Call[] = [];
type Answer = { status?: number; statusText?: string; json?: unknown; text?: string };

/** Answers each path from the table; a path not in it is a test mistake. */
function serve(table: Record<string, Answer>) {
  calls = [];
  vi.stubGlobal("fetch", (path: string, init: RequestInit = {}) => {
    calls.push({
      path,
      method: init.method ?? "GET",
      body: typeof init.body === "string" ? (JSON.parse(init.body) as unknown) : init.body,
      credentials: init.credentials,
      contentType: (init.headers as Record<string, string> | undefined)?.["Content-Type"],
    });
    const a = table[path];
    if (!a) return Promise.reject(new Error(`unexpected fetch of ${path}`));
    const status = a.status ?? 200;
    return Promise.resolve({
      ok: status >= 200 && status < 300,
      statusText: a.statusText ?? "",
      json: () => Promise.resolve(a.json ?? {}),
      text: () => Promise.resolve(a.text ?? ""),
    });
  });
}

const bytes = (...b: number[]) => new Uint8Array(b).buffer;
const credentials = { create: vi.fn(), get: vi.fn() };

const createOptions = () => credentials.create.mock.calls[0]?.[0] as CredentialCreationOptions | undefined;
const getOptions = () => credentials.get.mock.calls[0]?.[0] as CredentialRequestOptions | undefined;

beforeEach(() => {
  credentials.create = vi.fn();
  credentials.get = vi.fn();
  vi.stubGlobal("navigator", { credentials });
});

describe("authState", () => {
  test("reads the session with the cookie", async () => {
    const state = {
      setup: true,
      signedIn: true,
      name: "Sam",
      providers: { email: true, github: false, apple: false },
    };
    serve({ "/v1/auth/state": { json: state } });
    await expect(authState()).resolves.toEqual(state);
    expect(calls).toEqual([
      {
        path: "/v1/auth/state",
        method: "GET",
        body: undefined,
        credentials: "same-origin",
        contentType: undefined,
      },
    ]);
  });

  test("a failed read rejects with the status text", async () => {
    serve({ "/v1/auth/state": { status: 503, statusText: "Service Unavailable" } });
    await expect(authState()).rejects.toThrow("Service Unavailable");
  });
});

describe("posts", () => {
  test.each([
    [
      "emailStart",
      () => emailStart("a@b.co", "setup-1"),
      "/v1/auth/email/start",
      { email: "a@b.co", setupToken: "setup-1" },
    ],
    [
      "emailStart without a setup token",
      () => emailStart("a@b.co"),
      "/v1/auth/email/start",
      { email: "a@b.co" },
    ],
    [
      "emailFinish",
      () => emailFinish("a@b.co", "123456"),
      "/v1/auth/email/finish",
      { email: "a@b.co", code: "123456" },
    ],
    ["signOut", () => signOut(), "/v1/auth/logout", undefined],
    ["useRecoveryCode", () => useRecoveryCode("abcd-efgh"), "/v1/auth/recover", { code: "abcd-efgh" }],
    ["newRecoveryCodes", () => newRecoveryCodes(), "/v1/auth/recovery/new", undefined],
  ] as const)("%s posts JSON with the cookie and resolves with the answer", async (_, run, path, body) => {
    serve({ [path]: { json: { ok: true } } });
    await expect(run()).resolves.toEqual({ ok: true });
    expect(calls).toEqual([
      { path, method: "POST", body, credentials: "same-origin", contentType: "application/json" },
    ]);
  });

  test("a refusal rejects with the body's text, trimmed", async () => {
    serve({
      "/v1/auth/email/finish": { status: 400, statusText: "Bad Request", text: "  That code is wrong\n" },
    });
    await expect(emailFinish("a@b.co", "000000")).rejects.toThrow(/^That code is wrong$/);
  });

  test("a refusal with an empty body rejects with the status text", async () => {
    serve({ "/v1/auth/logout": { status: 500, statusText: "Internal Server Error", text: " \n" } });
    await expect(signOut()).rejects.toThrow("Internal Server Error");
  });
});

describe("oauthURL", () => {
  test.each([
    ["github", {}, "/v1/auth/github/start"],
    ["apple", {}, "/v1/auth/apple/start"],
    ["github", { setup: "tok" }, "/v1/auth/github/start?setup=tok"],
    ["github", { connect: true }, "/v1/auth/github/start?connect=1"],
    ["github", { connect: false, setup: "" }, "/v1/auth/github/start"],
    ["apple", { setup: "a b&c", connect: true }, "/v1/auth/apple/start?setup=a+b%26c&connect=1"],
  ] as const)("%s with %o is %s", (provider, opts, want) => {
    expect(oauthURL(provider, opts)).toBe(want);
  });

  test("with no options at all is the bare start URL", () => {
    expect(oauthURL("github")).toBe("/v1/auth/github/start");
  });
});

const assertion = {
  id: "cred-1",
  type: "public-key",
  rawId: bytes(251, 255, 254),
  response: {
    clientDataJSON: bytes(1, 2, 3),
    authenticatorData: bytes(4),
    signature: bytes(255, 255),
    userHandle: bytes(9),
  },
};
const assertionJSON = {
  id: "cred-1",
  rawId: "-__-",
  type: "public-key",
  response: { clientDataJSON: "AQID", authenticatorData: "BA", signature: "__8", userHandle: "CQ" },
};

describe("addPasskey", () => {
  const begin = {
    publicKey: {
      rp: { name: "App" },
      challenge: "-__-",
      user: { id: "AQID", name: "sam" },
      excludeCredentials: [{ id: "BA", type: "public-key" }],
    },
  };

  test("decodes the options for the browser and sends the new passkey back as base64url", async () => {
    serve({
      "/v1/auth/register/begin": { json: begin },
      "/v1/auth/register/finish": { json: { recoveryCodes: ["one", "two"] } },
    });
    credentials.create.mockResolvedValue({
      id: "cred-1",
      type: "public-key",
      rawId: bytes(251, 255, 254),
      response: {
        clientDataJSON: bytes(1, 2, 3),
        attestationObject: bytes(0),
        getTransports: () => ["internal"],
      },
    });
    await expect(addPasskey("setup-1", "Laptop")).resolves.toEqual({ recoveryCodes: ["one", "two"] });
    expect(calls[0]?.body).toEqual({ setupToken: "setup-1", name: "Laptop" });
    const pk = createOptions()?.publicKey;
    expect(pk?.rp).toEqual({ name: "App" });
    expect(new Uint8Array(pk?.challenge as ArrayBuffer)).toEqual(new Uint8Array([251, 255, 254]));
    expect(new Uint8Array(pk?.user.id as ArrayBuffer)).toEqual(new Uint8Array([1, 2, 3]));
    expect(new Uint8Array(pk?.excludeCredentials?.[0]?.id as ArrayBuffer)).toEqual(new Uint8Array([4]));
    expect(calls[1]?.body).toEqual({
      id: "cred-1",
      rawId: "-__-",
      type: "public-key",
      response: { clientDataJSON: "AQID", attestationObject: "AA", transports: ["internal"] },
    });
  });

  test("options without excluded passkeys, and a browser without getTransports, still work", async () => {
    serve({
      "/v1/auth/register/begin": { json: { publicKey: { challenge: "AA", user: { id: "AA" } } } },
      "/v1/auth/register/finish": { json: {} },
    });
    credentials.create.mockResolvedValue({
      id: "c",
      type: "public-key",
      rawId: bytes(),
      response: { clientDataJSON: bytes(), attestationObject: bytes() },
    });
    await addPasskey();
    const pk = createOptions()?.publicKey;
    expect(pk?.excludeCredentials).toEqual([]);
    expect(calls[1]?.body).toEqual({
      id: "c",
      rawId: "",
      type: "public-key",
      response: { clientDataJSON: "", attestationObject: "", transports: [] },
    });
  });

  test("a browser that makes no passkey is an error and nothing is finished", async () => {
    serve({ "/v1/auth/register/begin": { json: begin } });
    credentials.create.mockResolvedValue(null);
    await expect(addPasskey()).rejects.toThrow("No passkey was made");
    expect(calls).toHaveLength(1);
  });

  test("a refused begin never asks the browser", async () => {
    serve({ "/v1/auth/register/begin": { status: 403, text: "Sign in first" } });
    await expect(addPasskey()).rejects.toThrow("Sign in first");
    expect(credentials.create).not.toHaveBeenCalled();
  });

  test("the user cancelling the browser's sheet rejects with the browser's error", async () => {
    serve({ "/v1/auth/register/begin": { json: begin } });
    credentials.create.mockRejectedValue(new Error("NotAllowedError"));
    await expect(addPasskey()).rejects.toThrow("NotAllowedError");
  });
});

describe("recoverPasskey", () => {
  test("begins the registration with the owner-link token and nothing else", async () => {
    serve({
      "/v1/auth/register/begin": { json: { publicKey: { challenge: "AA", user: { id: "AQ" } } } },
      "/v1/auth/register/finish": { json: { recoveryCodes: [] } },
    });
    credentials.create.mockResolvedValue({
      id: "c",
      type: "public-key",
      rawId: bytes(1),
      response: { clientDataJSON: bytes(1), attestationObject: bytes(0) },
    });
    await expect(recoverPasskey("link-1")).resolves.toEqual({ recoveryCodes: [] });
    expect(calls[0]?.body).toEqual({ recoverToken: "link-1" });
  });
});

describe("passkeySignIn", () => {
  const begin = {
    publicKey: { challenge: "AQID", allowCredentials: [{ id: "-__-", type: "public-key" }] },
    mediation: "conditional",
  };

  test("decodes the challenge and allowed passkeys, and sends the assertion as base64url", async () => {
    serve({ "/v1/auth/login/begin": { json: begin }, "/v1/auth/login/finish": { json: {} } });
    credentials.get.mockResolvedValue(assertion);
    await passkeySignIn();
    const opts = getOptions();
    expect(opts?.mediation).toBe("conditional");
    expect(new Uint8Array(opts?.publicKey?.challenge as ArrayBuffer)).toEqual(new Uint8Array([1, 2, 3]));
    expect(new Uint8Array(opts?.publicKey?.allowCredentials?.[0]?.id as ArrayBuffer)).toEqual(
      new Uint8Array([251, 255, 254]),
    );
    expect(calls[1]).toMatchObject({ path: "/v1/auth/login/finish", method: "POST", body: assertionJSON });
  });

  test("an assertion without a user handle sends null for it", async () => {
    serve({
      "/v1/auth/login/begin": { json: { publicKey: { challenge: "AA" } } },
      "/v1/auth/login/finish": { json: {} },
    });
    credentials.get.mockResolvedValue({
      ...assertion,
      response: { ...assertion.response, userHandle: null },
    });
    await passkeySignIn();
    expect(getOptions()?.publicKey?.allowCredentials).toEqual([]);
    expect((calls[1]?.body as typeof assertionJSON | undefined)?.response.userHandle).toBeNull();
  });

  test("no passkey used is an error and nothing is finished", async () => {
    serve({ "/v1/auth/login/begin": { json: begin } });
    credentials.get.mockResolvedValue(null);
    await expect(passkeySignIn()).rejects.toThrow("No passkey was used");
    expect(calls).toHaveLength(1);
  });

  test("a refused finish rejects with the broker's words", async () => {
    serve({
      "/v1/auth/login/begin": { json: begin },
      "/v1/auth/login/finish": { status: 401, text: "This passkey is not known" },
    });
    credentials.get.mockResolvedValue(assertion);
    await expect(passkeySignIn()).rejects.toThrow("This passkey is not known");
  });
});

describe("stepUp", () => {
  test("an owner without a passkey passes without the browser being asked", async () => {
    serve({ "/v1/auth/stepup/begin": { json: { none: true } } });
    await expect(stepUp()).resolves.toBeUndefined();
    expect(credentials.get).not.toHaveBeenCalled();
    expect(calls).toHaveLength(1);
  });

  test("with a passkey it asserts and finishes", async () => {
    serve({
      "/v1/auth/stepup/begin": { json: { publicKey: { challenge: "AQID" } } },
      "/v1/auth/stepup/finish": { json: {} },
    });
    credentials.get.mockResolvedValue(assertion);
    await stepUp();
    expect(calls[1]).toMatchObject({ path: "/v1/auth/stepup/finish", body: assertionJSON });
  });

  test("no passkey used is an error", async () => {
    serve({ "/v1/auth/stepup/begin": { json: { publicKey: { challenge: "AQID" } } } });
    credentials.get.mockResolvedValue(null);
    await expect(stepUp()).rejects.toThrow("No passkey was used");
  });

  test("a challenge that is not base64url is an error, not a crash later", async () => {
    serve({ "/v1/auth/stepup/begin": { json: { publicKey: { challenge: "!!!" } } } });
    await expect(stepUp()).rejects.toThrow();
    expect(credentials.get).not.toHaveBeenCalled();
  });

  test("an answer without publicKey is an error", async () => {
    serve({ "/v1/auth/stepup/begin": { json: {} } });
    await expect(stepUp()).rejects.toThrow();
  });
});

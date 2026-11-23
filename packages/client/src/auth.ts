// Sign-in over /v1/auth: email code, GitHub, Apple, and passkeys (second factor and production step-up).

export interface AuthState {
  setup: boolean;
  signedIn: boolean;
  name: string;
  needPasskey?: boolean;
  passkeys?: number;
  email?: string;
  github?: string;
  apple?: boolean;
  providers: { email: boolean; github: boolean; apple: boolean };
}

async function post<T>(path: string, body?: unknown): Promise<T> {
  const res = await fetch(path, {
    method: "POST",
    credentials: "same-origin",
    headers: { "Content-Type": "application/json" },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  if (!res.ok) throw new Error((await res.text()).trim() || res.statusText);
  return res.json() as Promise<T>;
}

export async function authState(): Promise<AuthState> {
  const res = await fetch("/v1/auth/state", { credentials: "same-origin" });
  if (!res.ok) throw new Error(res.statusText);
  return res.json();
}

export function emailStart(email: string, setupToken?: string): Promise<{ ok: boolean }> {
  return post("/v1/auth/email/start", { email, setupToken });
}

export function emailFinish(email: string, code: string): Promise<{ ok: boolean; needPasskey: boolean }> {
  return post("/v1/auth/email/finish", { email, code });
}

export function signOut(): Promise<unknown> {
  return post("/v1/auth/logout");
}

export function useRecoveryCode(code: string): Promise<unknown> {
  return post("/v1/auth/recover", { code });
}

/** Full-page redirect to GitHub or Apple. connect also grants repository access. */
export function oauthURL(
  provider: "github" | "apple",
  opts: { setup?: string; connect?: boolean } = {},
): string {
  const q = new URLSearchParams();
  if (opts.setup) q.set("setup", opts.setup);
  if (opts.connect) q.set("connect", "1");
  const s = q.toString();
  return `/v1/auth/${provider}/start${s ? `?${s}` : ""}`;
}

// ---------- WebAuthn JSON <-> ArrayBuffer ----------

function b64urlToBuf(s: string): ArrayBuffer {
  const pad = "=".repeat((4 - (s.length % 4)) % 4);
  const bin = atob((s + pad).replace(/-/g, "+").replace(/_/g, "/"));
  const out = new Uint8Array(bin.length);
  for (let i = 0; i < bin.length; i++) out[i] = bin.charCodeAt(i);
  return out.buffer;
}

function bufToB64url(b: ArrayBuffer): string {
  const bytes = new Uint8Array(b);
  let s = "";
  for (const x of bytes) s += String.fromCharCode(x);
  return btoa(s).replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, "");
}

// biome-ignore lint/suspicious/noExplicitAny: server JSON shape
function creationOptions(o: any): CredentialCreationOptions {
  const pk = o.publicKey;
  return {
    publicKey: {
      ...pk,
      challenge: b64urlToBuf(pk.challenge),
      user: { ...pk.user, id: b64urlToBuf(pk.user.id) },
      // biome-ignore lint/suspicious/noExplicitAny: server JSON shape
      excludeCredentials: (pk.excludeCredentials ?? []).map((c: any) => ({ ...c, id: b64urlToBuf(c.id) })),
    },
  };
}

// biome-ignore lint/suspicious/noExplicitAny: server JSON shape
function requestOptions(o: any): CredentialRequestOptions {
  const pk = o.publicKey;
  return {
    publicKey: {
      ...pk,
      challenge: b64urlToBuf(pk.challenge),
      // biome-ignore lint/suspicious/noExplicitAny: server JSON shape
      allowCredentials: (pk.allowCredentials ?? []).map((c: any) => ({ ...c, id: b64urlToBuf(c.id) })),
    },
    mediation: o.mediation,
  };
}

function attestationJSON(c: PublicKeyCredential) {
  const r = c.response as AuthenticatorAttestationResponse;
  return {
    id: c.id,
    rawId: bufToB64url(c.rawId),
    type: c.type,
    response: {
      clientDataJSON: bufToB64url(r.clientDataJSON),
      attestationObject: bufToB64url(r.attestationObject),
      transports: r.getTransports?.() ?? [],
    },
  };
}

function assertionJSON(c: PublicKeyCredential) {
  const r = c.response as AuthenticatorAssertionResponse;
  return {
    id: c.id,
    rawId: bufToB64url(c.rawId),
    type: c.type,
    response: {
      clientDataJSON: bufToB64url(r.clientDataJSON),
      authenticatorData: bufToB64url(r.authenticatorData),
      signature: bufToB64url(r.signature),
      userHandle: r.userHandle ? bufToB64url(r.userHandle) : null,
    },
  };
}

/** Adds a passkey to the signed-in owner (or, with a setup token, creates the owner with one). */
export async function addPasskey(setupToken?: string, name?: string): Promise<{ recoveryCodes?: string[] }> {
  const opts = await post("/v1/auth/register/begin", { setupToken, name });
  const cred = (await navigator.credentials.create(creationOptions(opts))) as PublicKeyCredential | null;
  if (!cred) throw new Error("No passkey was made");
  return post("/v1/auth/register/finish", attestationJSON(cred));
}

/** Signs in with a passkey, or finishes a sign-in that needs the passkey as its second factor. */
export async function passkeySignIn(): Promise<void> {
  const opts = await post("/v1/auth/login/begin");
  const cred = (await navigator.credentials.get(requestOptions(opts))) as PublicKeyCredential | null;
  if (!cred) throw new Error("No passkey was used");
  await post("/v1/auth/login/finish", assertionJSON(cred));
}

/** Confirms with the passkey (Face ID / Touch ID) right before approving production. */
export async function stepUp(): Promise<void> {
  const opts = await post<{ none?: boolean }>("/v1/auth/stepup/begin");
  if (opts.none) return;
  const cred = (await navigator.credentials.get(requestOptions(opts))) as PublicKeyCredential | null;
  if (!cred) throw new Error("No passkey was used");
  await post("/v1/auth/stepup/finish", assertionJSON(cred));
}

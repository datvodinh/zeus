import { stepUp } from "./auth.ts";
import { RequestError } from "./client.ts";

/** The broker refused until you confirm with your passkey (forbidden, reason passkey). */
export function needsPasskey(e: unknown): boolean {
  return e instanceof RequestError && e.code === "forbidden" && e.reason === "passkey";
}

/** Sends a request; when the broker wants your passkey first, confirms with it and sends once more. A cancelled
 * passkey rejects with the browser's error and nothing is sent again. */
export async function stepped<T>(call: () => Promise<T>): Promise<T> {
  try {
    return await call();
  } catch (e) {
    if (!needsPasskey(e)) throw e;
    await stepUp();
    return call();
  }
}

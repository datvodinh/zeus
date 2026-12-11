import { stepUp } from "./auth.ts";
import { RequestError } from "./client.ts";

/** The broker refused until you confirm with your passkey (forbidden, reason passkey). */
export function needsPasskey(e: unknown): boolean {
  return e instanceof RequestError && e.code === "forbidden" && e.reason === "passkey";
}

/** The person closed the passkey prompt, or it timed out: the browser's words for that say nothing useful. */
function dismissed(e: unknown): boolean {
  return e instanceof DOMException && (e.name === "NotAllowedError" || e.name === "AbortError");
}

/** Sends a request; when the broker wants your passkey first, confirms with it and sends once more. A cancelled
 * passkey sends nothing again: a dismissed prompt rejects with the broker's refusal, any other failure with its own
 * error. */
export async function stepped<T>(call: () => Promise<T>): Promise<T> {
  try {
    return await call();
  } catch (e) {
    if (!needsPasskey(e)) throw e;
    try {
      await stepUp();
    } catch (failed) {
      throw dismissed(failed) ? e : failed;
    }
    return call();
  }
}

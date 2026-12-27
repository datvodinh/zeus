import { nice } from "./format.ts";

/** What went wrong, in the words of whatever failed; empty when it gave none. */
export function whyOf(e: unknown): string {
  const words = e instanceof Error ? e.message : typeof e === "string" ? e : "";
  // A browser says only this when no answer came at all, each in its own words.
  if (e instanceof TypeError && /fetch|network|load failed/i.test(words))
    return "The broker can’t be reached";
  return nice(words.trim());
}

/** What could not be done, with why: "Couldn’t start the project: Mini is offline". */
export function because(what: string, e: unknown): string {
  const why = whyOf(e);
  return why ? `${what}: ${why}` : what;
}

/** Why an HTTP request failed. */
export async function refusalOf(r: Response): Promise<Error> {
  return refusedWith(r.status, r.statusText, r.headers.get("content-type"), await r.text().catch(() => ""));
}

/** The broker answers in plain text; a page from whatever stands before it is not shown. */
export function refusedWith(status: number, name: string, type: string | null, body: string): Error {
  const said = type?.startsWith("text/plain") ? body.trim() : "";
  if (status === 404)
    return new Error(because("It’s no longer there", said === "404 page not found" ? "" : said));
  return new Error(nice(said) || `The server answered ${[status, name].filter(Boolean).join(" ")}`);
}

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

/** Why an HTTP request failed. The broker answers in plain text; a page from whatever stands before it is not shown. */
export async function refusalOf(r: Response): Promise<Error> {
  const plain = r.headers.get("content-type")?.startsWith("text/plain");
  const said = plain ? (await r.text().catch(() => "")).trim() : "";
  if (r.status === 404)
    return new Error(because("It’s no longer there", said === "404 page not found" ? "" : said));
  return new Error(nice(said) || `The server answered ${[r.status, r.statusText].filter(Boolean).join(" ")}`);
}

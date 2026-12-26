export type SignInStep = "command" | "asking" | "code" | "done";

export interface SignInNow {
  starts: boolean;
  signed: boolean;
  code?: string;
  shown?: string;
  refused?: string;
}

export function stepOf(now: SignInNow): SignInStep {
  if (now.signed) return "done";
  if (!now.starts || now.refused) return "command";
  return now.code || now.shown ? "code" : "asking";
}

export const asksNow = (now: SignInNow) => now.starts && !now.signed && !now.code && !now.refused;

export function pageOf(url: string): string {
  if (!URL.canParse(url)) return url;
  const { host, pathname } = new URL(url);
  return host + (pathname === "/" ? "" : pathname);
}

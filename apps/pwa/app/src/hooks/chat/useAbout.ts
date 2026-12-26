import { match, usePath } from "../../lib/router.ts";

export function useAbout(project: string): string {
  const m = match("/p/:project/file/:path", usePath());
  return m?.project === project ? (m.path ?? "") : "";
}

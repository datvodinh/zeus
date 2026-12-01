import { useSyncExternalStore } from "react";

/** The pages of the site. */
export type Page = "main" | "business";

/**
 * The page an address shows: `/team` is the business page, which presents the product as an agent team, and
 * anything else the main page. Only the last part of the path counts, so the site works from any folder of a
 * host, and `team.html` (the copy the build writes for hosts that cannot rewrite addresses, vite.config.ts)
 * shows the business page too.
 */
export function pageAt(path: string): Page {
  const last = path.split("/").findLast((part) => part !== "") ?? "";
  return last.replace(/\.html$/, "") === "team" ? "business" : "main";
}

function onHistory(changed: () => void): () => void {
  window.addEventListener("popstate", changed);
  return () => window.removeEventListener("popstate", changed);
}

/** The page of the current address, kept up to date as the visitor goes back and forward. */
export function usePage(): Page {
  return pageAt(useSyncExternalStore(onHistory, () => window.location.pathname));
}

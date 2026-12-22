const last = (repo: string) => repo.split("/").at(-1) ?? repo;

/** "billing-web" for "acme/billing-web"; the whole name when another owner has one of the same name. */
export function repoName(repo: string, all: string[] = []): string {
  return all.some((r) => r !== repo && last(r) === last(repo)) ? repo : last(repo);
}

/** The project name a repository suggests: "Pricing study" for "acme/pricing-study". */
export function repoTitle(repo: string): string {
  const words = last(repo).split(/[-_]+/).filter(Boolean).join(" ");
  return words.charAt(0).toUpperCase() + words.slice(1);
}

/** Every short name, for one line. */
export const repoLine = (repos: string[]) => repos.map((r) => repoName(r, repos)).join(", ");

/** "billing-web" for "Billing web": the name a repository the App makes would have. */
export const slugOf = (name: string) =>
  name
    .toLowerCase()
    .replaceAll(/[^a-z0-9._-]+/g, "-")
    .replaceAll(/^-+|-+$/g, "");

const unset = new Set(["", "UTC"]);
const none = new Set(["", "UTC", "GMT", "Etc/UTC", "Etc/GMT"]);
const last = "timeZoneTaken";

const deviceZone = () => Intl.DateTimeFormat().resolvedOptions().timeZone;

export function zoneToTake(
  account: string,
  taken: string | null = localStorage.getItem(last),
  here = deviceZone(),
) {
  if (none.has(here) || here === account) return undefined;
  return unset.has(account) || here !== taken ? here : undefined;
}

export const keepZone = (zone = deviceZone()) => localStorage.setItem(last, zone);

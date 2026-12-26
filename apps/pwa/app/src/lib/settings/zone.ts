export const utc = "Etc/UTC";

const unset = new Set(["", "UTC"]);
const none = new Set(["", "UTC", "GMT", utc, "Etc/GMT"]);

export const shownZone = (account: string) => (unset.has(account) ? utc : account);

export const zoneToTake = (account: string, here = Intl.DateTimeFormat().resolvedOptions().timeZone) =>
  unset.has(account) && !none.has(here) ? here : undefined;

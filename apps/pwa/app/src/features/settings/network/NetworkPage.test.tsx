import type { Settings } from "@app/protocol";
import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { useLoad } from "../../../hooks/useClient.ts";
import { useToast } from "../../../lib/toast.ts";
import { renderScreen } from "../../../test/render.tsx";
import { settingsClient } from "../../../test/settingsKit.ts";
import { NetworkPage } from "./NetworkPage.tsx";

function Page() {
  const st = useLoad((c) => c.call("settingsGet", {}, "settings"), []);
  return st.data ? <NetworkPage s={st.data} reload={st.reload} /> : null;
}

function Toasts() {
  return <output data-testid="toast">{useToast()?.text}</output>;
}

function show(blocked: string[] = ["ads.example.com"], onlyListedHosts = false) {
  const client = settingsClient({ network: { blocked, onlyListedHosts } });
  renderScreen(
    <>
      <Page />
      <Toasts />
    </>,
    { client },
  );
  return client;
}

const sent = (c: ReturnType<typeof show>) => c.sentOf("settingsSet") as Settings[];
const rows = () => screen.getAllByTestId("blocked-host").map((r) => r.textContent);

test("lists the blocked hosts, says what is always blocked, and Only Listed Hosts is off", async () => {
  show();
  await waitFor(() => expect(rows()).toEqual(["ads.example.comRemove"]));
  expect(screen.getByText("Cloud metadata and link-local addresses are always blocked.")).toBeTruthy();
  expect(screen.getByRole("switch", { name: "Only Listed Hosts" }).getAttribute("aria-checked")).toBe(
    "false",
  );
  expect(screen.getByTestId("only-listed-hosts").textContent).toContain("and the hosts a schedule names");
});

test("Add a Host saves the list at once with the new entry, keeping the rest of Settings", async () => {
  const c = show();
  const field = await screen.findByTestId<HTMLInputElement>("add-host");
  await userEvent.type(field, " *.tracker.io {Enter}");
  await waitFor(() => expect(rows()).toHaveLength(2));
  const [s] = sent(c);
  expect(s?.network?.blocked).toEqual(["ads.example.com", "*.tracker.io"]);
  expect(s?.network?.onlyListedHosts).toBe(false);
  expect(s?.timeZone).toBe("Europe/Paris");
  expect(field.value).toBe("");
});

test("an entry already on the list sends nothing", async () => {
  const c = show();
  await userEvent.type(await screen.findByTestId("add-host"), "ads.example.com");
  await userEvent.click(screen.getByTestId("add-host-save"));
  expect(sent(c)).toEqual([]);
});

test("Remove saves the list without that host", async () => {
  const c = show(["ads.example.com", "*.tracker.io"]);
  await userEvent.click(await screen.findByRole("button", { name: "Remove ads.example.com" }));
  await waitFor(() => expect(rows()).toEqual(["*.tracker.ioRemove"]));
  expect(sent(c)[0]?.network?.blocked).toEqual(["*.tracker.io"]);
});

test("a refused entry keeps its text and shows the broker's line under the field", async () => {
  const c = show();
  c.fail("settingsSet", "bad_request", "ftp://files.acme.com is not a host", "host");
  const field = await screen.findByTestId<HTMLInputElement>("add-host");
  await userEvent.type(field, "ftp://files.acme.com");
  await userEvent.click(screen.getByTestId("add-host-save"));
  expect((await screen.findByTestId("add-host-error")).textContent).toBe(
    "ftp://files.acme.com is not a host",
  );
  expect(field.value).toBe("ftp://files.acme.com");
  expect(rows()).toEqual(["ads.example.comRemove"]);
  await userEvent.type(field, "x");
  expect(screen.queryByTestId("add-host-error")).toBeNull();
});

test("the switch saves Only Listed Hosts and keeps the block list", async () => {
  const c = show();
  await userEvent.click(await screen.findByRole("switch", { name: "Only Listed Hosts" }));
  await waitFor(() =>
    expect(screen.getByRole("switch", { name: "Only Listed Hosts" }).getAttribute("aria-checked")).toBe(
      "true",
    ),
  );
  expect(sent(c)[0]?.network).toMatchObject({ blocked: ["ads.example.com"], onlyListedHosts: true });
});

test("a refused switch is a toast", async () => {
  const c = show();
  c.fail("settingsSet", "unavailable", "The broker didn't answer");
  await userEvent.click(await screen.findByRole("switch", { name: "Only Listed Hosts" }));
  await waitFor(() => expect(screen.getByTestId("toast").textContent).toBe("The broker didn't answer"));
});

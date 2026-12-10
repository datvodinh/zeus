import { RequestError } from "@app/client";
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { machineVm } from "../../test/vm.ts";
import { RealScreenGroup } from "./RealScreenGroup.tsx";

const begin = vi.fn();
const get = vi.fn();

beforeEach(() => {
  begin.mockReset().mockResolvedValue({ none: true });
  get.mockReset();
  vi.stubGlobal(
    "fetch",
    vi.fn((path: string) =>
      Promise.resolve({
        ok: true,
        json: () => (path === "/v1/auth/stepup/begin" ? begin() : Promise.resolve({})),
        text: () => Promise.resolve(""),
      }),
    ),
  );
  Object.defineProperty(navigator, "credentials", { value: { get }, configurable: true });
});
afterEach(() => vi.unstubAllGlobals());

function show(over: Parameters<typeof machineVm>[0] = {}, client = new FakeClient()) {
  renderScreen(<RealScreenGroup m={machineVm({ id: "m1", name: "Studio", host: true, ...over })} />, {
    client,
  });
  return { client, user: userEvent.setup() };
}

const toggle = (id: string) => within(screen.getByTestId(id)).getByRole("switch");
const decides = (c: FakeClient) => c.sentOf("machineDecide");
const passkeyFirst = (c: FakeClient) => {
  let n = 0;
  c.on("machineDecide", () => {
    if (n++ === 0) throw new RequestError("forbidden", "confirm with your passkey", "passkey");
    return undefined;
  });
};

test("Let Agents Use It is off and disabled until the real screen is shown", () => {
  show();
  expect(toggle("host-screen").getAttribute("aria-checked")).toBe("false");
  expect(toggle("agents-on-host").hasAttribute("disabled")).toBe(true);
});

test("with the real screen shown both switches read the computer and the second can be used", () => {
  show({ hostOn: true, agentsOnHost: true });
  expect(toggle("host-screen").getAttribute("aria-checked")).toBe("true");
  expect(toggle("agents-on-host").getAttribute("aria-checked")).toBe("true");
  expect(toggle("agents-on-host").hasAttribute("disabled")).toBe(false);
});

test("Show Real Screen asks first; Cancel sends nothing", async () => {
  const { client, user } = show();
  await user.click(toggle("host-screen"));
  const sheet = screen.getByRole("dialog", { name: "Turn on the real screen of Studio?" });
  expect(decides(client)).toEqual([]);
  await user.click(within(sheet).getByTestId("host-cancel"));
  expect(screen.queryByRole("dialog")).toBeNull();
  expect(decides(client)).toEqual([]);
});

test("Continue sends machine.decide with the real screen on and closes the sheet", async () => {
  const { client, user } = show();
  await user.click(toggle("host-screen"));
  await user.click(screen.getByTestId("host-continue"));
  await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
  expect(decides(client)).toEqual([{ machine: "m1", decision: "update", harnesses: [], hostScreen: true }]);
});

test("a passkey answer runs the step-up and sends again", async () => {
  const client = new FakeClient();
  passkeyFirst(client);
  const { user } = show({}, client);
  await user.click(toggle("host-screen"));
  await user.click(screen.getByTestId("host-continue"));
  await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
  expect(vi.mocked(fetch).mock.calls.map((c) => c[0])).toContain("/v1/auth/stepup/begin");
  expect(decides(client)).toHaveLength(2);
});

test("a step-up cancelled keeps the sheet with the browser's words and the switch off", async () => {
  const client = new FakeClient();
  passkeyFirst(client);
  begin.mockResolvedValue({ publicKey: { challenge: "AQID" } });
  get.mockRejectedValue(new Error("The operation was not allowed"));
  const { user } = show({}, client);
  await user.click(toggle("host-screen"));
  await user.click(screen.getByTestId("host-continue"));
  expect(await screen.findByText("The operation was not allowed")).toBeTruthy();
  expect(screen.getByRole("dialog")).toBeTruthy();
  expect(decides(client)).toHaveLength(1);
  expect(toggle("host-screen").getAttribute("aria-checked")).toBe("false");
});

test("Let Agents Use It asks in its own words and sends agents on host", async () => {
  const { client, user } = show({ hostOn: true });
  await user.click(toggle("agents-on-host"));
  screen.getByRole("dialog", { name: "Let agents use the real screen of Studio?" });
  await user.click(screen.getByTestId("host-continue"));
  await waitFor(() => expect(decides(client)).toHaveLength(1));
  expect(decides(client)[0]).toEqual({
    machine: "m1",
    decision: "update",
    harnesses: [],
    agentsOnHost: true,
  });
});

test("turning either off sends at once, without asking", async () => {
  const { client, user } = show({ hostOn: true, agentsOnHost: true });
  await user.click(toggle("agents-on-host"));
  await user.click(toggle("host-screen"));
  expect(screen.queryByRole("dialog")).toBeNull();
  expect(decides(client)).toEqual([
    { machine: "m1", decision: "update", harnesses: [], agentsOnHost: false },
    { machine: "m1", decision: "update", harnesses: [], hostScreen: false },
  ]);
});

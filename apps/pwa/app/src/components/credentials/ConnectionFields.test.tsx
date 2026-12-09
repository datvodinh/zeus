import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { describe, expect, test } from "vitest";
import { ConnectionFields, connectionReady, hostsOf, keyOk, type ValueRow } from "./ConnectionFields.tsx";
import { leaseLengths, lengthLabel } from "./lease.ts";

describe("keyOk", () => {
  test.each(["A", "_", "STRIPE_API_KEY", "_X9", `A${"B".repeat(63)}`])("%s is a variable name", (k) => {
    expect(keyOk(k)).toBe(true);
  });

  test.each(["", "9A", "lower", "Mixed", "A-B", "A B", "A.B", " A", "A\n", "É", `A${"B".repeat(64)}`])(
    "%j is not a variable name",
    (k) => {
      expect(keyOk(k)).toBe(false);
    },
  );
});

describe("hostsOf", () => {
  test.each([
    ["", []],
    ["  ,, \n ", []],
    ["api.stripe.com", ["api.stripe.com"]],
    [
      "API.Stripe.com, files.stripe.com\n\tdb.internal",
      ["api.stripe.com", "files.stripe.com", "db.internal"],
    ],
    ["a.com,,b.com  a.com", ["a.com", "b.com", "a.com"]],
  ])("%j is %j", (typed, want) => {
    expect(hostsOf(typed)).toEqual(want);
  });
});

describe("connectionReady", () => {
  const row: ValueRow = { key: "STRIPE_API_KEY", value: "sk_test" };
  test.each([
    ["everything given", "Stripe", [row], "api.stripe.com", false, true],
    ["plain needs no hosts", "Stripe", [row], "", true, true],
    ["a kept value needs no new one", "Stripe", [{ key: "A", value: "", hint: "" }], "h", false, true],
    ["padded input is trimmed", " Stripe ", [{ key: " A ", value: " v " }], " h ", false, true],
    ["no description", "  ", [row], "api.stripe.com", false, false],
    ["no hosts", "Stripe", [row], " , ", false, false],
    ["no values at all", "Stripe", [], "h", false, false],
    ["a value with no variable", "Stripe", [{ key: "", value: "v" }], "h", false, false],
    ["a variable with no value", "Stripe", [{ key: "A", value: " " }], "h", false, false],
    ["one bad row among good ones", "Stripe", [row, { key: "bad", value: "v" }], "h", false, false],
  ] as [string, string, ValueRow[], string, boolean, boolean][])("%s", (_, d, rows, hosts, plain, want) => {
    expect(connectionReady(d, rows, hosts, plain)).toBe(want);
  });
});

describe("lengthLabel", () => {
  test.each([
    [900, "15 min"],
    [3600, "1 hour"],
    [14400, "4 hours"],
    [86400, "1 day"],
    [0, "1 hour"],
    [600, "10 min"],
    [7200, "120 min"],
  ])("%i seconds reads %s", (s, want) => {
    expect(lengthLabel(s)).toBe(want);
  });

  test("every offered length has its own label", () => {
    expect(new Set(leaseLengths.map((l) => lengthLabel(Number(l.value)))).size).toBe(leaseLengths.length);
  });
});

const blank: ValueRow[] = [{ key: "", value: "" }];

function Harness({ start = blank }: { start?: ValueRow[] }) {
  const [description, setDescription] = useState("");
  const [rows, setRows] = useState<ValueRow[]>(start);
  const [hosts, setHosts] = useState("");
  const [plain, setPlain] = useState(false);
  return (
    <>
      <ConnectionFields
        description={description}
        setDescription={setDescription}
        rows={rows}
        setRows={setRows}
        hosts={hosts}
        setHosts={setHosts}
        plain={plain}
        setPlain={setPlain}
      />
      <output data-testid="state">{JSON.stringify({ description, rows, hosts, plain })}</output>
    </>
  );
}
const state = () =>
  JSON.parse(screen.getByTestId("state").textContent) as { rows: ValueRow[]; plain: boolean; hosts: string };

describe("ConnectionFields", () => {
  test("a variable is typed in capitals, and its value field is named after it", async () => {
    render(<Harness />);
    await userEvent.type(screen.getByTestId("conn-key"), "stripe_api_key");
    expect(state().rows[0]?.key).toBe("STRIPE_API_KEY");
    await userEvent.type(screen.getByLabelText("Value of STRIPE_API_KEY"), "sk");
    expect(state().rows).toEqual([{ key: "STRIPE_API_KEY", value: "sk" }]);
    expect(screen.getByTestId<HTMLInputElement>("conn-secret").type).toBe("password");
  });

  test("a name that cannot be a variable is explained; an empty one is not an error yet", async () => {
    render(<Harness />);
    expect(screen.queryByText(/A variable is capitals/)).toBeNull();
    await userEvent.type(screen.getByTestId("conn-key"), "9a");
    expect(screen.getByText("A variable is capitals, digits and _, like STRIPE_API_KEY.")).toBeTruthy();
  });

  test("values are added at the end and removed by their own button", async () => {
    render(
      <Harness
        start={[
          { key: "A", value: "1" },
          { key: "B", value: "2" },
        ]}
      />,
    );
    await userEvent.click(screen.getByTestId("conn-add-value"));
    expect(screen.getAllByTestId("conn-value")).toHaveLength(3);
    await userEvent.click(screen.getByRole("button", { name: "Remove A" }));
    expect(state().rows).toEqual([
      { key: "B", value: "2" },
      { key: "", value: "" },
    ]);
    await userEvent.click(screen.getByRole("button", { name: "Remove this value" }));
    expect(state().rows).toEqual([{ key: "B", value: "2" }]);
  });

  test("a stored value shows that it is kept, with its last characters when known", () => {
    render(
      <Harness
        start={[
          { key: "A", value: "", hint: "9f2c" },
          { key: "B", value: "", hint: "" },
          { key: "C", value: "" },
        ]}
      />,
    );
    expect(screen.getAllByTestId("conn-secret").map((i) => i.getAttribute("placeholder"))).toEqual([
      "Kept (••••9f2c)",
      "Kept",
      "Value",
    ]);
  });

  test("letting agents see the values takes away the hosts field", async () => {
    render(<Harness />);
    await userEvent.type(screen.getByTestId("conn-hosts"), "api.stripe.com");
    await userEvent.click(screen.getByTestId("conn-plain"));
    expect(state().plain).toBe(true);
    expect(screen.queryByTestId("conn-hosts")).toBeNull();
    await userEvent.click(screen.getByTestId("conn-plain"));
    expect(screen.getByTestId<HTMLInputElement>("conn-hosts").value).toBe("api.stripe.com");
  });
});

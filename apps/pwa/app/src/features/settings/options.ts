import { plainTime } from "../../lib/format.ts";

export const quiet = ["", "21:00-07:00", "22:00-07:00", "23:00-08:00"];

const hour = (time: string) => plainTime(time).replace(/:00(?=\D)/, "");

export const quietLabel = (v: string) => (v ? v.split("-").map(hour).join(" to ") : "Off");

export const agentModes = [
  { value: "auto", label: "Work on their own" },
  { value: "ask_installs", label: "Ask for installs and deploys" },
  { value: "ask_every", label: "Ask every step" },
];

export const modeLabel = (v: string) => (agentModes.find((m) => m.value === v) ?? agentModes[0])?.label ?? "";

export const inbound = [
  { value: "accept", label: "Accept" },
  { value: "ask", label: "Ask" },
  { value: "refuse", label: "Refuse" },
];

const with1 = (values: number[], now: number) =>
  [...new Set([...values, now])].toSorted((a, b) => a - b).map(String);

export const atOnce = (now: number) => with1([1, 2, 3, 4, 5, 8], now).map((n) => ({ value: n, label: n }));

export const keySpend = (now: number) =>
  with1([0, 5, 10, 20, 50, 100], now).map((n) => ({ value: n, label: n === "0" ? "None" : `$${n}` }));

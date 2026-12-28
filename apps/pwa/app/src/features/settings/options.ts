import { plainTime } from "../../lib/format.ts";

export const quiet = ["", "21:00-07:00", "22:00-07:00", "23:00-08:00"];

const hour = (time: string) => plainTime(time).replace(/:00(?=\D)/, "");

export const quietLabel = (v: string) => (v ? v.split("-").map(hour).join(" to ") : "Off");

export const agentModes = [
  { value: "auto", label: "Work on their own" },
  { value: "ask_installs", label: "Ask before installs and deploys" },
  { value: "ask_every", label: "Ask before every step" },
];

export const modeLabel = (v: string) => (agentModes.find((m) => m.value === v) ?? agentModes[0])?.label ?? "";

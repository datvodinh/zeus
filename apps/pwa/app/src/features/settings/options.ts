const hourLabel = (v: string) => {
  const h = Number(v.slice(0, 2));
  return `${h % 12 || 12}:00 ${h < 12 ? "AM" : "PM"}`;
};

export const quiet = ["", "21:00-07:00", "22:00-07:00", "23:00-08:00"];

export const quietLabel = (v: string) =>
  v
    ? v
        .split("-")
        .map((x) => hourLabel(x).replace(":00", ""))
        .join(" – ")
    : "Off";

export const agentModes = [
  { value: "auto", label: "Work on their own" },
  { value: "ask_installs", label: "Ask for installs and deploys" },
  { value: "ask_every", label: "Ask every step" },
];

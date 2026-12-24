import type { NetworkMap } from "../network/graph.ts";
import { product } from "../product.ts";
import type { SectionLink } from "../sections/Nav.tsx";
import type { StoryStep } from "../sections/Story.tsx";
import { TOOLS } from "./tools.ts";

/** Folder of this page's screens and films (public/business). The mascot art is shared with the main page. */
export const MEDIA = "business/";

export const LINKS: SectionLink[] = [
  { href: "#work", label: "What it does" },
  { href: "#night", label: "Overnight" },
  { href: "#how", label: "How it works" },
  { href: "#trust", label: "Trust" },
];

export const STEPS: StoryStep[] = [
  { title: "Say what you need.", film: "say" },
  { title: `${product} builds the team.`, film: "staff" },
  { title: "They ask only when it matters.", film: "ask" },
  { title: "Watch the work happen.", film: "see" },
  { title: "Approve from anywhere.", film: "inbox" },
];

export const WALL = [
  ["projects", "chat", "newSchedule", "phrase", "artifact"],
  ["inbox", "live", "agenda", "threadDone", "chatChoice"],
  ["lock", "thread", "mochiPicker", "threads", "files"],
  ["chatReport", "threadPlan", "chatFiles", "control", "schedule"],
  ["home", "account", "table", "machines", "welcome"],
  ["agents", "chatWorking", "search", "file", "machine"],
];

/** The map of a business: the product in the middle, a team at every other hub, a tool on every tile. */
export const MAP: NetworkMap = {
  teams: [product, "Finance", "Marketing", "Sales", "Support", "Operations", "Hiring", "Product", "Legal"],
  tools: TOOLS,
  faces: [
    { color: "clear" },
    { color: "mint", hat: "top-hat" },
    { color: "coral", hat: "party-hat" },
    { color: "sky", hat: "cap" },
    { color: "rose", hat: "headphones" },
    { color: "honey", hat: "hard-hat" },
    { color: "grape", hat: "glasses" },
    { color: "sky", hat: "wizard" },
    { color: "mint", hat: "graduate" },
  ],
};

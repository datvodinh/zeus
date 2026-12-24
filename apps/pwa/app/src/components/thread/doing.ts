import type { ThreadVm } from "@app/client";
import type { Work } from "../glass/index.ts";

const kinds: [Work, RegExp][] = [
  ["wait", /^wait/i],
  ["send", /^(push|sen[dt]|ship|pay|paid|tell|told|start|merg|post|deploy|releas)/i],
  ["screen", /^(right-click|double-click|click|typ|scroll|press|using)/i],
  ["search", /^(search|look|find|found|fetch|list)/i],
  ["read", /^(read|open|check|match|compar|review)/i],
  ["write", /^(writ|wrote|draft|cut|trim|rewr|prepar|edit|chang|updat|show|report|creat|add|fix|mak)/i],
  ["think", /^(think|thought|plan|pick|decid)/i],
];

export function workIn(words: string): Work {
  const said = words.trim();
  return kinds.find(([, r]) => r.test(said))?.[0] ?? "run";
}

export function workOf(t: ThreadVm): Work {
  const words = (t.planTotal > 0 && t.planStep) || t.latest;
  return words ? workIn(words) : "think";
}

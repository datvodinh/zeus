import { seededRandom } from "./math.ts";

/** A broker (hub), the phone, a computer (machine) or an agent working on a computer. */
export type NodeKind = "hub" | "phone" | "machine" | "agent";

export interface GraphNode {
  x: number;
  y: number;
  kind: NodeKind;
  parent: GraphNode | null;
  /** Seconds after the start at which the node appears. */
  t: number;
  /** Phase of its slow drift. */
  phase: number;
  /** Fill of its tile. */
  shade: string;
  /** Which mark a machine shows. A system: 0 Apple, 1 Linux, 2 Windows. On a business map, any number: a tool. */
  system: number;
  /** The name drawn under a broker: the team it stands for on a business map. Empty otherwise. */
  label: string;
  /** Which agent mark a machine's badge shows. */
  badge: number;
  /** Until when (graph time) the node is lit because it asks the phone. */
  askUntil: number;
  /** When (clock time) the node last sent a packet while under the pointer. */
  lastEmit: number;
}

export interface Graph {
  nodes: GraphNode[];
  /** Drawing scale: smaller on a narrow canvas. */
  scale: number;
}

const SHADES = ["#2a2a2d", "#3b3b3f", "#4b4b50", "#5e5e64", "#75757b", "#8e8e94", "#b5b5ba"];

function makeNode(x: number, y: number, kind: NodeKind, parent: GraphNode | null, t: number): GraphNode {
  return {
    x,
    y,
    kind,
    parent,
    t,
    phase: 0,
    shade: "",
    system: 0,
    label: "",
    badge: 0,
    askUntil: 0,
    lastEmit: 0,
  };
}

/** Brokers spread over the canvas, each joined to the nearest broker that came before it. */
function placeHubs(random: () => number, width: number, height: number, nodes: GraphNode[]): GraphNode[] {
  const count = Math.max(4, Math.min(9, Math.round((width * height) / 125000)));
  const first = makeNode(width / 2, height * 0.5, "hub", null, 0);
  first.phase = random() * 6;
  nodes.push(first);
  const placed = [first];
  for (let i = 1; i < count; i++) {
    let best = { x: 0, y: 0 };
    let bestGap = -1;
    for (let j = 0; j < 40; j++) {
      const x = width * (0.07 + random() * 0.86);
      const y = height * (0.16 + random() * 0.68);
      let gap = 1e9;
      for (const h of placed) gap = Math.min(gap, Math.hypot(h.x - x, (h.y - y) * 1.5));
      if (gap > bestGap) {
        bestGap = gap;
        best = { x, y };
      }
    }
    const hub = makeNode(best.x, best.y, "hub", null, 0);
    hub.phase = random() * 6;
    nodes.push(hub);
    placed.push(hub);
  }
  const fromFirst = (h: GraphNode) => Math.hypot(h.x - first.x, h.y - first.y);
  const hubs = [first, ...placed.slice(1).toSorted((a, b) => fromFirst(a) - fromFirst(b))];
  hubs.forEach((hub, k) => {
    if (k === 0) return;
    let nearest: GraphNode | null = null;
    let gap = 1e9;
    for (const other of hubs.slice(0, k)) {
      const d = Math.hypot(other.x - hub.x, other.y - hub.y);
      if (d < gap) {
        gap = d;
        nearest = other;
      }
    }
    hub.parent = nearest;
    hub.t = 3.1 + (k - 1) * 1.05;
  });
  return hubs;
}

/**
 * The whole network for a canvas of this size: the first broker with the phone and a few computers, then more
 * brokers, each with its own computers, and agents on some of the computers. With `teams`, it is a business map:
 * each broker carries the name of a team, and each tile a tool in place of a system.
 */
export function buildGraph(width: number, height: number, teams?: string[]): Graph {
  const random = seededRandom(7);
  const nodes: GraphNode[] = [];
  const scale = width < 700 ? 0.86 : 1.16;
  const shade = () => SHADES[Math.floor(random() * SHADES.length)] ?? "";
  const isFree = (x: number, y: number, margin: number) =>
    nodes.every((n) => (n.x - x) ** 2 + (n.y - y) ** 2 >= margin * margin);

  const hubs = placeHubs(random, width, height, nodes);
  hubs.forEach((hub, k) => {
    hub.label = teams?.[k] ?? "";
    const count = k === 0 ? 8 : 5 + Math.floor(random() * 4);
    const base = random() * 6.28;
    let made = 0;
    for (let i = 0; i < count; i++) {
      let ok = false;
      let x = 0;
      let y = 0;
      for (let j = 0; j < 8 && !ok; j++) {
        const angle = base + (i * 6.283) / count + (random() - 0.5) * 0.5;
        const radius = (62 + random() * 78) * scale;
        x = hub.x + Math.cos(angle) * radius;
        y = hub.y + Math.sin(angle) * radius * 0.92;
        ok = isFree(x, y, 40 * scale) && y > 18 && y < height - 18;
      }
      if (!ok) continue;
      const kind: NodeKind = k === 0 && made === 0 ? "phone" : "machine";
      const t = k === 0 ? (made < 3 ? 0.5 + made * 0.5 : 2 + made * 0.16) : hub.t + 0.4 + made * 0.13;
      const node = makeNode(x, y, kind, hub, t);
      node.phase = random() * 6;
      node.shade = shade();
      // The second node of the first broker is always a Mac: the opening is a phone, a MacBook and a server.
      if (teams) node.system = nodes.length * 5;
      else node.system = k === 0 && made === 1 ? 0 : Math.floor(random() * 3);
      node.badge = Math.floor(random() * 5);
      nodes.push(node);
      made++;
      if (kind !== "machine" || random() >= 0.5) continue;
      const agents = 1 + (random() < 0.35 ? 1 : 0);
      const outward = Math.atan2(y - hub.y, x - hub.x);
      for (let z = 0; z < agents; z++) {
        const angle = outward + (random() - 0.5) * 1.5;
        const radius = (38 + random() * 26) * scale;
        const ax = x + Math.cos(angle) * radius;
        const ay = y + Math.sin(angle) * radius;
        if (!isFree(ax, ay, 28 * scale)) continue;
        const agent = makeNode(ax, ay, "agent", node, node.t + 0.6 + z * 0.25);
        agent.phase = random() * 6;
        agent.shade = shade();
        random(); // Keeps the sequence of the generator, and so the layout, as first drawn.
        nodes.push(agent);
      }
    }
  });
  return { nodes, scale };
}

/** Where a node is at graph time `t`: its place plus a slow drift. */
export function positionOf(node: GraphNode, t: number): [number, number] {
  return [node.x + Math.sin(t * 0.6 + node.phase) * 2.4, node.y + Math.cos(t * 0.5 + node.phase * 1.3) * 2.4];
}

/** The nodes a packet passes from `from` to `to`: up to the broker they share, then down. */
export function routeBetween(from: GraphNode, to: GraphNode): GraphNode[] {
  const up: GraphNode[] = [];
  for (let n: GraphNode | null = from; n; n = n.parent) up.push(n);
  const down: GraphNode[] = [];
  let meet: GraphNode | null = to;
  while (meet && !up.includes(meet)) {
    down.push(meet);
    meet = meet.parent;
  }
  if (!meet) return [];
  return [...up.slice(0, up.indexOf(meet) + 1), ...down.toReversed()];
}

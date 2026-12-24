import { BROKERS, type HubFace, Hubs } from "./hubs.ts";
import { buildGraph, type Graph, type GraphNode, positionOf } from "./layout.ts";
import { makeLogos } from "./logos.ts";
import { clamp01, easeOutBack, easeOutCubic } from "./math.ts";
import { Traffic } from "./packets.ts";
import { paintLabel, paintNode } from "./paint.ts";

export interface NetworkParts {
  /** The element that sizes the canvas and takes the pointer. */
  box: HTMLElement;
  canvas: HTMLCanvasElement;
  /** The counters above the graph: computers and brokers on screen. */
  machines: HTMLElement;
  brokers: HTMLElement;
  /** Draw the finished network once instead of animating it. */
  still: boolean;
  /** Draws a business in place of computers: teams joined through the mascot, each with the tools it uses. */
  map?: NetworkMap;
}

export interface NetworkMap {
  /** The name under each broker, the middle one first. */
  teams: string[];
  /** The path of each tool's mark, on a 24 by 24 grid. Tiles show them in turn in place of the systems. */
  tools: string[];
  faces: HubFace[];
}

const pick = <T>(items: T[]): T | undefined => items[Math.floor(Math.random() * items.length)];

/**
 * The network graph: it starts as a phone, a Mac and a server on one broker, then computers and brokers join
 * with dotted links, and packets travel between computers through the brokers. A computer turns white when it
 * asks the phone. Runs only while the graph is on screen. Returns the function that stops it.
 */
export function startNetwork(parts: NetworkParts): () => void {
  const { box, canvas, machines, brokers, still, map } = parts;
  const ctx = canvas.getContext("2d");
  if (!ctx) return () => {};

  const logos = makeLogos(map?.tools);
  const traffic = new Traffic();
  let graph: Graph = { nodes: [], scale: 1 };
  let width = 0;
  let height = 0;
  let ratio = 1;
  let startedAt: number | null = null;
  let onScreen = false;
  let hover: GraphNode | null = null;
  let lastEmit = 0;
  let frame = 0;
  let resizeTimer = 0;
  let drawnAt = 0;
  const redrawStill = () => {
    if (still) frame = requestAnimationFrame(draw);
  };
  const hubs = new Hubs(map?.faces ?? BROKERS, redrawStill);

  const resize = () => {
    const rect = box.getBoundingClientRect();
    ratio = Math.min(2, window.devicePixelRatio || 1);
    width = rect.width;
    height = rect.height;
    canvas.width = width * ratio;
    canvas.height = height * ratio;
    canvas.style.width = `${width}px`;
    canvas.style.height = `${height}px`;
    graph = buildGraph(width, height, map?.teams);
    hubs.seat(graph.nodes, graph.scale, ratio);
  };

  const paintLinks = (t: number) => {
    ctx.lineCap = "round";
    ctx.setLineDash([0.1, 7.5]);
    for (const node of graph.nodes) {
      if (!node.parent) continue;
      const grown = (t - node.t + 0.3) / 0.6;
      if (grown <= 0) continue;
      const from = positionOf(node.parent, t);
      const to = positionOf(node, t);
      const e = easeOutCubic(grown);
      const trunk = node.kind === "hub";
      ctx.lineWidth = trunk ? 2.4 : 1.9;
      ctx.strokeStyle = trunk ? "rgb(255 255 255/.42)" : "rgb(255 255 255/.2)";
      ctx.beginPath();
      ctx.moveTo(from[0], from[1]);
      ctx.lineTo(from[0] + (to[0] - from[0]) * e, from[1] + (to[1] - from[1]) * e);
      ctx.stroke();
    }
    ctx.setLineDash([]);
  };

  /** Sends new packets between the nodes on screen, and now and then has a computer ask the phone. */
  const emit = (t: number, now: number) => {
    const live = graph.nodes.filter((n) => t > n.t + 0.6 && n.kind !== "hub");
    if (live.length <= 2) return;
    if (!still && now - lastEmit > Math.max(70, 620 - live.length * 7)) {
      lastEmit = now;
      const from = pick(live);
      const to = pick(live);
      if (from && to && from !== to) traffic.send(from, to);
      if (Math.random() < 0.035 && t > 4) {
        const asker = pick(live);
        const phone = graph.nodes.find((n) => n.kind === "phone") ?? graph.nodes[0];
        if (asker?.kind === "machine" && phone) {
          asker.askUntil = t + 3.2;
          if (asker.parent) asker.parent.askUntil = t + 3.2;
          traffic.send(asker, phone, true);
        }
      }
    }
    if (hover && now - hover.lastEmit > 220) {
      hover.lastEmit = now;
      const to = pick(live);
      if (to) traffic.send(hover, to, true);
    }
  };

  const paintNodes = (t: number) => {
    let machineCount = 0;
    let brokerCount = 0;
    const paint = (node: GraphNode) => {
      const shown = (t - node.t) / 0.55;
      if (shown <= 0) return;
      const [x, y] = positionOf(node, t);
      const lit = node === hover || node.askUntil > t;
      if (node.kind === "hub") {
        hubs.paint(ctx, node, { x, y, scale: easeOutBack(shown) });
        brokerCount++;
        return;
      }
      paintNode(ctx, node, { x, y, scale: easeOutBack(shown) * graph.scale, lit, logos });
      if (node.kind === "machine") machineCount++;
    };
    for (const node of graph.nodes) if (node.kind === "agent") paint(node);
    for (const node of graph.nodes) if (node.kind !== "agent" && node.kind !== "hub") paint(node);
    for (const node of graph.nodes) if (node.kind === "hub") paint(node);
    for (const node of graph.nodes) {
      const shown = (t - node.t) / 0.55;
      if (shown <= 0 || node.label === "") continue;
      const [x, y] = positionOf(node, t);
      ctx.globalAlpha = clamp01(shown);
      paintLabel(ctx, node.label, { x, y, scale: graph.scale });
      ctx.globalAlpha = 1;
    }
    if (machines.textContent !== String(machineCount)) machines.textContent = String(machineCount);
    if (brokers.textContent !== String(brokerCount)) brokers.textContent = String(brokerCount);
  };

  const draw = (now: number) => {
    if (onScreen && !document.hidden) {
      startedAt ??= now;
      const t = still ? 99 : (now - startedAt) / 1000;
      ctx.setTransform(ratio, 0, 0, ratio, 0, 0);
      ctx.clearRect(0, 0, width, height);
      paintLinks(t);
      emit(t, now);
      traffic.paintPackets(ctx, t);
      traffic.paintRings(ctx, t, graph.scale);
      hubs.beat(t, Math.min(0.05, (now - drawnAt) / 1000), hover, still);
      drawnAt = now;
      paintNodes(t);
      if (still) return;
    }
    frame = requestAnimationFrame(draw);
  };

  const onResize = () => {
    clearTimeout(resizeTimer);
    resizeTimer = window.setTimeout(() => {
      if (Math.abs(box.getBoundingClientRect().width - width) <= 2) return;
      resize();
      redrawStill();
    }, 150);
  };
  const onPointerMove = (event: PointerEvent) => {
    if (startedAt === null) return;
    const rect = box.getBoundingClientRect();
    const x = event.clientX - rect.left;
    const y = event.clientY - rect.top;
    const t = (performance.now() - startedAt) / 1000;
    let nearest: GraphNode | null = null;
    let gap = 60 * 60;
    for (const node of graph.nodes) {
      if (t < node.t + 0.6) continue;
      const d = (node.x - x) ** 2 + (node.y - y) ** 2;
      if (d < gap) {
        gap = d;
        nearest = node;
      }
    }
    hover = nearest;
  };
  const onPointerLeave = () => {
    hover = null;
  };

  resize();
  const seen = new IntersectionObserver(
    (entries) => {
      onScreen = entries[0]?.isIntersecting ?? false;
      if (onScreen) redrawStill();
    },
    { threshold: 0.25 },
  );
  seen.observe(box);
  window.addEventListener("resize", onResize);
  box.addEventListener("pointermove", onPointerMove);
  box.addEventListener("pointerleave", onPointerLeave);
  frame = requestAnimationFrame(draw);

  return () => {
    cancelAnimationFrame(frame);
    clearTimeout(resizeTimer);
    seen.disconnect();
    hubs.stop();
    window.removeEventListener("resize", onResize);
    box.removeEventListener("pointermove", onPointerMove);
    box.removeEventListener("pointerleave", onPointerLeave);
  };
}

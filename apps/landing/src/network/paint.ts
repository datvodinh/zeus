import type { GraphNode } from "./layout.ts";
import type { Logos } from "./logos.ts";

const TAU = 6.283;
const INK = "#131315";

function roundRect(ctx: CanvasRenderingContext2D, x: number, y: number, w: number, h: number, r: number) {
  ctx.beginPath();
  ctx.moveTo(x + r, y);
  ctx.arcTo(x + w, y, x + w, y + h, r);
  ctx.arcTo(x + w, y + h, x, y + h, r);
  ctx.arcTo(x, y + h, x, y, r);
  ctx.arcTo(x, y, x + w, y, r);
  ctx.closePath();
}

/** A 24 by 24 mark, drawn at `[x, y, scale]` from its top left corner. */
function mark(
  ctx: CanvasRenderingContext2D,
  path: Path2D | undefined,
  at: [number, number, number],
  rule: CanvasFillRule = "nonzero",
) {
  const [x, y, scale] = at;
  if (!path) return;
  ctx.save();
  ctx.translate(x, y);
  ctx.scale(scale, scale);
  ctx.fill(path, rule);
  ctx.restore();
}

/** A broker: the mascot in a white ring. */
function paintHub(ctx: CanvasRenderingContext2D, mascot: HTMLImageElement) {
  ctx.scale(1.45, 1.45);
  ctx.beginPath();
  ctx.arc(0, 0, 21, 0, TAU);
  ctx.fillStyle = "#fafafa";
  ctx.fill();
  ctx.beginPath();
  ctx.arc(0, 0, 18.2, 0, TAU);
  ctx.fillStyle = "#2f2f33";
  ctx.fill();
  if (mascot.complete && mascot.naturalWidth > 0) {
    ctx.save();
    ctx.clip();
    ctx.drawImage(mascot, -18.2, -18.2, 36.4, 36.4);
    ctx.restore();
  }
}

/** The phone: an iPhone with its side buttons, Dynamic Island, a short chat and the home bar. */
function paintPhone(ctx: CanvasRenderingContext2D) {
  const pill = (x: number, y: number, w: number, h: number, r: number, fill: string) => {
    roundRect(ctx, x, y, w, h, r);
    ctx.fillStyle = fill;
    ctx.fill();
  };
  ctx.scale(1.22, 1.22);
  ctx.fillStyle = "#8e8e96";
  ctx.fillRect(10.4, -8, 1.3, 7);
  ctx.fillRect(-11.7, -10, 1.3, 3.4);
  ctx.fillRect(-11.7, -5, 1.3, 5);
  pill(-11, -22, 22, 44, 7, "#fafafa");
  pill(-9.6, -20.6, 19.2, 41.2, 5.8, "#1b1b1e");
  pill(-3.6, -18.6, 7.2, 2.9, 1.45, "#000");
  pill(-7, -11, 9, 3.4, 1.7, "#3a3a40");
  pill(-7, -5.6, 12, 3.4, 1.7, "#3a3a40");
  pill(-2, 1.2, 9, 3.4, 1.7, "#fafafa");
  pill(-7.2, 11.6, 14.4, 4.6, 2.3, "#2c2c31");
  pill(-3.4, 17.9, 6.8, 1, 0.5, "#fafafa");
}

/**
 * A computer: a tile with the mark of its system, and a badge with the mark of the agent it runs. On a business
 * map the tile is larger and carries the mark of a tool.
 */
function paintMachine(ctx: CanvasRenderingContext2D, node: GraphNode, lit: boolean, logos: Logos) {
  const tool = logos.tools[node.system % logos.tools.length];
  if (tool) ctx.scale(1.22, 1.22);
  roundRect(ctx, -12, -12, 24, 24, 7.5);
  ctx.fillStyle = lit ? "#fafafa" : node.shade;
  ctx.fill();
  ctx.fillStyle = lit ? INK : tool ? "rgb(19 19 21/.88)" : "rgb(19 19 21/.86)";
  if (tool) mark(ctx, tool, [-7.4, -7.4, 0.617]);
  else if (node.system === 0) mark(ctx, logos.apple, [-7.4, -8.1, 0.62]);
  else if (node.system === 1) mark(ctx, logos.linux, [-7.8, -7.8, 0.65]);
  else mark(ctx, logos.windows, [-6.4, -6.4, 0.533]);
  ctx.beginPath();
  ctx.arc(11.5, -11.5, 7.4, 0, TAU);
  ctx.fillStyle = "#161618";
  ctx.fill();
  ctx.lineWidth = 1.2;
  ctx.strokeStyle = "#4a4a52";
  ctx.stroke();
  ctx.fillStyle = "#f1f1f4";
  mark(ctx, logos.agents[node.badge % 5], [6.9, -16.1, 0.383], "evenodd");
}

/** An agent on a computer: a small disc with the agent's mark. */
function paintAgent(ctx: CanvasRenderingContext2D, node: GraphNode, lit: boolean, logos: Logos) {
  ctx.beginPath();
  ctx.arc(0, 0, 9, 0, TAU);
  ctx.fillStyle = lit ? "#fafafa" : node.shade;
  ctx.fill();
  ctx.fillStyle = lit ? INK : "rgb(19 19 21/.88)";
  mark(ctx, logos.agents[Math.floor(node.phase * 997) % 5], [-5.6, -5.6, 0.467], "evenodd");
}

export interface NodePaint {
  x: number;
  y: number;
  scale: number;
  /** Lit white: under the pointer, or asking the phone. */
  lit: boolean;
  logos: Logos;
  mascot: HTMLImageElement;
}

export function paintNode(ctx: CanvasRenderingContext2D, node: GraphNode, paint: NodePaint) {
  ctx.save();
  ctx.translate(paint.x, paint.y);
  ctx.scale(paint.scale, paint.scale);
  if (node.kind === "hub") paintHub(ctx, paint.mascot);
  else if (node.kind === "phone") paintPhone(ctx);
  else if (node.kind === "machine") paintMachine(ctx, node, paint.lit, paint.logos);
  else paintAgent(ctx, node, paint.lit, paint.logos);
  ctx.restore();
}

/** The name of a team under its broker, on a business map. Drawn over the nodes, so a tile never hides it. */
export function paintLabel(
  ctx: CanvasRenderingContext2D,
  text: string,
  at: { x: number; y: number; scale: number },
) {
  const y = at.y + 49 * at.scale;
  ctx.font = `600 ${Math.round(13.5 * at.scale)}px Geist,system-ui,sans-serif`;
  ctx.textAlign = "center";
  ctx.lineJoin = "round";
  ctx.lineWidth = 5;
  ctx.strokeStyle = INK;
  ctx.strokeText(text, at.x, y);
  ctx.fillStyle = "#fafafa";
  ctx.fillText(text, at.x, y);
}

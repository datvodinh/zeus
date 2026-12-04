import { type GraphNode, positionOf, routeBetween } from "./layout.ts";

/** A message travelling along the links, one hop at a time. */
interface Packet {
  route: GraphNode[];
  hop: number;
  /** Progress along the current hop, 0 to 1. */
  u: number;
  big: boolean;
}

/** The ring that spreads from a node when a packet arrives. */
interface Ring {
  node: GraphNode;
  t: number;
}

const TAU = 6.283;

/** The packets on the wires and the rings they leave where they land. */
export class Traffic {
  private packets: Packet[] = [];
  private rings: Ring[] = [];

  send(from: GraphNode, to: GraphNode, big = false) {
    const route = routeBetween(from, to);
    if (route.length >= 2) this.packets.push({ route, hop: 0, u: 0, big });
  }

  clear() {
    this.packets = [];
    this.rings = [];
  }

  /** Moves every packet one frame on and draws it with a short tail. */
  paintPackets(ctx: CanvasRenderingContext2D, t: number) {
    for (let i = this.packets.length - 1; i >= 0; i--) {
      const packet = this.packets[i];
      if (!packet) continue;
      let ends = this.hopEnds(packet, t);
      if (!ends) continue;
      const length = Math.hypot(ends[1][0] - ends[0][0], ends[1][1] - ends[0][1]) || 1;
      packet.u += (packet.big ? 5.2 : 4.2) / length;
      if (packet.u >= 1) {
        packet.hop++;
        packet.u = 0;
        if (packet.hop >= packet.route.length - 1) {
          const last = packet.route.at(-1);
          if (last) this.rings.push({ node: last, t });
          this.packets.splice(i, 1);
          continue;
        }
        ends = this.hopEnds(packet, t);
        if (!ends) continue;
      }
      const [from, to] = ends;
      for (let z = 0; z < 4; z++) {
        const u = Math.max(0, packet.u - z * 0.06);
        ctx.beginPath();
        ctx.arc(
          from[0] + (to[0] - from[0]) * u,
          from[1] + (to[1] - from[1]) * u,
          (packet.big ? 3.4 : 2.4) - z * 0.45,
          0,
          TAU,
        );
        ctx.fillStyle = `rgb(250 250 250/${(packet.big ? 1 : 0.85) * (1 - z * 0.24)})`;
        ctx.fill();
      }
    }
    if (this.packets.length > 90) this.packets.splice(0, this.packets.length - 90);
  }

  paintRings(ctx: CanvasRenderingContext2D, t: number, scale: number) {
    for (let i = this.rings.length - 1; i >= 0; i--) {
      const ring = this.rings[i];
      if (!ring) continue;
      const u = (t - ring.t) / 0.7;
      if (u >= 1) {
        this.rings.splice(i, 1);
        continue;
      }
      const [x, y] = positionOf(ring.node, t);
      ctx.beginPath();
      ctx.arc(x, y, (14 + u * 16) * scale, 0, TAU);
      ctx.strokeStyle = `rgb(250 250 250/${0.5 * (1 - u)})`;
      ctx.lineWidth = 1.5;
      ctx.stroke();
    }
  }

  private hopEnds(packet: Packet, t: number): [[number, number], [number, number]] | null {
    const from = packet.route[packet.hop];
    const to = packet.route[packet.hop + 1];
    return from && to ? [positionOf(from, t), positionOf(to, t)] : null;
  }
}

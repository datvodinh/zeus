import CoreFFI
import DesignSystem
import SwiftUI

/// A diagram as the core laid it out, the same on every app: boxes, decisions and the arrows between them, at the
/// app's own size, shrunk to the width it gets down to three quarters and scrolled sideways past that.
struct ArtifactDiagram: View {
    let d: DiagramVm
    let marks: ArtifactMarks
    @State private var width: CGFloat = 0

    private var k: CGFloat { width > 0 ? min(1, max(0.75, width / max(1, d.width))) : 1 }

    var body: some View {
        ScrollView(.horizontal, showsIndicators: false) {
            sheet
                .scaleEffect(k, anchor: .topLeading)
                .frame(width: d.width * k, height: d.height * k, alignment: .topLeading)
                .overlay(alignment: .topLeading) { pins }
                .frame(minWidth: width)
        }
        .scrollDisabled(d.width * k <= width)
        .onGeometryChange(for: CGFloat.self) {
            $0.size.width
        } action: {
            width = $0
        }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("diagram")
    }

    private var sheet: some View {
        ZStack(alignment: .topLeading) {
            Canvas { ctx, _ in
                for e in d.edges {
                    guard let line = DiagramLine(e.points) else { continue }
                    ctx.stroke(line.path, with: .color(Theme.text3), lineWidth: 1.5)
                    ctx.fill(line.tip, with: .color(Theme.text3))
                }
            }
            ForEach(d.nodes, id: \.id) { n in
                DiagramBox(n: n, picking: marks.picking)
                    .frame(width: n.w, height: n.h)
                    .overlay {
                        if marks.picking {
                            Button {
                                marks.pick(ArtifactAnchor(anchor: n.anchor, label: n.label))
                            } label: {
                                Color.clear.contentShape(Rectangle())
                            }
                            .buttonStyle(.plain)
                            .accessibilityLabel("Comment on \(n.label)")
                            .accessibilityIdentifier("artifact-pick")
                        }
                    }
                    .position(x: n.x + n.w / 2, y: n.y + n.h / 2)
            }
            Canvas { ctx, _ in
                for e in d.edges where !e.label.isEmpty {
                    guard let at = e.labelAt else { continue }
                    let w = CGFloat(e.label.count) * 6.4 + 12
                    ctx.fill(Path(roundedRect: CGRect(x: at.x - w / 2, y: at.y - 9, width: w, height: 18), cornerRadius: 5), with: .color(Theme.bg))
                    ctx.draw(Text(e.label).font(.system(size: 12, weight: .medium)).foregroundStyle(Theme.text2), at: CGPoint(x: at.x, y: at.y))
                }
            }
            .allowsHitTesting(false)
            .accessibilityHidden(true)
        }
        .frame(width: d.width, height: d.height, alignment: .topLeading)
    }

    /// Each box's pin on its top corner, at the size the app draws pins whatever the diagram's scale.
    private var pins: some View {
        ForEach(d.nodes.filter { marks.pins[$0.anchor] != nil }, id: \.id) { n in
            marks.pin(n.anchor).position(x: (n.x + n.w) * k - 4, y: n.y * k + 2)
        }
    }
}

/// One box: a rounded box, or a diamond for a decision, with its words in the lines the core wrapped them to. In
/// comment mode its edge is dashed, as a touch screen has no hover to show it takes a comment.
private struct DiagramBox: View {
    let n: DiagramNodeVm
    let picking: Bool

    var body: some View {
        let dash = StrokeStyle(lineWidth: n.shape == "diamond" ? 1.5 : 1, dash: picking ? [5, 4] : [])
        ZStack {
            if n.shape == "diamond" {
                Diamond().fill(Theme.bg)
                Diamond().stroke(Theme.text, style: dash)
            } else {
                RoundedRectangle(cornerRadius: n.radius, style: .continuous).fill(Theme.bg2)
                RoundedRectangle(cornerRadius: n.radius, style: .continuous).strokeBorder(Theme.sep, style: dash)
            }
            VStack(spacing: 0) {
                ForEach(Array((n.lines.isEmpty ? [n.label] : n.lines).enumerated()), id: \.offset) { _, l in
                    Text(l).font(.system(size: 13, weight: .semibold)).foregroundStyle(Theme.text).frame(height: 18)
                }
            }
            .accessibilityElement(children: .combine)
        }
    }
}

private struct Diamond: Shape {
    func path(in r: CGRect) -> Path {
        var p = Path()
        p.move(to: CGPoint(x: r.midX, y: r.minY))
        p.addLine(to: CGPoint(x: r.maxX, y: r.midY))
        p.addLine(to: CGPoint(x: r.midX, y: r.maxY))
        p.addLine(to: CGPoint(x: r.minX, y: r.midY))
        p.closeSubpath()
        return p
    }
}

/// An arrow: the line with round bends, stopped where its head starts, and the head.
struct DiagramLine {
    let path: Path
    let tip: Path

    private static let long: CGFloat = 7
    private static let half: CGFloat = 4.5
    private static let bend: CGFloat = 6

    init?(_ points: [PointVm]) {
        let pts = points.map { CGPoint(x: $0.x, y: $0.y) }
        guard pts.count >= 2, let last = pts.last else { return nil }
        let u = Self.unit(pts[pts.count - 2], last)
        let end = CGPoint(x: last.x - u.dx * Self.long, y: last.y - u.dy * Self.long)
        let run = Array(pts.dropLast()) + [end]
        var p = Path()
        p.move(to: run[0])
        for i in 1..<max(1, run.count - 1) {
            let (a, at, b) = (run[i - 1], run[i], run[i + 1])
            let u1 = Self.unit(a, at)
            let u2 = Self.unit(at, b)
            let r = min(Self.bend, u1.n / 2, u2.n / 2)
            p.addLine(to: CGPoint(x: at.x - u1.dx * r, y: at.y - u1.dy * r))
            p.addQuadCurve(to: CGPoint(x: at.x + u2.dx * r, y: at.y + u2.dy * r), control: at)
        }
        p.addLine(to: end)
        var t = Path()
        t.move(to: last)
        t.addLine(to: CGPoint(x: end.x - u.dy * Self.half, y: end.y + u.dx * Self.half))
        t.addLine(to: CGPoint(x: end.x + u.dy * Self.half, y: end.y - u.dx * Self.half))
        t.closeSubpath()
        path = p
        tip = t
    }

    private static func unit(_ a: CGPoint, _ b: CGPoint) -> (dx: CGFloat, dy: CGFloat, n: CGFloat) {
        let n = hypot(b.x - a.x, b.y - a.y)
        let m = n == 0 ? 1 : n
        return ((b.x - a.x) / m, (b.y - a.y) / m, m)
    }
}

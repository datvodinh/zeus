import CoreFFI
import DesignSystem
import SwiftUI

struct ArtifactDiagram: View {
    let d: DiagramVm
    var whole = false
    var parts = Parts()
    @State private var width: CGFloat = 0

    private var k: CGFloat {
        guard width > 0 else { return 1 }
        return min(1, max(whole ? 0.05 : 0.75, width / max(1, d.width)))
    }

    var body: some View {
        ScrollView(.horizontal, showsIndicators: false) {
            sheet
                .scaleEffect(k, anchor: .topLeading)
                .frame(width: d.width * k, height: d.height * k, alignment: .topLeading)
                .frame(minWidth: width)
        }
        .scrollDisabled(whole || d.width * k <= width)
        .scrollClipDisabled(whole || d.width * k <= width)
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
            .accessibilityHidden(true)
            ForEach(d.nodes, id: \.id) { n in
                Part(parts: parts, anchor: n.anchor, label: n.label, shift: CGSize(width: 12, height: -12)) {
                    if let comment = parts.comment {
                        Button {
                            comment(n.anchor, n.label)
                        } label: {
                            DiagramBox(n: n)
                        }
                        .buttonStyle(.press)
                        .accessibilityLabel("Comment on \(n.label)")
                        .accessibilityIdentifier("artifact-pick")
                    } else {
                        DiagramBox(n: n)
                    }
                }
                .frame(width: n.w, height: n.h)
                .position(x: n.x + n.w / 2, y: n.y + n.h / 2)
            }
            ForEach(Array(d.edges.enumerated()), id: \.offset) { _, e in
                if !e.label.isEmpty, let at = e.labelAt { EdgeLabel(words: e.label).position(x: at.x, y: at.y) }
            }
        }
        .frame(width: d.width, height: d.height, alignment: .topLeading)
    }
}

private struct EdgeLabel: View {
    @Environment(\.onPaper) private var onPaper
    @Environment(\.ground) private var ground
    let words: String

    var body: some View {
        Text(words)
            .font(.system(size: 12, weight: .medium))
            .foregroundStyle(Theme.text2)
            .fixedSize()
            .padding(.horizontal, 6)
            .frame(height: 18)
            .background(onPaper ? Theme.paper : ground == .pane ? Theme.bg4 : Theme.bg2, in: Theme.rounded(5))
    }
}

private struct DiagramBox: View {
    let n: DiagramNodeVm
    @State private var over = false

    var body: some View {
        ZStack {
            if n.shape == "diamond" {
                Diamond().stroke(Theme.text, lineWidth: over ? 2 : 1.5)
            } else {
                Theme.rounded(n.radius).fill(Theme.fill)
                Theme.rounded(n.radius).strokeBorder(over ? Theme.text : Theme.sep, lineWidth: over ? 2 : 1)
            }
            VStack(spacing: 0) {
                ForEach(Array((n.lines.isEmpty ? [n.label] : n.lines).enumerated()), id: \.offset) { _, line in
                    Text(line).font(.system(size: 13, weight: .semibold)).foregroundStyle(Theme.text).fixedSize().frame(height: 18)
                }
            }
            .accessibilityElement(children: .combine)
        }
        .contentShape(Rectangle())
        .onHover { over = $0 && Kit.pointer }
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

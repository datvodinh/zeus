import CoreFFI
import DesignSystem
import SwiftUI

struct ArtifactChart: View {
    let c: ChartVm
    var fill = false
    @State private var width: CGFloat = 360

    private var pie: Bool { c.kind == "pie" }

    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            if !pie && named.count > 1 { ChartLegend(items: named) }
            if pie {
                HStack(spacing: 20) {
                    ChartPie(c: c)
                        .aspectRatio(1, contentMode: .fit)
                        .frame(maxWidth: fill ? .infinity : min(240, max(120, width * 0.42)))
                    ChartLegend(items: slices, column: true)
                }
            } else if fill {
                ChartPlot(c: c)
            } else {
                ChartPlot(c: c).frame(height: min(320, max(180, width * 0.5)))
            }
        }
        .frame(maxWidth: .infinity, maxHeight: fill ? .infinity : nil, alignment: .topLeading)
        .onGeometryChange(for: CGFloat.self) {
            $0.size.width
        } action: {
            width = $0
        }
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(c.title.isEmpty ? "Chart" : c.title)
        .accessibilityValue(ChartWords.values(c))
        .accessibilityIdentifier("chart")
    }

    private var named: [ChartLegend.Item] {
        c.series.filter { !$0.name.isEmpty }.map { ChartLegend.Item(name: $0.name, shade: Int($0.shade)) }
    }

    private var slices: [ChartLegend.Item] {
        let shown = c.series.first?.shown ?? []
        return c.labels.enumerated().map { i, l in ChartLegend.Item(name: l, shade: i % 6 + 1, value: i < shown.count ? shown[i] : "") }
    }
}

enum ChartWords {
    static func values(_ c: ChartVm) -> String {
        c.labels.enumerated().map { i, l in
            let vs = c.series.compactMap { s -> String? in
                guard i < s.shown.count, !s.shown[i].isEmpty else { return nil }
                return s.name.isEmpty ? s.shown[i] : "\(s.name) \(s.shown[i])"
            }
            return ([l] + vs).joined(separator: " ")
        }
        .joined(separator: ", ")
    }

    static func shade(_ n: Int) -> Color { Theme.chart[(max(n, 1) - 1) % Theme.chart.count] }
}

struct ChartLegend: View {
    struct Item: Hashable {
        let name: String
        let shade: Int
        var value = ""
    }

    let items: [Item]
    var column = false

    var body: some View {
        if column {
            VStack(alignment: .leading, spacing: 6) { rows }
        } else {
            Wrap(spacing: 14) { rows }
        }
    }

    private var rows: some View {
        ForEach(Array(items.enumerated()), id: \.offset) { _, it in
            HStack(spacing: 6) {
                RoundedRectangle(cornerRadius: 3, style: .continuous).fill(ChartWords.shade(it.shade)).frame(width: 10, height: 10)
                Text(it.name).font(.system(size: 13, weight: .medium)).foregroundStyle(Theme.text2).lineLimit(1)
                if !it.value.isEmpty { Text(it.value).font(.system(size: 13, weight: .semibold)).monospacedDigit().foregroundStyle(Theme.text) }
            }
        }
    }
}

private struct ChartPlot: View {
    let c: ChartVm

    var body: some View {
        Canvas { ctx, size in
            let tick = { (s: String) in Text(s).font(.system(size: 12, weight: .medium)).foregroundStyle(Theme.text3) }
            let widest = c.ticks.map { ctx.resolve(tick($0.label)).measure(in: size).width }.max() ?? 8
            let f = ChartFrame(c: c, size: size, left: ceil(widest) + 10)
            for t in c.ticks {
                var line = Path()
                line.move(to: CGPoint(x: f.left, y: f.y(t.value)))
                line.addLine(to: CGPoint(x: size.width - f.right, y: f.y(t.value)))
                ctx.stroke(line, with: .color(t.value == 0 ? Theme.off : Theme.sep), lineWidth: 1)
                ctx.draw(tick(t.label), at: CGPoint(x: f.left - 8, y: f.y(t.value)), anchor: .trailing)
            }
            if c.kind == "bar" { bars(ctx, f) } else { lines(ctx, f) }
            let every = max(1, Int(ceil(min(f.widestLabel, 96) / f.slot)))
            for (i, l) in c.labels.enumerated() where i.isMultiple(of: every) {
                let fit = ChartFrame.fit(l, f.slot * CGFloat(every) - 6)
                ctx.draw(tick(fit), at: CGPoint(x: f.x(i), y: size.height - 3), anchor: .bottom)
            }
        }
    }

    private func bars(_ ctx: GraphicsContext, _ f: ChartFrame) {
        let n = c.series.count
        let group = f.slot * (c.stacked || n == 1 ? 0.6 : 0.78)
        let bw = c.stacked ? group : max(1, (group - CGFloat(n - 1) * 2) / CGFloat(n))
        let r = min(3, bw / 2)
        for i in c.labels.indices {
            var up = 0.0
            var down = 0.0
            for (k, s) in c.series.enumerated() {
                guard i < s.values.count, let v = s.values[i] else { continue }
                var from = 0.0
                var to = v
                if c.stacked && v >= 0 {
                    (from, to) = (up, up + v)
                    up += v
                } else if c.stacked {
                    (from, to) = (down, down + v)
                    down += v
                }
                let top = f.y(max(from, to))
                let left = f.x(i) - group / 2 + (c.stacked ? 0 : CGFloat(k) * (bw + 2))
                let rect = CGRect(x: left, y: top, width: bw, height: max(0.5, f.y(min(from, to)) - top))
                ctx.fill(Path(roundedRect: rect, cornerRadius: r, style: .continuous), with: .color(ChartWords.shade(Int(s.shade))))
            }
        }
    }

    private func lines(_ ctx: GraphicsContext, _ f: ChartFrame) {
        var base = c.labels.map { _ in 0.0 }
        for s in c.series {
            let color = ChartWords.shade(Int(s.shade))
            for run in ChartFrame.runs(s.values, base: base, stacked: c.stacked) {
                var line = Path()
                for (j, p) in run.enumerated() {
                    let at = CGPoint(x: f.x(p.i), y: f.y(p.top))
                    if j == 0 { line.move(to: at) } else { line.addLine(to: at) }
                }
                if c.kind == "area" {
                    var area = line
                    for p in run.reversed() { area.addLine(to: CGPoint(x: f.x(p.i), y: f.y(p.floor))) }
                    area.closeSubpath()
                    ctx.fill(area, with: .color(color.opacity(0.16)))
                }
                ctx.stroke(line, with: .color(color), style: StrokeStyle(lineWidth: 2, lineCap: .round, lineJoin: .round))
                if run.count == 1, let p = run.first {
                    ctx.fill(Path(ellipseIn: CGRect(x: f.x(p.i) - 3, y: f.y(p.top) - 3, width: 6, height: 6)), with: .color(color))
                }
            }
            if c.stacked {
                for (i, v) in s.values.enumerated() where i < base.count { base[i] += v ?? 0 }
            }
        }
    }
}

struct ChartFrame {
    struct Point {
        let i: Int
        let top: Double
        let floor: Double
    }

    let c: ChartVm
    let size: CGSize
    let left: CGFloat
    let right: CGFloat = 8
    let top: CGFloat = 8
    let bottom: CGFloat = 24

    private var plot: CGSize { CGSize(width: max(1, size.width - left - right), height: max(1, size.height - top - bottom)) }
    var slot: CGFloat { plot.width / CGFloat(max(1, c.labels.count)) }
    var widestLabel: CGFloat { CGFloat(c.labels.map(\.count).max() ?? 1) * Self.charWidth + 10 }

    func y(_ v: Double) -> CGFloat {
        let span = c.yMax - c.yMin == 0 ? 1 : c.yMax - c.yMin
        return top + plot.height * CGFloat(1 - (v - c.yMin) / span)
    }

    func x(_ i: Int) -> CGFloat { left + slot * (CGFloat(i) + 0.5) }

    static let charWidth: CGFloat = 6.6

    static func fit(_ s: String, _ room: CGFloat) -> String {
        let n = max(1, Int(room / charWidth))
        return s.count <= n ? s : String(s.prefix(max(1, n - 1))) + "\u{2026}"
    }

    static func runs(_ values: [Double?], base: [Double], stacked: Bool) -> [[Point]] {
        var out: [[Point]] = []
        var run: [Point] = []
        for (i, v) in values.enumerated() {
            guard let v else {
                if !run.isEmpty { out.append(run) }
                run = []
                continue
            }
            let floor = stacked && i < base.count ? base[i] : 0
            run.append(Point(i: i, top: floor + v, floor: floor))
        }
        if !run.isEmpty { out.append(run) }
        return out
    }
}

private struct ChartPie: View {
    @Environment(\.onPaper) private var onPaper
    @Environment(\.ground) private var ground
    let c: ChartVm

    private var edge: Color { onPaper ? Theme.paper : ground == .pane ? Theme.panelTop : Theme.bg2 }

    var body: some View {
        Canvas { ctx, size in
            let values = (c.series.first?.values ?? []).map { max($0 ?? 0, 0) }
            let total = values.reduce(0, +)
            guard total > 0 else { return }
            let d = min(size.width, size.height)
            let mid = CGPoint(x: size.width / 2, y: size.height / 2)
            let r = d / 2 - 2
            var turned = -Double.pi / 2
            for (i, v) in values.enumerated() where v > 0 {
                let sweep = v / total * Double.pi * 2
                var slice = Path()
                if v == total {
                    slice.addEllipse(in: CGRect(x: mid.x - r, y: mid.y - r, width: r * 2, height: r * 2))
                } else {
                    slice.move(to: mid)
                    slice.addArc(center: mid, radius: r, startAngle: .radians(turned), endAngle: .radians(turned + sweep), clockwise: false)
                    slice.closeSubpath()
                }
                ctx.fill(slice, with: .color(ChartWords.shade(i % 6 + 1)))
                ctx.stroke(slice, with: .color(edge), lineWidth: 1.5)
                turned += sweep
            }
        }
    }
}

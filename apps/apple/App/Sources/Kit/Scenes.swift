import SwiftUI

/// The picture that opens every empty and error state: one illustrated scene per page, in the cover art's monochrome
/// family with one white accent, drawn 1:1 from the design's 240 × 160 geometry. Each scene has one slow motion; under
/// Reduce Motion, or off screen, it holds still.
enum SceneKind: String {
    case projects, inbox, schedules, machines, credentials, threads, files, search, offline, error
}

struct StateScene: View {
    let kind: SceneKind
    @Environment(\.accessibilityReduceMotion) private var reduce
    @State private var visible = false
    @State private var shown = false
    @State private var start = Date()

    var body: some View {
        TimelineView(.animation(paused: reduce || !visible)) { tl in
            let t = reduce ? 0 : tl.date.timeIntervalSince(start)
            Canvas { ctx, _ in
                SceneArt(t: t, still: reduce).draw(kind, in: &ctx)
            }
        }
        .frame(width: 240, height: 160)
        .shadow(color: .black.opacity(0.35), radius: 15, y: 18)
        .scaleEffect(shown ? 1 : 0.96)
        .opacity(shown ? 1 : 0)
        .onAppear {
            start = Date()
            visible = true
            withAnimation(.spring(duration: 0.35)) { shown = true }
        }
        .onDisappear { visible = false }
        .accessibilityHidden(true)
        .accessibilityIdentifier("scene-\(kind.rawValue)")
    }
}

/// The scenes' geometry (design-system empty.js), at 1 pt per unit, and their motion at time `t`.
private struct SceneArt {
    let t: Double
    let still: Bool

    private var t0: Color { Theme.art[0] }
    private var t1: Color { Theme.art[1] }
    private var t2: Color { Theme.art[2] }
    private var t3: Color { Theme.art[3] }
    private var t4: Color { Theme.art[4] }
    private var w: Color { Theme.text }
    private var bg: Color { Theme.bg }

    /// 0 → 1 → 0 over `period`, eased like CSS ease-in-out keyframes at 50%.
    private func wave(_ period: Double) -> CGFloat {
        still ? 0 : CGFloat((1 - cos(2 * .pi * t / period)) / 2)
    }

    /// 0 → 1 once per `period`.
    private func loop(_ period: Double) -> CGFloat {
        still ? 0 : CGFloat(t.truncatingRemainder(dividingBy: period) / period)
    }

    private func rr(_ x: CGFloat, _ y: CGFloat, _ wd: CGFloat, _ h: CGFloat, _ r: CGFloat) -> Path {
        Path(roundedRect: CGRect(x: x, y: y, width: wd, height: h), cornerRadius: r, style: .circular)
    }

    private func dot(_ cx: CGFloat, _ cy: CGFloat, _ r: CGFloat) -> Path {
        Path(ellipseIn: CGRect(x: cx - r, y: cy - r, width: r * 2, height: r * 2))
    }

    private func poly(_ pts: [(CGFloat, CGFloat)], close: Bool = false) -> Path {
        var p = Path()
        p.addLines(pts.map { CGPoint(x: $0.0, y: $0.1) })
        if close { p.closeSubpath() }
        return p
    }

    /// Text bars: 4 tall, 9 apart.
    private func lines(_ ctx: inout GraphicsContext, _ x: CGFloat, _ y: CGFloat, _ ws: [CGFloat], _ c: Color) {
        for (i, wd) in ws.enumerated() { ctx.fill(rr(x, y + CGFloat(i) * 9, wd, 4, 2), with: .color(c)) }
    }

    private func stroke(_ ctx: inout GraphicsContext, _ p: Path, _ c: Color, _ width: CGFloat, dash: [CGFloat] = [], phase: CGFloat = 0) {
        ctx.stroke(p, with: .color(c), style: StrokeStyle(lineWidth: width, lineCap: .round, lineJoin: .round, dash: dash, dashPhase: phase))
    }

    /// A copy of the context turned `deg` degrees about (cx, cy).
    private func turned(_ ctx: GraphicsContext, _ deg: Double, _ cx: CGFloat, _ cy: CGFloat) -> GraphicsContext {
        var c = ctx
        c.translateBy(x: cx, y: cy)
        c.rotate(by: .degrees(deg))
        c.translateBy(x: -cx, y: -cy)
        return c
    }

    func draw(_ kind: SceneKind, in ctx: inout GraphicsContext) {
        switch kind {
        case .projects: projects(&ctx)
        case .inbox: inbox(&ctx)
        case .schedules: schedules(&ctx)
        case .machines: machines(&ctx)
        case .credentials: credentials(&ctx)
        case .threads: threads(&ctx)
        case .files: files(&ctx)
        case .search: search(&ctx)
        case .offline: offline(&ctx)
        case .error: error(&ctx)
        }
    }

    /// Three covers with generated art, and the empty front one tilted with a white plus; it floats 4 pt over 5 s.
    private func projects(_ ctx: inout GraphicsContext) {
        var back = ctx
        back.opacity = 0.9
        back.drawLayer { l in
            l.fill(rr(26, 18, 88, 62, 14), with: .color(t0))
            l.fill(dot(80, 52, 24), with: .color(t1))
            l.fill(dot(80, 52, 13), with: .color(t2))
            l.fill(dot(44, 32, 3.5), with: .color(t4))
            l.fill(rr(126, 18, 88, 62, 14), with: .color(t0))
            for (i, h) in [CGFloat(18), 30, 22, 40, 26, 34].enumerated() {
                l.fill(rr(138 + CGFloat(i) * 12, 70 - h, 6, h, 3), with: .color(i == 3 ? t4 : t2))
            }
            l.fill(rr(26, 90, 88, 62, 14), with: .color(t0))
            for i in 0..<4 {
                let o = CGFloat(i) * 11
                var p = Path()
                p.move(to: CGPoint(x: 30, y: 106 + o))
                p.addCurve(to: CGPoint(x: 110, y: 104 + o), control1: CGPoint(x: 52, y: 100 + o), control2: CGPoint(x: 74, y: 112 + o))
                stroke(&l, p, t2, 2)
            }
        }
        var front = ctx
        front.translateBy(x: 0, y: -4 * wave(5))
        front = turned(front, -5, 170, 119)
        front.fill(rr(122, 84, 96, 70, 16), with: .color(t3))
        front.fill(rr(166, 105, 8, 28, 4), with: .color(w))
        front.fill(rr(156, 115, 28, 8, 4), with: .color(w))
    }

    /// Calm rings behind three plates; the top plate is white with a check that draws once, and the rings breathe 5%
    /// over 4 s.
    private func inbox(_ ctx: inout GraphicsContext) {
        var rings = ctx
        let s = 1 + 0.05 * wave(4)
        rings.translateBy(x: 120, y: 80)
        rings.scaleBy(x: s, y: s)
        rings.translateBy(x: -120, y: -80)
        rings.fill(dot(120, 80, 76), with: .color(t0.opacity(0.5)))
        rings.fill(dot(120, 80, 56), with: .color(t0))
        ctx.fill(rr(74, 96, 92, 24, 12), with: .color(t1))
        ctx.fill(rr(64, 76, 112, 26, 13), with: .color(t2))
        ctx.fill(rr(52, 42, 136, 40, 20), with: .color(w))
        ctx.fill(dot(74, 62, 12), with: .color(bg))
        let drawn = still ? 1 : min(1, max(0, (t - 0.3) / 0.9))
        let eased = 1 - pow(1 - drawn, 3)
        let check = poly([(68.5, 62.5), (72.5, 66.5), (80, 58)]).trimmedPath(from: 0, to: CGFloat(eased))
        stroke(&ctx, check, w, 3)
        lines(&ctx, 94, 55, [72, 48], Theme.artPlateLine)
    }

    /// A clock face with twelve tick dots, a gray hour hand and a white hand that turns once per 12 s; a week of run
    /// capsules on the right, one marked white.
    private func schedules(_ ctx: inout GraphicsContext) {
        ctx.fill(dot(84, 80, 58), with: .color(t1))
        ctx.fill(dot(84, 80, 52), with: .color(t0))
        for i in 0..<12 {
            let a = Double(i) * .pi / 6
            let major = i % 3 == 0
            ctx.fill(dot(84 + 44 * CGFloat(sin(a)), 80 - 44 * CGFloat(cos(a)), major ? 3.4 : 2.2), with: .color(major ? t4 : t3))
        }
        turned(ctx, -60, 84, 80).fill(rr(82, 50, 4, 32, 2), with: .color(t4))
        turned(ctx, Double(360 * loop(12)), 84, 80).fill(rr(82.5, 34, 3, 48, 1.5), with: .color(w))
        ctx.fill(dot(84, 80, 5), with: .color(w))
        for (i, wd) in [CGFloat(44), 30, 52, 36, 46].enumerated() {
            let y = CGFloat(i) * 20
            ctx.fill(rr(160, 34 + y, wd, 12, 6), with: .color(i == 2 ? t4 : t2))
            ctx.fill(dot(154, 40 + y, 2.5), with: .color(i == 2 ? w : t3))
        }
    }

    /// A laptop, a three-unit server and a phone linked by dotted curves to a white node; the dots flow along the
    /// links (1.6 s) and the node pulses.
    private func machines(_ ctx: inout GraphicsContext) {
        var link = Path()
        link.move(to: CGPoint(x: 70, y: 66))
        link.addCurve(to: CGPoint(x: 120, y: 80), control1: CGPoint(x: 96, y: 66), control2: CGPoint(x: 100, y: 80))
        link.move(to: CGPoint(x: 170, y: 52))
        link.addCurve(to: CGPoint(x: 120, y: 80), control1: CGPoint(x: 146, y: 52), control2: CGPoint(x: 142, y: 80))
        link.move(to: CGPoint(x: 120, y: 118))
        link.addLine(to: CGPoint(x: 120, y: 80))
        stroke(&ctx, link, t4, 2.4, dash: [2, 7], phase: -18 * loop(1.6))
        ctx.fill(rr(16, 40, 64, 42, 8), with: .color(t2))
        ctx.fill(rr(22, 46, 52, 30, 4), with: .color(t0))
        lines(&ctx, 28, 52, [30, 22, 36], t3)
        ctx.fill(poly([(10, 86), (86, 86), (80, 94), (16, 94)], close: true), with: .color(t1))
        ctx.fill(rr(166, 28, 60, 20, 6), with: .color(t2))
        ctx.fill(rr(166, 52, 60, 20, 6), with: .color(t2))
        ctx.fill(rr(166, 76, 60, 20, 6), with: .color(t1))
        for (i, y) in [CGFloat(38), 62, 86].enumerated() {
            ctx.fill(dot(176, y, 2.6), with: .color(i == 0 ? w : t4))
            lines(&ctx, 184, y - 2, [30], t3)
        }
        ctx.fill(rr(104, 112, 32, 46, 8), with: .color(t2))
        ctx.fill(rr(108, 118, 24, 34, 4), with: .color(t0))
        ctx.fill(dot(120, 80, 13), with: .color(bg))
        ctx.fill(dot(120, 80, 7 * (1 + 0.25 * wave(1.6))), with: .color(w))
    }

    private func key(_ ctx: GraphicsContext, _ c: Color) {
        ctx.fill(dot(0, 0, 16), with: .color(c))
        ctx.fill(dot(0, 0, 6), with: .color(bg))
        ctx.fill(rr(12, -5, 54, 10, 5), with: .color(c))
        ctx.fill(rr(48, 3, 7, 12, 2.5), with: .color(c))
        ctx.fill(rr(58, 3, 6, 9, 2.5), with: .color(c))
    }

    /// A key ring with a gray key and a white key that sways 6° over 4 s, and a padlock on the right.
    private func credentials(_ ctx: inout GraphicsContext) {
        stroke(&ctx, dot(96, 58, 34), t3, 7)
        var gray = ctx
        gray.translateBy(x: 70, y: 92)
        gray.rotate(by: .degrees(118))
        key(gray, t2)
        var white = turned(ctx, Double(6 * wave(4)), 120, 86)
        white.translateBy(x: 130, y: 96)
        white.rotate(by: .degrees(38))
        key(white, w)
        ctx.fill(rr(170, 34, 44, 38, 10), with: .color(t2))
        var shackle = Path()
        shackle.move(to: CGPoint(x: 180, y: 34))
        shackle.addLine(to: CGPoint(x: 180, y: 26))
        shackle.addCurve(to: CGPoint(x: 192, y: 14), control1: CGPoint(x: 180, y: 19.37), control2: CGPoint(x: 185.37, y: 14))
        shackle.addCurve(to: CGPoint(x: 204, y: 26), control1: CGPoint(x: 198.63, y: 14), control2: CGPoint(x: 204, y: 19.37))
        shackle.addLine(to: CGPoint(x: 204, y: 34))
        ctx.stroke(shackle, with: .color(t3), lineWidth: 6)
        ctx.fill(dot(192, 50, 4), with: .color(t4))
        ctx.fill(rr(190.5, 51, 3, 10, 1.5), with: .color(t4))
    }

    /// One coordinator line branching into three thread chips, the middle one lighter with a white dot; a white dot
    /// travels down the line over 3.2 s.
    private func threads(_ ctx: inout GraphicsContext) {
        ctx.fill(rr(38, 14, 4, 132, 2), with: .color(t2))
        let widths: [CGFloat] = [150, 124, 138]
        let first: [CGFloat] = [84, 64, 76]
        let second: [CGFloat] = [52, 40, 60]
        for (i, y) in [CGFloat(36), 80, 124].enumerated() {
            var p = Path()
            p.move(to: CGPoint(x: 40, y: y - 22))
            p.addCurve(to: CGPoint(x: 70, y: y), control1: CGPoint(x: 40, y: y - 6), control2: CGPoint(x: 52, y: y))
            stroke(&ctx, p, t2, 4)
            ctx.fill(rr(70, y - 15, widths[i], 30, 15), with: .color(i == 1 ? t3 : t1))
            ctx.fill(dot(88, y, 5), with: .color(i == 1 ? w : t4))
            lines(&ctx, 102, y - 6, [first[i], second[i]], i == 1 ? t4 : t3)
        }
        guard !still else { return }
        let p = Double(loop(3.2))
        let eased = p < 0.5 ? 2 * p * p : 1 - pow(-2 * p + 2, 2) / 2
        let fade = p < 0.15 ? p / 0.15 : p > 0.85 ? (1 - p) / 0.15 : 1
        ctx.fill(dot(40, 14 + 132 * CGFloat(eased), 5), with: .color(w.opacity(fade)))
    }

    /// An open folder with a document, an image (white sun) and code fanned out; the image rises 4 pt over 4.5 s.
    private func files(_ ctx: inout GraphicsContext) {
        var folder = Path()
        folder.move(to: CGPoint(x: 28, y: 52))
        folder.addLine(to: CGPoint(x: 82, y: 52))
        folder.addLine(to: CGPoint(x: 92, y: 62))
        folder.addLine(to: CGPoint(x: 212, y: 62))
        folder.addArc(tangent1End: CGPoint(x: 222, y: 62), tangent2End: CGPoint(x: 222, y: 72), radius: 10)
        folder.addLine(to: CGPoint(x: 222, y: 142))
        folder.addArc(tangent1End: CGPoint(x: 222, y: 152), tangent2End: CGPoint(x: 212, y: 152), radius: 10)
        folder.addLine(to: CGPoint(x: 38, y: 152))
        folder.addArc(tangent1End: CGPoint(x: 28, y: 152), tangent2End: CGPoint(x: 28, y: 142), radius: 10)
        folder.closeSubpath()
        ctx.fill(folder, with: .color(t1))
        let doc = turned(ctx, -12, 80, 70)
        doc.fill(rr(52, 30, 58, 76, 9), with: .color(t2))
        var docLines = doc
        lines(&docLines, 62, 44, [38, 30, 36, 24], t4)
        var img = ctx
        img.translateBy(x: 0, y: -4 * wave(4.5))
        img.fill(rr(94, 16, 60, 78, 9), with: .color(t3))
        img.fill(rr(102, 26, 44, 34, 6), with: .color(t1))
        img.fill(dot(136, 35, 5), with: .color(w))
        img.fill(poly([(104, 58), (116, 44), (125, 53), (132, 47), (146, 58)], close: true), with: .color(t4))
        lines(&img, 102, 68, [40, 28], t4)
        var code = turned(ctx, 12, 170, 70)
        code.fill(rr(140, 30, 58, 76, 9), with: .color(t2))
        var marks = poly([(156, 52), (149, 59), (156, 66)])
        marks.addPath(poly([(182, 52), (189, 59), (182, 66)]))
        marks.addPath(poly([(172, 48), (166, 70)]))
        stroke(&code, marks, t4, 3.4)
        var lip = Path()
        lip.move(to: CGPoint(x: 22, y: 84))
        lip.addLine(to: CGPoint(x: 218, y: 84))
        lip.addQuadCurve(to: CGPoint(x: 226, y: 93), control: CGPoint(x: 227.08, y: 84))
        lip.addLine(to: CGPoint(x: 220, y: 143))
        lip.addQuadCurve(to: CGPoint(x: 210, y: 152), control: CGPoint(x: 218.92, y: 152))
        lip.addLine(to: CGPoint(x: 32, y: 152))
        lip.addQuadCurve(to: CGPoint(x: 22, y: 143), control: CGPoint(x: 23.08, y: 152))
        lip.addLine(to: CGPoint(x: 16, y: 93))
        lip.addQuadCurve(to: CGPoint(x: 22, y: 84), control: CGPoint(x: 14.92, y: 84))
        lip.closeSubpath()
        ctx.fill(lip, with: .color(t2))
    }

    /// A 10 × 5 dot field and a white magnifier with an empty lens; the lens drifts 14 pt sideways over 6 s.
    private func search(_ ctx: inout GraphicsContext) {
        for y in 0..<5 {
            for x in 0..<10 { ctx.fill(dot(30 + CGFloat(x) * 20, 28 + CGFloat(y) * 26, 3), with: .color(t2)) }
        }
        var lens = ctx
        lens.translateBy(x: 14 * wave(6), y: 0)
        lens.fill(dot(112, 70, 36), with: .color(bg))
        lens.stroke(dot(112, 70, 36), with: .color(w), lineWidth: 6)
        turned(lens, 45, 140, 100).fill(rr(134, 94, 40, 12, 6), with: .color(w))
        stroke(&lens, poly([(100, 70), (124, 70)]), t3, 4)
    }

    /// A phone and a server whose dotted link is broken by a white slash that blinks over 2 s.
    private func offline(_ ctx: inout GraphicsContext) {
        ctx.fill(rr(26, 40, 44, 80, 11), with: .color(t2))
        ctx.fill(rr(32, 48, 32, 62, 6), with: .color(t0))
        lines(&ctx, 38, 58, [20, 14, 18], t3)
        ctx.fill(rr(170, 38, 50, 22, 6), with: .color(t2))
        ctx.fill(rr(170, 64, 50, 22, 6), with: .color(t2))
        ctx.fill(rr(170, 90, 50, 22, 6), with: .color(t1))
        stroke(&ctx, poly([(76, 80), (106, 80)]), t4, 4, dash: [1, 9])
        stroke(&ctx, poly([(134, 80), (164, 80)]), t4, 4, dash: [1, 9])
        ctx.fill(dot(108, 80, 5), with: .color(w))
        ctx.fill(dot(132, 80, 5), with: .color(t4))
        var slash = turned(ctx, 28, 120, 80)
        slash.opacity = 1 - 0.75 * wave(2)
        slash.fill(rr(118, 62, 4, 36, 2), with: .color(w))
    }

    /// A card torn in two along a white zigzag, a second card behind; the right half drifts 3 pt over 5 s.
    private func error(_ ctx: inout GraphicsContext) {
        turned(ctx, 6, 130, 82).fill(rr(60, 34, 140, 96, 16), with: .color(t0))
        let tear: [(CGFloat, CGFloat)] = [(116, 26), (104, 52), (118, 70), (108, 92), (120, 110), (112, 132)]
        var left = Path()
        left.move(to: CGPoint(x: 44, y: 40))
        left.addArc(tangent1End: CGPoint(x: 44, y: 26), tangent2End: CGPoint(x: 58, y: 26), radius: 14)
        left.addLines(tear.map { CGPoint(x: $0.0, y: $0.1) })
        left.addLine(to: CGPoint(x: 58, y: 132))
        left.addArc(tangent1End: CGPoint(x: 44, y: 132), tangent2End: CGPoint(x: 44, y: 118), radius: 14)
        left.closeSubpath()
        ctx.fill(left, with: .color(t2))
        let e = wave(5)
        var right = ctx
        right.translateBy(x: 3 * e, y: -2 * e)
        right.rotate(by: .degrees(Double(e)))
        var half = Path()
        half.move(to: CGPoint(x: 128, y: 26))
        half.addLine(to: CGPoint(x: 176, y: 26))
        half.addArc(tangent1End: CGPoint(x: 190, y: 26), tangent2End: CGPoint(x: 190, y: 40), radius: 14)
        half.addLine(to: CGPoint(x: 190, y: 124))
        half.addArc(tangent1End: CGPoint(x: 190, y: 138), tangent2End: CGPoint(x: 176, y: 138), radius: 14)
        half.addLines([CGPoint(x: 130, y: 138), CGPoint(x: 138, y: 116), CGPoint(x: 126, y: 98), CGPoint(x: 136, y: 76), CGPoint(x: 122, y: 58)])
        half.closeSubpath()
        right.fill(half, with: .color(t3))
        lines(&ctx, 56, 40, [40, 30, 46], t4)
        var zig = ctx
        zig.opacity = 0.9
        stroke(&zig, poly(tear), w, 2.4)
    }
}

/// An empty or error state: the page's scene, the line (24 pt semibold) 18 pt below, an error's cause 6 pt under it,
/// and at most one button 20 pt below that (tinted glass for a zero state, plain glass for Try Again; white is only for
/// approvals). The group sits centered in the space above the tab bar.
struct StateView: View {
    let scene: SceneKind
    let title: String
    var cause: String?
    var button: String?
    var buttonID = "empty-action"
    var glass = false
    var action: (@MainActor () async -> Void)?
    @State private var titleShown = false
    @State private var busy = false

    var body: some View {
        GeometryReader { g in
            VStack(spacing: 0) {
                StateScene(kind: scene)
                Text(title)
                    .font(.scaled(size: 24, weight: .semibold))
                    .foregroundStyle(Theme.text)
                    .multilineTextAlignment(.center)
                    .padding(.top, 18)
                    .opacity(titleShown ? 1 : 0)
                    .accessibilityIdentifier(cause == nil ? "empty" : "load-failed-title")
                if let cause {
                    Text(cause)
                        .font(.scaled(size: 15))
                        .foregroundStyle(Theme.text2)
                        .multilineTextAlignment(.center)
                        .padding(.top, 6)
                        .opacity(titleShown ? 1 : 0)
                }
                if let button, let action {
                    Button {
                        busy = true
                        Task {
                            await action()
                            try? await Task.sleep(for: .milliseconds(400))
                            busy = false
                        }
                    } label: {
                        ZStack {
                            Text(button).opacity(busy ? 0 : 1)
                            if busy { Spinner(size: 16, line: 1.8) }
                        }
                        .font(.scaled(size: 17, weight: .semibold))
                        .foregroundStyle(Theme.text)
                        .padding(.horizontal, 24)
                        .frame(height: 50)
                        .glassEffect(glass ? .regular.interactive() : .regular.tint(Color.white.opacity(0.17)).interactive(), in: .capsule)
                    }
                    .buttonStyle(PressDim())
                    .disabled(glass && busy)
                    .padding(.top, 20)
                    .accessibilityIdentifier(buttonID)
                }
            }
            .padding(.horizontal, 32)
            .frame(width: g.size.width)
            .position(x: g.size.width / 2, y: g.size.height / 2)
        }
        .onAppear { withAnimation(.easeOut(duration: 0.25).delay(0.08)) { titleShown = true } }
    }
}

private struct PressDim: ButtonStyle {
    func makeBody(configuration: Configuration) -> some View {
        configuration.label.opacity(configuration.isPressed ? 0.8 : 1)
    }
}

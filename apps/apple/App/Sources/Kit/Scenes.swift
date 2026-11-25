import Components
import SwiftUI

/// The small animated picture that opens every empty and error state (native-states-spec.md §3a): the object the
/// screen is about, as solid tiles with a soft shadow plus SF Symbols. One element moves; under Reduce Motion, or
/// off screen, everything holds still.
enum SceneKind: String {
    case projects, inbox, threads, library, machines, credentials, search, offline, server
}

struct StateScene: View {
    let kind: SceneKind
    @Environment(\.accessibilityReduceMotion) private var reduce
    @State private var visible = false
    @State private var shown = false

    var body: some View {
        TimelineView(.animation(paused: reduce || !visible)) { tl in
            let t = reduce ? 0 : tl.date.timeIntervalSinceReferenceDate
            content(t)
        }
        .frame(width: 240, height: 176)
        .scaleEffect(shown ? 1 : 0.96)
        .opacity(shown ? 1 : 0)
        .onAppear {
            visible = true
            withAnimation(.spring(duration: 0.35)) { shown = true }
        }
        .onDisappear { visible = false }
        .accessibilityHidden(true)
        .accessibilityIdentifier("scene-\(kind.rawValue)")
    }

    /// ±4 pt over `period`, offset by `lag` seconds.
    private func float(_ t: Double, period: Double = 4.2, lag: Double = 0) -> CGFloat {
        CGFloat(4 * sin(2 * .pi * (t + lag) / period))
    }

    @ViewBuilder
    private func content(_ t: Double) -> some View {
        switch kind {
        case .projects:
            ZStack {
                SceneTile(radius: 22, back: true) { symbol("cylinder", 26, color: "amber") }
                    .frame(width: 70, height: 70).rotationEffect(.degrees(-10)).offset(x: -64, y: 10 + float(t))
                SceneTile(radius: 22, back: true) { symbol("tablecells", 26, color: "blue") }
                    .frame(width: 70, height: 70).rotationEffect(.degrees(10)).offset(x: 64, y: 10 + float(t, lag: 2.8))
                SceneTile(radius: 24) { symbol("globe", 34, color: "green") }
                    .frame(width: 86, height: 86).offset(y: -6 + float(t, lag: 1.4))
            }
        case .inbox:
            ZStack {
                Ripples(t: t, still: reduce, sizes: [124, 160, 196])
                SceneTile(radius: 26) {
                    Image(systemName: "checkmark")
                        .font(.system(size: 34, weight: .light))
                        .foregroundStyle(Color.white)
                        .symbolEffect(.bounce, value: shown)
                }
                .frame(width: 96, height: 96)
            }
        case .threads:
            ZStack {
                threadCard(width: 150, height: 52).offset(y: -30 + float(t, lag: 1.4))
                threadCard(width: 176, height: 64).offset(y: 22 + float(t))
            }
        case .library:
            ZStack {
                SceneTile(radius: 16, back: true) {
                    VStack {
                        Image(systemName: "photo").font(.system(size: 26, weight: .light)).foregroundStyle(Color.white.opacity(0.55))
                    }
                }
                .frame(width: 68, height: 90).rotationEffect(.degrees(-10)).offset(x: -64, y: 8 + float(t))
                SceneTile(radius: 16, back: true) {
                    VStack(alignment: .leading, spacing: 8) {
                        Image(systemName: "arrow.triangle.pull").font(.system(size: 20, weight: .regular)).foregroundStyle(Color.white)
                        bars([40, 30])
                    }
                }
                .frame(width: 68, height: 90).rotationEffect(.degrees(10)).offset(x: 64, y: 8 + float(t, lag: 2.8))
                SceneTile(radius: 18) { bars([44, 52, 38, 48, 30]) }
                    .frame(width: 78, height: 104).offset(y: -4 + float(t, lag: 1.4))
            }
        case .machines:
            VStack(spacing: 0) {
                SceneTile(radius: 18) {
                    VStack(alignment: .leading, spacing: 9) {
                        bars([60, 92, 74])
                        RoundedRectangle(cornerRadius: 1.5)
                            .fill(Color.white)
                            .frame(width: 8, height: 14)
                            .opacity(reduce || Int(t / 0.55) % 2 == 0 ? 1 : 0)
                    }
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .padding(.horizontal, 18)
                }
                .frame(width: 168, height: 106)
                Rectangle().fill(Color(hex: "#1e1e21")).frame(width: 22, height: 18)
                Capsule().fill(Color(hex: "#1e1e21")).frame(width: 78, height: 8)
            }
        case .credentials:
            ZStack {
                Rings(sizes: [112, 150, 190])
                if !reduce {
                    let a = (t.truncatingRemainder(dividingBy: 9) / 9) * 2 * .pi - .pi / 2
                    Circle().fill(Color.white).frame(width: 6, height: 6)
                        .offset(x: CGFloat(cos(a)) * 75, y: CGFloat(sin(a)) * 75)
                } else {
                    Circle().fill(Color.white).frame(width: 6, height: 6).offset(x: 26, y: -70)
                }
                SceneTile(radius: 24) {
                    Image(systemName: "key")
                        .font(.system(size: 30, weight: .light))
                        .foregroundStyle(Color.white)
                        .symbolEffect(.breathe, isActive: !reduce)
                }
                .frame(width: 86, height: 86)
            }
        case .search:
            ZStack {
                SceneTile(radius: 20) { bars([112, 80, 128, 96, 110]) }
                    .frame(width: 180, height: 108)
                Image(systemName: "magnifyingglass")
                    .font(.system(size: 22, weight: .regular))
                    .foregroundStyle(Color.white)
                    .frame(width: 72, height: 72)
                    .glassEffect(.regular, in: .circle)
                    .offset(x: reduce ? 0 : CGFloat(18 * sin(2 * .pi * t / 3.2)), y: -8)
            }
        case .offline:
            ZStack {
                Rings(sizes: [120, 176])
                SceneTile(radius: 26) {
                    Image(systemName: "wifi")
                        .font(.system(size: 34, weight: .regular))
                        .foregroundStyle(Color.white)
                        .symbolEffect(.variableColor.iterative.dimInactiveLayers.reversing, isActive: !reduce)
                }
                .frame(width: 96, height: 96)
            }
        case .server:
            ZStack {
                Rings(sizes: [146, 196])
                SceneTile(radius: 22) {
                    VStack(spacing: 8) {
                        ForEach(0..<3, id: \.self) { i in
                            HStack(spacing: 10) {
                                Circle()
                                    .fill(i == 1 ? Theme.danger : Color.white.opacity(0.45))
                                    .frame(width: 6, height: 6)
                                    .opacity(i == 1 && !reduce ? 0.675 + 0.325 * cos(2 * .pi * t / 1.6) : 1)
                                Capsule().fill(Color.white.opacity(0.12)).frame(height: 5)
                            }
                            .padding(.horizontal, 12)
                            .frame(height: 26)
                            .background(RoundedRectangle(cornerRadius: 8, style: .continuous).fill(Color.white.opacity(0.05)))
                        }
                    }
                    .padding(.horizontal, 12)
                }
                .frame(width: 100, height: 124)
            }
        }
    }

    private func symbol(_ name: String, _ size: CGFloat, color: String) -> some View {
        Image(systemName: name)
            .font(.system(size: size, weight: .light))
            .foregroundStyle(Color(hex: ProjectLook.colors[color] ?? "#A1A1AA"))
    }

    private func bars(_ widths: [CGFloat]) -> some View {
        VStack(alignment: .leading, spacing: 7) {
            ForEach(Array(widths.enumerated()), id: \.offset) { _, w in
                Capsule().fill(Color.white.opacity(0.12)).frame(width: w, height: 5)
            }
        }
    }

    private func threadCard(width: CGFloat, height: CGFloat) -> some View {
        SceneTile(radius: 18) {
            HStack(spacing: 12) {
                RoundedRectangle(cornerRadius: 10, style: .continuous).fill(Color.white.opacity(0.08))
                    .frame(width: height - 14, height: height - 14)
                bars([width * 0.38, width * 0.22])
                Spacer(minLength: 0)
            }
            .padding(.horizontal, 7)
        }
        .frame(width: width, height: height)
    }
}

/// A scene tile: bg2 (back tiles a step darker), a soft two-part shadow and a 0.5 pt top highlight. No borders, no
/// gradients.
struct SceneTile<Content: View>: View {
    var radius: CGFloat = 24
    var back = false
    @ViewBuilder var content: Content

    var body: some View {
        let shape = RoundedRectangle(cornerRadius: radius, style: .continuous)
        ZStack { content }
            .frame(maxWidth: .infinity, maxHeight: .infinity)
            .background(shape.fill(back ? Color(hex: "#1e1e21") : Theme.bg2))
            .overlay(alignment: .top) {
                Capsule().fill(Color.white.opacity(0.12)).frame(height: 0.5).padding(.horizontal, radius * 0.6)
            }
            .shadow(color: .black.opacity(0.55), radius: 22, y: 20)
            .shadow(color: .black.opacity(0.35), radius: 3, y: 2)
    }
}

/// 1 pt rings at white 11%.
private struct Rings: View {
    let sizes: [CGFloat]

    var body: some View {
        ZStack {
            ForEach(sizes, id: \.self) { d in
                Circle().stroke(Color.white.opacity(0.11), lineWidth: 1).frame(width: d, height: d)
            }
        }
    }
}

/// Rings that ripple outward (scale 0.82→1.12 and fade) every 3.6 s, staggered; none under Reduce Motion.
private struct Ripples: View {
    let t: Double
    let still: Bool
    let sizes: [CGFloat]

    var body: some View {
        if !still {
            ZStack {
                ForEach(Array(sizes.enumerated()), id: \.offset) { i, d in
                    let p = ((t + Double(i) * 1.2).truncatingRemainder(dividingBy: 3.6)) / 3.6
                    Circle()
                        .stroke(Color.white.opacity(0.11 * (1 - p)), lineWidth: 1)
                        .frame(width: d, height: d)
                        .scaleEffect(0.82 + 0.30 * p)
                }
            }
        }
    }
}

/// An empty or error state: the scene, then the title (22 pt semibold, l1) 26 pt below, an error's cause line 6 pt
/// under it, and the one button 26 pt below that (white for a zero state, glass for Try Again). Centered at 42%.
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
                    .font(.system(size: 22, weight: .semibold))
                    .foregroundStyle(Theme.text)
                    .multilineTextAlignment(.center)
                    .padding(.top, 26)
                    .opacity(titleShown ? 1 : 0)
                    .accessibilityIdentifier(cause == nil ? "empty" : "load-failed-title")
                if let cause {
                    Text(cause)
                        .font(.system(size: 15))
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
                        if glass {
                            ZStack {
                                Text(button).opacity(busy ? 0 : 1)
                                if busy { Spinner(size: 16, line: 1.8) }
                            }
                            .font(.system(size: 17, weight: .semibold))
                            .foregroundStyle(Theme.text)
                            .padding(.horizontal, 24)
                            .frame(height: 50)
                            .glassEffect(.regular.interactive(), in: .capsule)
                        } else {
                            Text(button)
                        }
                    }
                    .buttonStyle(ZeroOrPlain(glass: glass))
                    .disabled(glass && busy)
                    .padding(.top, 26)
                    .accessibilityIdentifier(buttonID)
                }
            }
            .padding(.horizontal, 32)
            .frame(width: g.size.width)
            .position(x: g.size.width / 2, y: g.size.height * 0.42)
        }
        .onAppear { withAnimation(.easeOut(duration: 0.25).delay(0.08)) { titleShown = true } }
    }
}

private struct ZeroOrPlain: ButtonStyle {
    let glass: Bool

    @ViewBuilder
    func makeBody(configuration: Configuration) -> some View {
        if glass {
            configuration.label.opacity(configuration.isPressed ? 0.8 : 1)
        } else {
            ZeroButtonStyle().makeBody(configuration: configuration)
        }
    }
}

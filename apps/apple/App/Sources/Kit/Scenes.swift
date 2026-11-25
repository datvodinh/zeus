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

    /// The one scene: three floating windows (radius 14), the two behind tilted and dimmer, each bobbing on its own
    /// beat. Only what sits inside the front window changes with the screen.
    private func content(_ t: Double) -> some View {
        ZStack {
            window(back: true) { chrome([0.7, 0.5, 0.6], width: 96) }
                .frame(width: 112, height: 76).rotationEffect(.degrees(-8)).offset(x: -64, y: 20 + float(t))
            window(back: true) { chrome([0.6, 0.72, 0.44], width: 96) }
                .frame(width: 112, height: 76).rotationEffect(.degrees(7)).offset(x: 66, y: 26 + float(t, lag: 2.6))
            window(back: false) { front(t) }
                .frame(width: 150, height: 100).offset(y: -12 + float(t, lag: 1.3))
        }
    }

    @ViewBuilder
    private func front(_ t: Double) -> some View {
        switch kind {
        case .projects:
            chrome([0.72, 0.56, 0.64], width: 130)
        case .inbox:
            glyph(Image(systemName: "checkmark").symbolEffect(.bounce, value: shown))
        case .threads:
            VStack(spacing: 8) {
                ForEach([0.5, 0.36], id: \.self) { f in
                    HStack(spacing: 8) {
                        RoundedRectangle(cornerRadius: 5, style: .continuous).fill(Color.white.opacity(0.1)).frame(width: 26, height: 18)
                        bars([130 * f])
                        Spacer(minLength: 0)
                    }
                }
            }
            .padding(.horizontal, 12)
        case .library:
            HStack(spacing: 12) {
                Image(systemName: "photo").font(.system(size: 22, weight: .light)).foregroundStyle(Theme.text2)
                bars([50, 36, 44])
            }
        case .machines:
            VStack(alignment: .leading, spacing: 7) {
                bars([70, 96, 58])
                RoundedRectangle(cornerRadius: 1.5).fill(Theme.text)
                    .frame(width: 7, height: 12)
                    .opacity(reduce || Int(t / 0.55) % 2 == 0 ? 1 : 0)
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding(.horizontal, 14)
        case .credentials:
            glyph(Image(systemName: "key").symbolEffect(.breathe, isActive: !reduce))
        case .search:
            glyph(Image(systemName: "magnifyingglass")
                .offset(x: reduce ? 0 : CGFloat(10 * sin(2 * .pi * t / 3.2))))
        case .offline:
            glyph(Image(systemName: "wifi").symbolEffect(.variableColor.iterative.dimInactiveLayers.reversing, isActive: !reduce))
        case .server:
            VStack(spacing: 6) {
                ForEach(0..<3, id: \.self) { i in
                    HStack(spacing: 8) {
                        Circle()
                            .fill(i == 1 ? Theme.danger : Color.white.opacity(0.45))
                            .frame(width: 5, height: 5)
                            .opacity(i == 1 && !reduce ? 0.675 + 0.325 * cos(2 * .pi * t / 1.6) : 1)
                        Capsule().fill(Color.white.opacity(0.12)).frame(height: 4)
                    }
                }
            }
            .padding(.horizontal, 16)
        }
    }

    private func glyph(_ image: some View) -> some View {
        image.font(.system(size: 28, weight: .light)).foregroundStyle(Theme.text)
    }

    /// A window's own chrome: three dots, then lines of text.
    private func chrome(_ lines: [CGFloat], width: CGFloat) -> some View {
        VStack(alignment: .leading, spacing: 6) {
            HStack(spacing: 3) {
                ForEach(0..<3, id: \.self) { _ in Circle().fill(Theme.text3).frame(width: 5, height: 5) }
            }
            ForEach(Array(lines.enumerated()), id: \.offset) { _, f in
                Capsule().fill(Theme.bg4).frame(width: width * f, height: 5)
            }
            Spacer(minLength: 0)
        }
        .padding(10)
        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
    }

    private func window(back: Bool, @ViewBuilder _ inside: () -> some View) -> some View {
        ZStack { inside() }
            .frame(maxWidth: .infinity, maxHeight: .infinity)
            .background(RoundedRectangle(cornerRadius: 14, style: .continuous).fill(back ? Theme.bg2 : Theme.bg3))
            .shadow(color: .black.opacity(0.5), radius: 18, y: 14)
    }

    private func bars(_ widths: [CGFloat]) -> some View {
        VStack(alignment: .leading, spacing: 7) {
            ForEach(Array(widths.enumerated()), id: \.offset) { _, w in
                Capsule().fill(Color.white.opacity(0.12)).frame(width: w, height: 5)
            }
        }
    }
}

/// An empty or error state: the scene, then the title (24 pt semibold, l1) 26 pt below, an error's cause line 6 pt
/// under it, and the one button 26 pt below that (tinted glass for a zero state, plain glass for Try Again; white is only for approvals). Centered at 42%.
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
                    .font(.system(size: 24, weight: .semibold))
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
                        ZStack {
                            Text(button).opacity(busy ? 0 : 1)
                            if busy { Spinner(size: 16, line: 1.8) }
                        }
                        .font(.system(size: 17, weight: .semibold))
                        .foregroundStyle(Theme.text)
                        .padding(.horizontal, 24)
                        .frame(height: 50)
                        .glassEffect(glass ? .regular.interactive() : .regular.tint(Color.white.opacity(0.17)).interactive(), in: .capsule)
                    }
                    .buttonStyle(PressDim())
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

private struct PressDim: ButtonStyle {
    func makeBody(configuration: Configuration) -> some View {
        configuration.label.opacity(configuration.isPressed ? 0.8 : 1)
    }
}

import DesignSystem
import Mochi
import SwiftUI

/// The first way in. While it waits for the browser it is glass with a light running round its edge, and once you are in it
/// closes to a circle with a check.
struct MainWay: View {
    @Environment(\.accessibilityReduceMotion) private var reduce
    @State private var width: CGFloat = 0
    let way: SignInWay
    let moment: Gate.Moment

    private var waits: Bool { moment == .waits }
    private var done: Bool { moment == .checks || moment == .enters }
    private var high: CGFloat { (Kit.now.button + Kit.pick(0, pad: 4, mac: 12)).grown }

    var body: some View {
        Button(action: way.go) {
            ZStack {
                if done {
                    CheckMark().transition(turns)
                } else if waits {
                    Text("Waiting for GitHub").transition(turns)
                } else {
                    HStack(spacing: 9) {
                        if let mark = way.mark {
                            Image(mark).renderingMode(.template).resizable().scaledToFit().frame(width: 17, height: 17).accessibilityHidden(true)
                        }
                        Text(way.title)
                    }
                    .transition(turns)
                }
            }
            .font(.role(.body, .semibold))
            .lineLimit(1)
            .minimumScaleFactor(0.8)
            .foregroundStyle(waits ? Theme.text : Theme.onAccent)
            .frame(maxWidth: .infinity)
            .frame(height: high)
            .background { ground.padding(.horizontal, done && !reduce ? max(0, (width - high) / 2) : 0) }
            .contentShape(Capsule())
        }
        .buttonStyle(Pressed())
        .allowsHitTesting(!waits && !done)
        .onGeometryChange(for: CGFloat.self) {
            $0.size.width
        } action: {
            width = $0
        }
        .accessibilityIdentifier(way.id)
    }

    private var turns: AnyTransition { reduce ? .opacity : AnyTransition(.blurReplace) }

    private var ground: some View {
        ZStack {
            Capsule().fill(Theme.accent).opacity(waits ? 0 : 1)
            if waits { Waits().transition(.opacity) }
        }
    }
}

private struct Pressed: ButtonStyle {
    @Environment(\.isEnabled) private var enabled

    func makeBody(configuration: Configuration) -> some View {
        let down = configuration.isPressed
        configuration.label
            .opacity(enabled ? 1 : 0.45)
            .scaleEffect(down ? 0.965 : 1)
            .animation(down ? .easeOut(duration: 0.09) : .snap, value: down)
            .animation(.fade, value: enabled)
    }
}

private struct Waits: View {
    private static let round = 1.9
    private static let wide: CGFloat = 1.75
    @Environment(\.accessibilityReduceMotion) private var reduce

    var body: some View {
        glass.overlay {
            if reduce || Face.calm {
                Capsule().strokeBorder(Theme.text.opacity(0.35), lineWidth: Self.wide)
            } else {
                TimelineView(.animation) { time in
                    let gone = time.date.timeIntervalSinceReferenceDate.truncatingRemainder(dividingBy: Self.round) / Self.round
                    Capsule().strokeBorder(Self.light(at: .degrees(gone * 360)), lineWidth: Self.wide)
                }
            }
        }
        .accessibilityHidden(true)
    }

    /// Glass on the desk's pane would be glass on glass, which the system does not draw.
    @ViewBuilder private var glass: some View {
        if Kit.wide { Capsule().fill(Theme.fill) } else { Color.clear.floats(in: .capsule) }
    }

    private static func light(at angle: Angle) -> AngularGradient {
        let none = Theme.text.opacity(0)
        return AngularGradient(
            stops: [
                .init(color: none, location: 0), .init(color: none, location: 0.52), .init(color: Theme.text.opacity(0.9), location: 0.88),
                .init(color: none, location: 0.96), .init(color: none, location: 1)
            ], center: .center, angle: angle)
    }
}

private struct CheckMark: View {
    private struct Line: Shape {
        func path(in box: CGRect) -> Path {
            Path { line in
                line.move(to: CGPoint(x: box.width * 0.225, y: box.height * 0.53))
                line.addLine(to: CGPoint(x: box.width * 0.41, y: box.height * 0.715))
                line.addLine(to: CGPoint(x: box.width * 0.775, y: box.height * 0.305))
            }
        }
    }

    @Environment(\.accessibilityReduceMotion) private var reduce
    @State private var drawn = false

    var body: some View {
        Line()
            .trim(from: 0, to: drawn || reduce ? 1 : 0)
            .stroke(style: StrokeStyle(lineWidth: 2.2, lineCap: .round, lineJoin: .round))
            .frame(width: 20, height: 20)
            .onAppear { withAnimation(.easeOut(duration: 0.34).delay(0.2)) { drawn = true } }
            .accessibilityElement()
            .accessibilityLabel("Signed in")
    }
}

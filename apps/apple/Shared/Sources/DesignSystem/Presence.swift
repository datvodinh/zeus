import SwiftUI

/// How the three dots move (design system 63). Every state of an agent is a shape of the same dots, so nothing in
/// the app spins.
public enum DotMotion: Sendable {
    /// Thinking, using a tool, or a button that is busy: the dots lift one after another.
    case wave
    /// Sending to a thread or to the coordinator: the dots drift toward it.
    case flow
    /// Waiting on something slow: the dots breathe together.
    case breathe
    /// No connection yet: rings that fill in turn.
    case hollow
    /// Waiting for you: nothing moves.
    case still
}

/// Three dots. They take a fixed box (the lift happens inside it), so a row never moves while they do. Still under
/// Reduce Motion.
public struct Dots: View {
    private let motion: DotMotion
    private let size: CGFloat
    private let ink: Color?
    @Environment(\.accessibilityReduceMotion) private var reduce

    public init(_ motion: DotMotion = .wave, size: CGFloat = 7, ink: Color? = nil) {
        self.motion = motion
        self.size = size
        self.ink = ink
    }

    public var body: some View {
        TimelineView(.animation(paused: reduce || motion == .still)) { tl in
            let now = tl.date.timeIntervalSinceReferenceDate
            HStack(spacing: size * 0.7) {
                ForEach(0..<3, id: \.self) { i in dot(i, now) }
            }
        }
        .frame(height: size * 2)
        .accessibilityHidden(true)
    }

    private func dot(_ i: Int, _ now: TimeInterval) -> some View {
        let c = ink ?? Theme.text2
        let pose = reduce ? Pose(glow: motion == .still ? 1 : 0.6) : pose(i, now)
        return ZStack {
            if motion == .hollow { Circle().strokeBorder(c.opacity(0.7), lineWidth: max(1, size * 0.2)) }
            Circle().fill(c).opacity(pose.glow)
        }
        .frame(width: size, height: size)
        .offset(x: pose.x, y: pose.y)
    }

    private struct Pose {
        var x: CGFloat = 0
        var y: CGFloat = 0
        var glow: Double = 1
    }

    private func pose(_ i: Int, _ now: TimeInterval) -> Pose {
        let lag = Double(i) * 0.16
        switch motion {
        case .wave:
            let p = Self.phase(now - lag, 1.25)
            let lift = p < 0.6 ? sin(p / 0.6 * .pi) : 0
            return Pose(y: -CGFloat(lift) * size * 0.55, glow: 0.45 + 0.55 * lift)
        case .flow:
            let p = Self.phase(now - lag, 1)
            return Pose(x: CGFloat(p - 0.5) * size, glow: 0.2 + 0.8 * sin(p * .pi))
        case .breathe:
            return Pose(glow: 0.3 + 0.55 * (sin(now / 2.6 * 2 * .pi) + 1) / 2)
        case .hollow:
            return Pose(glow: 0.6 * sin(Self.phase(now - Double(i) * 0.3, 1.8) * .pi))
        case .still:
            return Pose()
        }
    }

    /// Where `t` is in a cycle of `period` seconds, from 0 to 1.
    private static func phase(_ t: TimeInterval, _ period: TimeInterval) -> Double {
        let p = t.truncatingRemainder(dividingBy: period) / period
        return p < 0 ? p + 1 : p
    }
}

/// What the presence bubble says an agent is doing.
public enum PresenceMode: Sendable {
    case think, tool, send, wait, ask, offline

    var motion: DotMotion {
        switch self {
        case .think, .tool: .wave
        case .send: .flow
        case .wait: .breathe
        case .ask: .still
        case .offline: .hollow
        }
    }
}

/// The presence bubble (design system 63): one soft capsule at the end of an agent's turn, the same height in every
/// state. Thinking is the dots alone; words join them only when they say something the dots cannot ("Reading
/// pay.ts", "To Fix currency", "linux-01 · 2m 10s"). Waiting for you is the one state that takes the accent.
public struct PresenceBubble: View {
    private let mode: PresenceMode
    private let label: String

    public init(_ mode: PresenceMode, label: String = "") {
        self.mode = mode
        self.label = label
    }

    public var body: some View {
        let asks = mode == .ask
        HStack(spacing: Theme.mac ? 8 : 10) {
            Dots(mode.motion, size: Theme.mac ? 6 : 7, ink: asks ? Theme.onAccent : nil)
            if !label.isEmpty {
                Text(label)
                    .font(.scaled(size: Theme.mac ? 13 : 16, weight: asks ? .semibold : .regular))
                    .foregroundStyle(asks ? Theme.onAccent : Theme.text2)
                    .lineLimit(1)
                    .truncationMode(.middle)
                    .contentTransition(.opacity)
                    .transition(.opacity)
            }
        }
        .padding(.horizontal, Theme.mac ? 12 : 15)
        .frame(height: Theme.mac ? 32 : 40)
        .background(Capsule().fill(asks ? Theme.accent : Theme.bg2))
        .animation(.spring(duration: 0.36, bounce: 0.25), value: label)
        .animation(.easeOut(duration: 0.3), value: mode)
    }
}

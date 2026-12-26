import Components
import SwiftUI

public struct Face: View {
    public enum Seat: Sendable { case head, whole, large, hand }

    private let look: Look?
    private let item: String
    private let mood: Mood?
    private let size: CGFloat
    private let seat: Seat
    private let label: String?
    @State private var living = Living()
    @Environment(\.colorScheme) private var scheme
    @Environment(\.displayScale) private var density
    @Environment(\.accessibilityReduceMotion) private var reduce
    @Environment(\.stillGlass) private var still

    public init(_ look: Look? = nil, mood: Mood? = nil, size: CGFloat, seat: Seat = .head, item: String? = nil, label: String? = nil) {
        self.look = look
        self.item = seat == .head ? "" : item ?? look?.item ?? ""
        self.mood = mood
        self.size = size
        self.seat = seat
        self.label = label
    }

    public init(_ look: Look?, doing work: Work, size: CGFloat, label: String? = nil) {
        self.init(look, mood: work.mood, size: size, seat: work.item.isEmpty ? .head : .hand, item: work.item, label: label)
    }

    public var body: some View {
        let place = Place(room: size, density: density, large: seat == .large, hand: seat == .hand)
        let paper = Living.Paper(pixels: place.pixels, dots: min(3, max(1, density)), dark: scheme == .dark, atOnce: still)
        let calm = still || reduce || ProcessInfo.processInfo.isLowPowerModeEnabled
        let moves = living.finishes(mood) || mood != nil
        let wants = HeadLook(
            hat: look?.hat ?? "classic", color: look?.color ?? "clear", item: item, mood: mood ?? .ready, still: !moves, hand: seat == .hand)
        let loads = living.loads
        TimelineView(.animation(minimumInterval: 1.0 / 60, paused: calm || !moves)) { time in
            let version = living.beat(wants, paper, at: time.date, calm: calm, toward: toward)
            Portrait(living: living, paper: paper, version: version &+ loads).equatable()
        }
        .frame(width: place.width, height: place.width)
        .offset(x: place.left, y: place.top)
        .frame(width: size, height: size, alignment: .topLeading)
        .allowsHitTesting(false)
        .modifier(Watched(on: follows, living: living))
        .task(id: mood) {
            guard mood == nil, living.finishing else { return }
            try? await Task.sleep(for: .seconds(Living.restsAfter))
            if !Task.isCancelled { living.rest() }
        }
        .accessibilityElement()
        .accessibilityHidden(label == nil)
        .accessibilityLabel(label ?? "")
        .accessibilityAddTraits(.isImage)
    }

    private var follows: Bool { seat == .large || seat == .whole }

    private var toward: (x: Double, z: Double)? {
        let frame = living.frame
        guard follows, let at = Pointer.shared.now, frame.width > 0 else { return nil }
        let x = (at.x - frame.midX) / frame.width
        let z = (frame.midY - at.y) / frame.height
        let far = max(0.001, hypot(x, z))
        let k = min(1, far * 1.7)
        return (x / far * k * 0.55, z / far * k * 0.5)
    }
}

private struct Watched: ViewModifier {
    let on: Bool
    let living: Living

    func body(content: Content) -> some View {
        if on {
            content.onGeometryChange(for: CGRect.self) {
                $0.frame(in: .global)
            } action: {
                living.frame = $0
            }
        } else {
            content
        }
    }
}

private struct Portrait: View, Equatable {
    let living: Living
    let paper: Living.Paper
    let version: Int

    nonisolated static func == (a: Self, b: Self) -> Bool { a.version == b.version && a.paper == b.paper }

    var body: some View {
        let painter = living.painter(paper)
        Canvas { context, _ in painter?.paint(context) }
    }
}

@MainActor
public final class Pointer {
    public static let shared = Pointer()
    private var at: CGPoint?
    private var seen = Date.distantPast

    var now: CGPoint? { Date().timeIntervalSince(seen) < 2.5 ? at : nil }

    public func moved(to point: CGPoint) {
        at = point
        seen = Date()
    }
}

extension EnvironmentValues {
    @Entry public var stillGlass = false
}

extension View {
    public func watchesPointer() -> some View {
        onContinuousHover(coordinateSpace: .global) { phase in
            if case .active(let at) = phase { Pointer.shared.moved(to: at) }
        }
    }
}

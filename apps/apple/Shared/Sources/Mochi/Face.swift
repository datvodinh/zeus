import Components
import SwiftUI

public struct Face: View {
    public enum Seat: Sendable { case head, whole, large, hand }

    public static var calm = false

    private let look: Look?
    private let item: String?
    private let mood: Mood?
    private let size: CGFloat
    private let seat: Seat
    private let label: String?
    @State private var frame = CGRect.zero
    @Environment(\.colorScheme) private var scheme
    @Environment(\.displayScale) private var density
    @Environment(\.accessibilityReduceMotion) private var reduce
    @Environment(\.stillGlass) private var still

    public init(_ look: Look? = nil, mood: Mood? = nil, size: CGFloat, seat: Seat = .head, item: String? = nil, label: String? = nil) {
        self.look = look
        self.item = item
        self.mood = mood
        self.size = size
        self.seat = seat
        self.label = label
    }

    public init(_ look: Look?, doing work: Work, size: CGFloat, label: String? = nil) {
        self.init(look, mood: work.mood, size: size, seat: work.item.isEmpty ? .head : .hand, item: work.item, label: label)
    }

    public var body: some View {
        let place = Place(room: size, density: density, large: seat == .large)
        drawn(place)
            .frame(width: place.width, height: place.width)
            .offset(x: place.left, y: place.top)
            .frame(width: size, height: size, alignment: .topLeading)
            .allowsHitTesting(false)
            .accessibilityElement()
            .accessibilityHidden(true, isEnabled: label == nil)
            .accessibilityLabel(label ?? "")
            .accessibilityAddTraits(.isImage)
    }

    @ViewBuilder private func drawn(_ place: Place) -> some View {
        let shot = Shot(look, mood, item: item, seat, on: Paper(place, density: density, dark: scheme == .dark))
        let follows = seat == .large || seat == .whole
        if still {
            Print(shot: shot)
        } else {
            let calm = Self.calm || reduce || ProcessInfo.processInfo.isLowPowerModeEnabled
            StageView(act: Act(shot: shot, moves: mood != nil, calm: calm, follows: follows), frame: frame)
                .onGeometryChange(for: CGRect.self) {
                    follows ? $0.frame(in: .global) : .zero
                } action: {
                    frame = $0
                }
        }
    }
}

extension Shot {
    fileprivate init(_ look: Look?, _ mood: Mood?, item: String? = nil, _ seat: Face.Seat, on paper: Paper) {
        let item = seat == .head ? "" : item ?? look?.item ?? ""
        self.look = HeadLook(hat: look?.hat ?? "classic", color: look?.color ?? "clear", item: item, mood: mood ?? .ready, hand: seat == .hand)
        self.paper = paper
    }
}

extension Paper {
    fileprivate init(_ place: Place, density: Double, dark: Bool) {
        self.init(pixels: place.pixels, dots: min(3, max(1, density)), dark: dark)
    }
}

private struct Readies: ViewModifier {
    @Environment(\.colorScheme) private var scheme
    @Environment(\.displayScale) private var density
    let look: Look?
    let mood: Mood?
    let size: CGFloat
    let seat: Face.Seat

    func body(content: Content) -> some View {
        let place = Place(room: size, density: density, large: seat == .large)
        let shot = Shot(look, mood, seat, on: Paper(place, density: density, dark: scheme == .dark))
        content.task(id: shot) {
            await Task.detached(priority: .utility) { _ = Still.stills(Still.sprites(shot), shot.paper) }.value
        }
    }
}

private struct Print: View {
    let shot: Shot

    var body: some View {
        Canvas { context, _ in
            for sprite in Still.sprites(shot) {
                guard let sprite, let image = Pictures.shared.image(sprite.art) else { continue }
                var sheet = context
                sheet.scaleBy(x: 1 / shot.paper.dots, y: 1 / shot.paper.dots)
                sheet.concatenate(sprite.at)
                sheet.opacity = max(0, min(1, sprite.strength))
                sheet.draw(Image(decorative: image, scale: 1).interpolation(.high), in: CGRect(x: 0, y: 0, width: 1, height: 1))
            }
        }
    }
}

@MainActor
public final class Pointer {
    public static let shared = Pointer()
    private let stages = NSHashTable<Stage>.weakObjects()

    func join(_ stage: Stage) { stages.add(stage) }

    public func moved(to point: CGPoint) {
        for stage in stages.allObjects { stage.look(at: point) }
    }
}

extension EnvironmentValues {
    @Entry public var stillGlass = false
}

extension View {
    /// Draws a face before it shows, so that the page this leads to has it in its first picture.
    public func readies(_ look: Look?, mood: Mood? = nil, size: CGFloat, seat: Face.Seat = .head) -> some View {
        modifier(Readies(look: look, mood: mood, size: size, seat: seat))
    }

    public func watchesPointer() -> some View {
        onContinuousHover(coordinateSpace: .global) { phase in
            if case .active(let at) = phase { Pointer.shared.moved(to: at) }
        }
    }
}

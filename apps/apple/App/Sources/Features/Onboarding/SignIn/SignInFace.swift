import AppRules
import DesignSystem
import Mochi
import SwiftUI

/// The mascot of the sign-in window. It shakes its head when you are refused, and flies to your button in the app and back.
struct SignInFace: View {
    private struct Shake {
        var x = 0.0
        var turn = 0.0
    }

    @Environment(\.accessibilityReduceMotion) private var reduce
    @State private var home = CGRect.zero
    let gate: Gate
    let size: CGFloat

    var body: some View {
        Yields(size: size, least: 96) { Face(mood: mood, size: size, seat: .large) }
            .keyframeAnimator(initialValue: Shake(), trigger: reduce ? 0 : gate.refusals) { face, shake in
                face.rotationEffect(.degrees(shake.turn)).offset(x: shake.x)
            } keyframes: { _ in
                KeyframeTrack(\.x) {
                    CubicKeyframe(-9, duration: 0.1)
                    CubicKeyframe(8, duration: 0.13)
                    CubicKeyframe(-5, duration: 0.13)
                    CubicKeyframe(3, duration: 0.1)
                    CubicKeyframe(0, duration: 0.06)
                }
                KeyframeTrack(\.turn) {
                    CubicKeyframe(-2, duration: 0.1)
                    CubicKeyframe(2, duration: 0.13)
                    CubicKeyframe(-1, duration: 0.13)
                    CubicKeyframe(0, duration: 0.16)
                }
            }
            .modifier(Arrives(here: gate.moment != .out, after: 0.08, seconds: 0.76, scale: 0.82, blur: 0))
            .modifier(Flies(gone: gate.isOpen ? 1 : 0, flight: flight))
            .animation(flight == nil ? .fade : .linear(duration: gate.moment == .leaves ? 0.64 : 0.72), value: gate.isOpen)
            .onGeometryChange(for: CGRect.self) {
                $0.frame(in: .global)
            } action: {
                home = $0
            }
    }

    private var mood: Mood {
        switch gate.moment {
        case .rests: .hello
        case .waits: .listen
        case .checks: .done
        case .fails: .error
        case .away, .out, .enters, .seated, .leaves: .ready
        }
    }

    private var flight: Flight? {
        guard !reduce, gate.flies, let seat = gate.seat, home.height > 0 else { return nil }
        let shrinks = Face.shrinks(large: Double(min(size, home.height)), to: Double(seat.height))
        return Flight(x: Double(seat.midX - home.midX), y: Double(seat.midY - home.midY) - shrinks.lift, scale: shrinks.scale)
    }
}

private struct Flies: ViewModifier, Animatable {
    var gone: Double
    let flight: Flight?

    nonisolated var animatableData: Double {
        get { gone }
        set { gone = newValue }
    }

    func body(content: Content) -> some View {
        let at = flight?.at(gone)
        content
            .scaleEffect(at?.scale ?? 1)
            .offset(x: at?.x ?? 0, y: at?.y ?? 0)
            .opacity(flight == nil ? 1 - gone : 1)
    }
}

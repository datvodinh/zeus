import Accessibility
import ClientKit
import DesignSystem
import SwiftUI

/// The sign-in window over the app: how it opens, waits, lets you in and comes back when you sign out. While it lets you in the
/// app is built behind it, and it opens once the app has something to show.
@MainActor
@Observable
final class Gate {
    enum Moment {
        case away, out, rests, waits, checks, fails, enters
        /// The mascot is on your button in the app, and then on its way back to the window.
        case seated, leaves
    }

    private(set) var moment = Moment.away
    private(set) var state: AuthState?
    private(set) var error = ""
    private(set) var refusals = 0
    /// Whether the window comes back from the app, and not from nothing.
    private(set) var returns = false
    /// Whether the app has your button on screen, for the mascot to fly to.
    private(set) var flies = false
    /// Where that button's face is in the window.
    @ObservationIgnored var seat: CGRect?
    @ObservationIgnored private var play: Task<Void, Never>?

    var stands: Bool { moment != .away }
    var asks: Bool { moment == .rests || moment == .fails }
    var isHere: Bool { asks || moment == .waits || moment == .checks }
    var isOpen: Bool { moment == .enters || moment == .seated }
    /// Whether what is behind the window shows, or soon will.
    var showsApp: Bool { isOpen || moment == .checks || moment == .leaves }

    func follows(_ model: AppModel) {
        switch model.phase {
        case .signedOut(let now): comes(now)
        case .signedIn: if asks || moment == .waits || moment == .out { letsIn(model) }
        default: goes()
        }
    }

    func tries(waiting: Bool) { turn(to: waiting ? .waits : .rests) }

    func rests() { turn(to: .rests) }

    func fails(_ words: String) {
        guard isHere else { return }
        error = words
        refusals += 1
        turn(to: .fails)
        AccessibilityNotification.Announcement(words).post()
    }

    func leaves(_ model: AppModel) async {
        guard !stands, case .signedIn(var was) = model.phase else {
            await model.signOut()
            return
        }
        was.setup = false
        state = was
        error = ""
        returns = true
        flies = seat != nil && !Animation.still
        moment = .seated
        await pause(60)
        withAnimation(.opens) { moment = .leaves }
        let lands = Task { await pause(flies ? 640 : 0) }
        await pause(Animation.still ? 200 : 440)
        await model.signOut()
        await lands.value
        guard moment == .leaves else { return }
        guard case .signedOut(let now) = model.phase else {
            goes()
            return
        }
        state = now
        withAnimation(.opens) { moment = .rests }
    }

    private func comes(_ now: AuthState) {
        state = now
        guard moment == .away || moment == .checks || moment == .enters else { return }
        play?.cancel()
        error = ""
        returns = false
        moment = .out
        play = Task {
            await pause(260)
            guard !Task.isCancelled else { return }
            withAnimation(.opens) { moment = .rests }
        }
    }

    private func letsIn(_ model: AppModel) {
        play?.cancel()
        play = Task {
            await WebAuth.closes()
            guard !Task.isCancelled else { return }
            withAnimation(.turns) { moment = .checks }
            await pause(800)
            for _ in 0..<40 where !(model.projectsLoaded && model.settings != nil) { await pause(50) }
            guard !Task.isCancelled else { return }
            flies = seat != nil && !model.onboarding && !Animation.still
            withAnimation(.opens) { moment = .enters }
            await pause(Animation.still ? 200 : 780)
            if !Task.isCancelled { goes() }
        }
    }

    private func goes() {
        play?.cancel()
        moment = .away
        state = nil
        error = ""
    }

    private func turn(to next: Moment) {
        guard isHere, moment != .checks else { return }
        withAnimation(.turns) { moment = next }
    }

    private func pause(_ ms: Int) async { try? await Task.sleep(for: .milliseconds(ms)) }
}

/// Your button's face in the app. It is away while the mascot of the sign-in window is there, since the two are one. When
/// the mascot fades instead of flying, this one fades the other way.
struct GateSeat: ViewModifier {
    let gate: Gate

    func body(content: Content) -> some View {
        let away = gate.stands && (gate.flies || !gate.isOpen)
        content
            .opacity(away ? 0 : 1)
            .animation(gate.flies ? nil : .fade, value: away)
            .onGeometryChange(for: CGRect.self) {
                $0.frame(in: .global)
            } action: {
                gate.seat = $0
            }
    }
}

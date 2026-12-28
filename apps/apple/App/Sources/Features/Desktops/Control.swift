import AppRules
import ClientKit
import CoreGraphics
import Observation
import SwiftUI

@MainActor
@Observable
final class Control {
    private(set) var on = false
    var typing = false
    var keys = HeldKeys()
    var at: CGPoint?
    @ObservationIgnored private let desktop: String
    @ObservationIgnored private var took = false
    @ObservationIgnored private var away = false
    @ObservationIgnored private var sends: Task<Void, Never>?

    init(desktop: String) {
        self.desktop = desktop
    }

    func take(_ model: AppModel) async {
        withAnimation(.travel) { on = true }
        do {
            try await model.stepped(drives { $0.takeOver = true })
            took = true
            if !on { hand(model) }
        } catch {
            if !took { leave() }
            if !(error is CancellationError) { model.show(error.localizedDescription) }
        }
    }

    func handBack(_ model: AppModel) {
        guard on else { return }
        leave()
        hand(model)
    }

    func driver(_ was: String?, _ now: String?) {
        if on, was == "you", now != "you", !away { leave() }
    }

    func phase(_ now: ScenePhase, driver: String?, _ model: AppModel) {
        if now == .background, on {
            away = true
            Task { _ = try? await model.client?.send(drives { $0.background = true }) }
        } else if now == .active, away {
            away = false
            guard on else { return }
            if driver == "you" {
                Task { await take(model) }
            } else {
                leave()
                model.show("Control ended after 2 min away")
            }
        }
    }

    func send(_ event: ScreenInputEvent, _ model: AppModel) {
        guard on, let client = model.client else { return }
        let e = event.with(&keys)
        let params = Params.screenInput(
            .with {
                $0.desktop = desktop
                $0.action = e.action
                $0.x = Int32(e.x)
                $0.y = Int32(e.y)
                $0.toX = Int32(e.toX)
                $0.toY = Int32(e.toY)
                $0.text = e.text
                $0.dy = Int32(e.dy)
                $0.button = e.button
                $0.mods = e.mods
            })
        let before = sends
        sends = Task {
            await before?.value
            _ = try? await client.send(params)
        }
    }

    private func leave() {
        withAnimation(.travel) {
            on = false
            typing = false
        }
        took = false
        keys = HeldKeys()
        at = nil
    }

    private func hand(_ model: AppModel) { Task { _ = try? await model.client?.send(drives { $0.takeOver = false }) } }

    private func drives(_ change: (inout Protocol_V1_ScreenControl) -> Void) -> Params {
        .screenControl(
            .with {
                $0.desktop = desktop
                change(&$0)
            })
    }
}

import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct OnboardingFlow: View {
    private enum Step { case passkey, machine, agents }

    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @State private var chosen: Step?
    @State private var adding = false
    @State private var moved = false
    @State private var starting = false

    private var first: Step {
        guard case .signedIn(let state) = model.phase else { return .machine }
        return state.passkeys == 0 && (state.recoveryCodes ?? 0) == 0 ? .passkey : .machine
    }

    var body: some View {
        let step = chosen ?? first
        let joined = client.fleet().machines.contains { $0.status == "approved" }
        page(step, joined)
            .sheet(isPresented: $adding) { AddMachineSheet() }
            .modifier(FirstProject(on: $starting) { project in Task { await done(project) } })
            .onAppear { chosen = step }
            .onChange(of: joined && !adding && step == .machine, initial: true) { _, on in
                guard on, !moved else { return }
                moved = true
                chosen = .agents
            }
            .task { await client.watching([Streams.fleet]) }
    }

    @ViewBuilder private func page(_ step: Step, _ joined: Bool) -> some View {
        switch step {
        case .passkey:
            AddPasskeyStep {
                Task {
                    await model.refresh()
                    chosen = .machine
                }
            }
        case .machine:
            FirstMachine(joined: joined, add: add, next: { chosen = .agents }, skip: { Task { await done(nil) } })
        case .agents:
            FirstAgent(back: back, next: { starting = true })
        }
    }

    private func add() {
        moved = false
        adding = true
    }

    private func back() {
        moved = true
        chosen = .machine
    }

    private func done(_ project: String?) async {
        if let project { nav.select(.chat(project)) }
        await model.loadProjects()
        guard var settings = model.settings else { return }
        settings.onboarded = true
        await model.saveSettings(settings)
    }
}

private struct FirstProject: ViewModifier {
    @Binding var on: Bool
    let done: (String?) -> Void
    @State private var made: String?

    func body(content: Content) -> some View {
        #if os(iOS)
            if Kit.wide { sheet(content) } else { content.fullScreenCover(isPresented: $on, onDismiss: leave) { NewProjectPage(created: took) } }
        #else
            sheet(content)
        #endif
    }

    private func sheet(_ content: Content) -> some View {
        content.sheet(isPresented: $on, onDismiss: leave) { NewProjectDialog(later: true, created: took) }
    }

    private func took(_ project: String) {
        made = project
        done(project)
    }

    private func leave() {
        if made == nil { done(nil) }
    }
}

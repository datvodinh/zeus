import ClientKit
import CoreFFI
import DesignSystem
import Mochi
import SwiftUI

struct NewThreadPage: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let project: String
    @State private var words = ""
    @State private var machine = ""
    @State private var harness = ""
    @State private var picked = ""
    @State private var busy = false
    @State private var dictation = Dictation()
    @FocusState private var focused: Bool

    var body: some View {
        ZStack {
            Color.clear.contentShape(Rectangle()).modifier(TouchClosesKeyboard())
            if Kit.wide { Face(model.look(project), mood: .hello, size: 96, seat: .whole).padding(.bottom, 60) }
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .safeAreaBar(edge: .bottom, spacing: 0) { Dock { box } }
        .screen()
        .bar(
            BarName(name: Kit.wide ? "New Thread" : "New thread", look: Kit.wide ? nil : model.look(project), id: "thread-capsule")
        )
        .region("new-thread-page")
        .onAppear {
            words = nav.threadWords
            nav.threadWords = ""
            focused = true
        }
        .onDisappear { if dictation.on { dictation.cancel() } }
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
    }

    private var box: some View {
        VStack(alignment: .leading, spacing: 6) {
            WordsField(
                label: "What should it do?", text: dictation.on ? .constant(dictation.joined(words)) : $words, most: Kit.pick(7, pad: 9, mac: 10),
                id: "new-thread-goal", send: start
            )
            .focused($focused)
            .disabled(dictation.on)
            .padding(.horizontal, Kit.pick(8, pad: 6, mac: 6))
            .frame(maxWidth: .infinity, minHeight: Kit.wide ? 66 : 30, alignment: .topLeading)
            HStack(spacing: 6) {
                MachinePill(machine: $machine)
                ModelPill(
                    pick: ModelPick(harness: harness, model: picked, agents: ModelPick.threadAgents) { agent, model in
                        harness = agent
                        picked = model
                    })
                Spacer(minLength: 0)
                Ends(dictation: dictation, full: !said.isEmpty || dictation.on, busy: busy, hear: hear, send: start)
            }
        }
        .padding(.horizontal, Kit.pick(12, pad: 8, mac: 12))
        .padding(.top, Kit.pick(12, pad: 14, mac: 12))
        .padding(.bottom, Kit.pick(5, pad: 8, mac: 10))
        .padding(.trailing, Kit.pick(-7, pad: 0, mac: 0))
        .contentShape(Rectangle())
        .onTapGesture { focused = true }
    }

    private var said: String { words.trimmingCharacters(in: .whitespacesAndNewlines) }

    private func hear() {
        if dictation.on { words = dictation.ends(words) } else { Task { await dictation.start() } }
    }

    private func start() {
        if dictation.on { words = dictation.ends(words) }
        guard !busy, !said.isEmpty else { return }
        busy = true
        Task {
            let answer = await model.run(
                .threadSpawn(
                    .with {
                        $0.project = project
                        $0.goal = said
                        $0.harness = harness
                        $0.model = picked
                        if !machine.isEmpty { $0.needs.prefer = [machine] }
                    }))
            busy = false
            guard case .threadDetail(let made)? = answer?.result else { return }
            model.haptic(.send)
            nav.replaceTop(with: .thread(made.thread.id))
        }
    }
}

private struct MachinePill: View {
    @Environment(Client.self) private var client
    @Binding var machine: String

    var body: some View {
        Menu {
            Picker("Runs on", selection: $machine) {
                ForEach([""] + client.fleet().workers, id: \.self) { Text($0.isEmpty ? FleetView.anyMachine : $0).tag($0) }
            }
            .pickerStyle(.inline)
        } label: {
            Pill(words: machine.isEmpty ? FleetView.anyMachine : machine)
        }
        .menuStyle(.button)
        .buttonStyle(.press)
        .menuIndicator(.hidden)
        .accessibilityLabel("Runs on: \(machine.isEmpty ? FleetView.anyMachine : machine)")
        .accessibilityIdentifier("machine-pill")
    }
}

extension FleetView {
    static let anyMachine = "Any machine"

    var workers: [String] { machines.filter { $0.status == "approved" && $0.role == "computer" }.map(\.name) }
}

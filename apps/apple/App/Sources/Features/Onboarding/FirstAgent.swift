import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct FirstAgent: View {
    private struct Found: Identifiable {
        let harness: String
        let on: String
        let ready: String?

        var id: String { harness }
    }

    private struct Signing: Identifiable {
        let harness: String
        let machine: String

        var id: String { harness }
    }

    @Environment(Client.self) private var client
    let back: () -> Void
    let next: () -> Void
    @State private var signing: Signing?

    var body: some View {
        let found = found
        Group {
            if Kit.wide {
                VStack(spacing: 24) {
                    ViewThatFits(in: .vertical) {
                        list(found)
                        ScrollView { list(found) }
                    }
                    .frame(maxWidth: 420)
                    foot
                }
            } else {
                ScrollView { list(found).padding(.top, 66).padding(.horizontal, 16) }
                    .scrollBounceBehavior(.basedOnSize)
                    .safeAreaInset(edge: .bottom, spacing: 0) { foot.padding(.top, 10) }
            }
        }
        .modifier(IntroPage(id: "connect", back: back))
        .sheet(item: $signing) { SignInSheet(harness: $0.harness, machine: $0.machine) }
        .task {
            while !Task.isCancelled {
                _ = try? await client.loadWorkers()
                try? await Task.sleep(for: .seconds(15))
            }
        }
    }

    private var foot: some View {
        IntroFoot {
            Button("Continue", action: next).buttonStyle(Capsules.main.first).accessibilityIdentifier("continue")
        }
    }

    private func list(_ found: [Found]) -> some View {
        VStack(spacing: Kit.pick(28, pad: 24, mac: 20)) {
            Text("Who does the work?").words(.title).foregroundStyle(Theme.text).multilineTextAlignment(.center).balanced()
                .accessibilityAddTraits(.isHeader)
            if !found.isEmpty {
                Rows { ForEach(found, content: row) }
            } else if client.fleet().loaded {
                Text("No agent on your machine yet. Install Claude Code or Codex there, and it shows here within a minute.")
                    .words(Kit.wide ? .chat : .body)
                    .foregroundStyle(Theme.text2)
                    .multilineTextAlignment(.center)
                    .balanced()
                    .frame(maxWidth: CGFloat(300).grown)
                    .accessibilityIdentifier("connect-how")
            }
        }
    }

    @ViewBuilder private func row(_ at: Found) -> some View {
        let signs = at.ready == nil && SignInSheet.signsIn(at.harness)
        AgentRow(
            harness: at.harness, line: at.ready.map { "Found on \($0)" } ?? "Sign in to use it", signIn: signs,
            action: signs ? { signing = Signing(harness: at.harness, machine: at.on) } : nil
        ) {
            if at.ready != nil { Tick(on: true) }
        }
        .accessibilityIdentifier("first-\(at.harness)")
    }

    private var found: [Found] {
        let joined = client.fleet().machines.filter { $0.status == "approved" }
        let all = AgentPlace.order.filter { $0 != "computer-use" }.compactMap { harness -> Found? in
            let has = joined.filter { $0.harnesses.contains(harness) }
            guard let first = has.first else { return nil }
            let state = { (m: MachineVm) in client.info(m.id)?.signIn(harness)?.state }
            let ready = has.first { state($0) == "yes" } ?? has.first { state($0) != "no" }
            return Found(harness: harness, on: first.name, ready: ready?.name)
        }
        return all.filter { $0.ready != nil } + all.filter { $0.ready == nil }
    }
}

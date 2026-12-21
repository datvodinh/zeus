import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// Where a thread's Details open: over the thread in the Mac's pane (design system 03, The pane), and as a sheet on
/// an iPhone and an iPad.
struct ThreadDetailsHost: ViewModifier {
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let id: String

    func body(content: Content) -> some View {
        let shown = nav.inspector && nav.top(.thread(id))
        #if os(macOS)
            content.overlay {
                if shown { ThreadInspector(tv: client.thread(id), id: id).background(Theme.bg) }
            }
        #else
            content.sheet(isPresented: Binding(get: { shown }, set: { if !$0 { nav.inspector = false } })) {
                ThreadInspector(tv: client.thread(id), id: id)
                    .navBackground(Theme.bg2)
                    .presentationDetents([.medium, .large])
            }
        #endif
    }
}

struct ThreadInspector: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let tv: ThreadView
    let id: String

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 14) {
                sheetHeader
                controls
                DetailsGroup(tv: tv)
            }
            .padding(.horizontal, 16)
            .padding(.vertical, 14)
        }
        .scrollContentBackground(.hidden)
        .environment(\.groupFill, Theme.bg3)
        #if os(iOS)
            .presentationBackground(Theme.bg2)
        #endif
        .region("thread-inspector")
    }

    @ViewBuilder
    private var sheetHeader: some View {
        if DeskLook.pointer {
            HStack {
                Text("Details").font(.mac(size: DeskLook.title, weight: .semibold)).foregroundStyle(Theme.text)
                Spacer()
                Button {
                    nav.inspector = false
                } label: {
                    Image(systemName: "xmark").font(.mac(size: DeskLook.small, weight: .semibold)).foregroundStyle(Theme.text2)
                        .frame(width: DeskLook.control, height: DeskLook.control)
                        .deskHover(RoundedRectangle(cornerRadius: DeskLook.rowRadius, style: .continuous))
                }
                .buttonStyle(.plain)
                .help("Close")
                .accessibilityLabel("Close")
                .accessibilityIdentifier("details-close")
            }
        } else {
            phoneHeader
        }
    }

    private var phoneHeader: some View {
        ZStack {
            Text("Details").font(Theme.F.headline)
            HStack {
                Button {
                    nav.inspector = false
                } label: {
                    Image(systemName: "xmark").font(.scaled(size: 17, weight: .semibold)).frame(width: 44, height: 44)
                }
                .buttonStyle(.plain)
                .glassEffect(Theme.glass.interactive(), in: .circle)
                .accessibilityLabel("Close")
                Spacer()
            }
        }
        .padding(.bottom, 4)
    }

    @ViewBuilder
    private var controls: some View {
        if let t = tv.thread {
            HStack(spacing: 8) {
                if t.state == "paused" {
                    Button {
                        act(t.id, "resume")
                    } label: {
                        Text("Resume").frame(maxWidth: .infinity)
                    }
                    .buttonStyle(.pill).accessibilityIdentifier("resume")
                } else if t.state == "working", t.active {
                    Button {
                        act(t.id, "pause")
                    } label: {
                        Text("Pause").frame(maxWidth: .infinity)
                    }
                    .buttonStyle(.pill).accessibilityIdentifier("pause")
                }
            }
        }
    }

    private func act(_ thread: String, _ action: String) {
        Task {
            await model.run(
                .threadAct(
                    .with {
                        $0.thread = thread
                        $0.action = action
                    }))
        }
    }
}

struct DetailsGroup: View {
    @Environment(AppModel.self) private var model
    let tv: ThreadView

    private static let inboundWord = ["accept": "Accept", "ask": "Ask", "refuse": "Refuse"]

    var body: some View {
        if let t = tv.thread {
            let inherited = (model.settings?.inbound).flatMap { $0.isEmpty ? nil : $0 } ?? "accept"
            let last = tv.runs.last
            let current = t.model.isEmpty ? (last?.model ?? "") : t.model
            Group2 {
                Cell("Running on", value: last?.machineName ?? "—")
                if let moved = moved() {
                    Sep()
                    Cell("Moved from \(moved.0) to \(moved.1)").accessibilityIdentifier("moved")
                }
                Sep()
                Cell("Agent", value: Fmt.harness(t.harness))
                Sep()
                ModelCell(harness: t.harness, selected: current, retired: true) { m in
                    Task {
                        await model.run(
                            .threadSetModel(
                                .with {
                                    $0.thread = t.id
                                    $0.model = m
                                }))
                    }
                }
                Sep()
                Cell("State", value: stateWord(t))
                Sep()
                Cell(label: "Thread messages") {
                    Picker(
                        "Thread messages",
                        selection: Binding(
                            get: { t.inbound },
                            set: { v in
                                Task {
                                    await model.run(
                                        .threadSetInbound(
                                            .with {
                                                $0.thread = t.id
                                                $0.inbound = v
                                            }))
                                }
                            })
                    ) {
                        Text("\(Self.inboundWord[inherited] ?? inherited) · Default").tag("")
                        ForEach(["accept", "ask", "refuse"], id: \.self) { Text(Self.inboundWord[$0] ?? $0).tag($0) }
                    }
                    .labelsHidden()
                    .pickerStyle(.menu)
                    .fixedSize()
                    .accessibilityIdentifier("inbound")
                }
            }
            .region("details")
            if !tv.runs.isEmpty {
                Group2(head: "Runs") {
                    ForEach(Array(tv.runs.enumerated()), id: \.element.id) { i, r in
                        if i > 0 { Sep() }
                        Cell(r.machineName, sub: "\(Fmt.clock(r.startedMs)) – \(r.endedMs > 0 ? Fmt.clock(r.endedMs) : "now")")
                    }
                }
            }
        }
    }

    private func stateWord(_ t: ThreadVm) -> String {
        switch t.state {
        case "working": return t.active ? "Working" : "Done"
        case "needs_you": return "Needs you"
        case "review_ready": return "Review ready"
        case "done": return "Done"
        case "failed": return "Failed"
        case "paused": return "Paused"
        default: return t.state.capitalized
        }
    }

    private func moved() -> (String, String)? {
        let names = tv.runs.map(\.machineName)
        for i in stride(from: names.count - 1, to: 0, by: -1) where !names[i].isEmpty && !names[i - 1].isEmpty && names[i] != names[i - 1] {
            return (names[i - 1], names[i])
        }
        return nil
    }
}

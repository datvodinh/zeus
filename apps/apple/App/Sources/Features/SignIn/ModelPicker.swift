import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

#if os(iOS)
    import UIKit
#endif

/// Model: what the harness's CLI lists for the sign-in its runs use, "Default" first (design system 38).
struct ModelPicker: View {
    @Environment(Client.self) private var client
    @Environment(\.dismiss) private var dismiss
    let harness: String
    let selected: String
    /// With agents, the sheet has the Agent row on top and a tap on a model hands back the agent and the model
    /// together (design system 59).
    var agents: [String] = []
    var pickAgent: ((String, String) -> Void)?
    let pick: (String) -> Void
    @State private var list: Protocol_V1_Models?
    @State private var failed = false
    @State private var chosen = ""

    /// The agent whose models are listed: the one chosen in the Agent row, else the one in use.
    private var agent: String { chosen.isEmpty ? (harness.isEmpty ? agents.first ?? "claude-code" : harness) : chosen }

    /// A provider group's label: its display name, with the plan when OpenAI runs on the ChatGPT sign-in.
    private func head(_ provider: String) -> String {
        let name = SignIn.providerName(provider)
        if provider.lowercased() == "openai", let l = client.logins[agent], SignIn.signedIn(l), l.kind == "subscription" {
            return "\(name) \u{00B7} \(SignIn.plan(l))"
        }
        return name
    }

    var body: some View {
        let models = (list?.models ?? []).filter { !$0.hidden }
        VStack(spacing: 0) {
            HStack {
                RoundGlass(action: { dismiss() }) { Image(systemName: "xmark") }
                    .accessibilityIdentifier("models-close")
                Spacer()
                Text("Model").font(.scaled(size: 17, weight: .semibold)).foregroundStyle(Theme.text)
                Spacer()
                if failed || list?.error.isEmpty == false {
                    RoundGlass(action: { Task { await load(refresh: true) } }) { Image(systemName: "arrow.clockwise") }
                        .accessibilityIdentifier("models-retry")
                } else {
                    Color.clear.frame(width: 44, height: 44)
                }
            }
            .padding(.top, 6)
            status
                .font(.scaled(size: 16)).foregroundStyle(Theme.text2)
                .frame(height: 22)
                .padding(.top, -4).padding(.bottom, 12)
                .accessibilityIdentifier("models-status")
            ScrollView {
                VStack(alignment: .leading, spacing: 22) {
                    if !agents.isEmpty {
                        AgentRow(agents: agents, agent: agent) { a in
                            guard a != agent else { return }
                            chosen = a
                            list = nil
                            failed = false
                        }
                    }
                    if list == nil || (models.isEmpty && list?.refreshing == true) {
                        Group2 {
                            ForEach(0..<5, id: \.self) { i in
                                if i > 0 { Sep() }
                                skeletonRow
                            }
                        }
                    } else {
                        Group2 { row(id: "", name: "Default", desc: defaultWords(models), isDefault: false) }
                        ForEach(groups(models), id: \.provider) { g in
                            Group2(head: agent == "opencode" ? head(g.provider) : nil) {
                                ForEach(Array(g.models.enumerated()), id: \.element.id) { i, m in
                                    if i > 0 { Sep() }
                                    row(id: m.id, name: m.name.isEmpty ? m.id : m.name, desc: m.description_p, isDefault: m.isDefault)
                                }
                            }
                        }
                    }
                }
                .environment(\.groupFill, Theme.overlay(0.07))
                .padding(.bottom, 20)
            }
            .scrollIndicators(.hidden)
            .region("model-list")
        }
        .padding(.horizontal, 16)
        .padding(.top, 10)
        .presentationDetents([.large])
        .presentationDragIndicator(.visible)
        .presentationBackground(.regularMaterial)
        .task(id: agent) { await load(refresh: false) }
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
        .onChange(of: client.modelRevs[agent] ?? 0) { _, _ in Task { await load(refresh: false) } }
        .task(id: list?.refreshing == true) {
            guard list?.refreshing == true else { return }
            try? await Task.sleep(for: .seconds(3))
            await load(refresh: false)
        }
    }

    @ViewBuilder
    private var status: some View {
        let name = Fmt.harness(agent)
        if failed || list?.error == "offline" && (list?.models.isEmpty ?? true) {
            Text("No computer is online to ask \(name)")
        } else if let l = list, !l.error.isEmpty {
            Text("Couldn\u{2019}t update \u{00B7} list from \(l.fetchedMs > 0 ? Fmt.date(l.fetchedMs).formatted(.dateTime.month(.abbreviated).day()) : "never")")
        } else if let l = list, l.refreshing {
            HStack(spacing: 8) {
                PulseDot()
                Text(l.models.isEmpty ? "Getting models from \(name)" : "Updating \u{00B7} list from \(SignIn.ago(l.fetchedMs))")
            }
        } else if let l = list, l.fetchedMs > 0 {
            Text("\(name) \u{00B7} updated \(SignIn.ago(l.fetchedMs))")
        } else if list == nil {
            HStack(spacing: 8) {
                PulseDot()
                Text("Getting models from \(name)")
            }
        }
    }

    private var skeletonRow: some View {
        VStack(alignment: .leading, spacing: 10) {
            SkeletonBar(size: .title, width: 140)
            SkeletonBar(size: .text, width: 240)
        }
        .padding(.horizontal, Theme.S.cell)
        .frame(minHeight: 66, alignment: .leading)
    }

    private func row(id: String, name: String, desc: String, isDefault: Bool) -> some View {
        Button {
            if let pickAgent, !agents.isEmpty { pickAgent(agent, id) } else { pick(id) }
            dismiss()
        } label: {
            HStack(spacing: 12) {
                VStack(alignment: .leading, spacing: 2) {
                    HStack(spacing: 8) {
                        Text(name).font(.scaled(size: 19)).foregroundStyle(Theme.text).lineLimit(1)
                        if isDefault {
                            Text("Default").font(.scaled(size: 14, weight: .medium)).foregroundStyle(Theme.text2)
                                .padding(.horizontal, 8).frame(height: 22)
                                .background(Capsule().fill(Theme.overlay(0.1)))
                        }
                    }
                    if !desc.isEmpty {
                        Text(desc).font(.scaled(size: 16)).foregroundStyle(Theme.text2).lineLimit(1)
                    }
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                Image(systemName: "checkmark").font(.scaled(size: 18, weight: .semibold)).foregroundStyle(Theme.text)
                    .frame(width: 22, height: 22)
                    .opacity(chosenRow(id) ? 1 : 0)
            }
            .padding(.horizontal, Theme.S.cell)
            .frame(minHeight: 66)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("model-row")
        .accessibilityValue(id.isEmpty ? "default" : id)
        .accessibilityAddTraits(chosenRow(id) ? .isSelected : [])
    }

    /// The check: the model in use, while the list is of the agent in use.
    private func chosenRow(_ id: String) -> Bool { id == selected && agent == harness }

    private func defaultWords(_ ms: [ModelInfo]) -> String {
        guard let d = ms.first(where: \.isDefault) else { return "\(Fmt.harness(agent)) chooses." }
        return "\(d.name.isEmpty ? d.id : d.name). \(Fmt.harness(agent)) chooses."
    }

    private struct ProviderGroup {
        let provider: String
        let models: [ModelInfo]
    }

    private func groups(_ ms: [ModelInfo]) -> [ProviderGroup] {
        guard agent == "opencode" else { return [ProviderGroup(provider: "", models: ms)] }
        var order: [String] = []
        var by: [String: [ModelInfo]] = [:]
        for m in ms {
            if by[m.provider] == nil { order.append(m.provider) }
            by[m.provider, default: []].append(m)
        }
        return order.map { ProviderGroup(provider: $0, models: by[$0] ?? []) }
    }

    private func load(refresh: Bool) async {
        let asked = agent
        do {
            let got = try await client.models(asked, refresh: refresh)
            // The Agent row may have moved on while this list was on its way.
            guard asked == agent else { return }
            list = got
            failed = false
        } catch {
            if asked == agent { failed = list == nil }
        }
    }
}

/// A Model row that opens the harness's model picker. With `retired`, a model the CLI no longer lists shows the one
/// it falls back to, and "<old> was retired" under it (design system 38).
struct ModelCell: View {
    @Environment(Client.self) private var client
    var label = "Model"
    let harness: String
    let selected: String
    var retired = false
    var id = "model"
    let pick: (String) -> Void
    @State private var open = false
    @State private var list: [ModelInfo] = []

    var body: some View {
        let gone = retired && !selected.isEmpty && !list.isEmpty && !list.contains { $0.id == selected }
        let fallback = list.first(where: \.isDefault).map { $0.name.isEmpty ? $0.id : $0.name } ?? "Default"
        Cell(label, sub: gone ? "\(selected) was retired" : "", value: gone ? fallback : Fmt.model(selected), action: { open = true })
            .accessibilityIdentifier(id)
            .sheet(isPresented: $open) { ModelPicker(harness: harness, selected: gone ? "" : selected, pick: pick) }
            .task(id: harness) {
                if retired, !harness.isEmpty { list = (try? await client.models(harness))?.models ?? [] }
            }
    }
}

/// A group of rows on a well (fill white 7%, radius 22).
struct Well<Content: View>: View {
    var padding = EdgeInsets()
    @ViewBuilder var content: Content

    var body: some View {
        VStack(spacing: 0) { content }
            .padding(padding)
            .frame(maxWidth: .infinity)
            .background(RoundedRectangle(cornerRadius: 22, style: .continuous).fill(Theme.overlay(0.07)))
    }
}

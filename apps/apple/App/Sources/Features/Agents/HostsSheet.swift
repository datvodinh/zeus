import AppRules
import ClientKit
import DesignSystem
import SwiftUI

extension [CoordinatorHost] {
    func with(_ model: String, at i: Int) -> Self {
        var next = self
        next[i] = CoordinatorHost(next[i].harness, model: model)
        return next
    }
}

struct HostsSheet: View {
    @Environment(AppModel.self) private var model

    var body: some View {
        let hosts = model.hosts
        SheetPage("Runs your projects", done: "Done") {
            Lead("The first one runs them. When it is busy, the next one steps in.")
            Rows {
                ForEach(Array(zip(HostOrder<CoordinatorHost>.keys(hosts.map(\.harness)), hosts.indices)), id: \.0) { _, i in
                    HostRow(host: hosts[i], up: i > 0 ? { move(i, to: i - 1) } : nil, remove: hosts.count > 1 ? { remove(i) } : nil) {
                        model.save(hosts: hosts.with($0, at: i))
                    }
                    .draggable("\(i)")
                    .dropDestination(for: String.self) { found, _ in
                        guard let from = found.first.flatMap(Int.init), from != i else { return false }
                        move(from, to: i)
                        return true
                    }
                }
            }
            .region("hosts")
            Rows {
                Menu {
                    ForEach(ModelPick.hostAgents, id: \.self) { harness in
                        Button(Fmt.harness(harness)) { set(model.hosts + [CoordinatorHost(harness)]) }.accessibilityIdentifier("add-\(harness)")
                    }
                } label: {
                    Cell("Add an Agent")
                }
                .menuStyle(.button)
                .buttonStyle(.row)
                .menuIndicator(.hidden)
                .accessibilityIdentifier("add-host")
            }
        }
        .region("hosts-sheet")
    }

    private func set(_ hosts: [CoordinatorHost]) { withAnimation(.settle) { model.save(hosts: hosts) } }

    private func move(_ from: Int, to: Int) { set(HostOrder.moved(model.hosts, from: from, to: to)) }

    private func remove(_ i: Int) { set(model.hosts.enumerated().filter { $0.offset != i }.map(\.element)) }
}

private struct HostRow: View {
    let host: CoordinatorHost
    let up: (() -> Void)?
    let remove: (() -> Void)?
    let pick: (String) -> Void
    @State private var open = false

    private var side: CGFloat { Kit.pick(32, pad: 32, mac: 24) }

    var body: some View {
        let name = Fmt.harness(host.harness)
        HStack(spacing: Kit.pick(12, pad: 12, mac: 10)) {
            AgentMark(harness: host.harness)
            Text(name).words(.body).foregroundStyle(Theme.text).lineLimit(1).frame(maxWidth: .infinity, alignment: .leading)
            Button {
                open = true
            } label: {
                Text(ModelLists.shared.choice(host.harness, host.model)).words(.body).foregroundStyle(Theme.text2).lineLimit(1).contentShape(.rect)
            }
            .buttonStyle(.press)
            .loadsModels(host.harness)
            .accessibilityLabel("Model")
            .accessibilityValue(ModelLists.shared.choice(host.harness, host.model))
            .modifier(OpensModels(pick: ModelPick(harness: host.harness, model: host.model, agents: [host.harness]) { pick($1) }, open: $open))
            HStack(spacing: 0) {
                if let up { RoundButton("chevron.up", label: "Move \(name) up", size: side, action: up).accessibilityIdentifier("host-up") }
                if let remove { RoundButton("xmark", label: "Remove \(name)", size: side, action: remove).accessibilityIdentifier("host-remove") }
            }
            .padding(.trailing, Kit.pick(-8, pad: -8, mac: -6))
            .padding(.vertical, -4)
        }
        .row()
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("host")
    }
}

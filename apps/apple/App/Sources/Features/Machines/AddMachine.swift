import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// Approve a machine waiting to join: its environment and the agents to install.
struct ApproveMachine: View {
    @Environment(AppModel.self) private var model
    let machine: MachineVm
    var onApproved: (() -> Void)?
    @State private var env = "dev"
    @State private var on: Set<String> = []
    @State private var error = ""

    private var offered: [String] {
        (machine.harnesses.isEmpty ? ["claude-code", "codex", "computer-use"] : machine.harnesses).filter { $0 != "script" }
    }

    var body: some View {
        VStack(alignment: .leading, spacing: Theme.S.section) {
            Group2 {
                Cell(machine.name, sub: [machine.os, machine.arch].filter { !$0.isEmpty }.joined(separator: " · "), bold: true)
            }
            Group2(head: "Environment") {
                ForEach(Array([("dev", "Dev"), ("staging", "Staging"), ("prod", "Prod")].enumerated()), id: \.offset) { i, e in
                    if i > 0 { Sep() }
                    Cell(e.1, action: { env = e.0 }) {
                        Image(systemName: "checkmark")
                            .font(.scaled(size: 14, weight: .semibold))
                            .foregroundStyle(Theme.text)
                            .opacity(env == e.0 ? 1 : 0)
                    }
                    .accessibilityIdentifier("env-\(e.0)")
                }
            }
            Group2(head: "Agents to install") {
                ForEach(Array(offered.enumerated()), id: \.offset) { i, h in
                    if i > 0 { Sep() }
                    ToggleCell(label: Fmt.harness(h), isOn: Binding(get: { on.contains(h) }, set: { if $0 { on.insert(h) } else { on.remove(h) } }))
                }
            }
            if !error.isEmpty { Text(error).font(Theme.F.footnote).foregroundStyle(Theme.danger).padding(.horizontal, 16) }
            HStack(spacing: 10) {
                Button("Reject") { decide("revoke") }
                    .buttonStyle(.pillDestructiveLarge)
                    .frame(maxWidth: Theme.mac ? nil : 120)
                    .accessibilityIdentifier("reject")
                if Theme.mac { Spacer() }
                Button("Approve and Add") { decide("approve") }.buttonStyle(.pillPrimaryLarge).accessibilityIdentifier("approve-add")
            }
        }
        .region("approve-machine")
        .onAppear {
            env = machine.env.isEmpty ? "dev" : machine.env
            on = Set(offered.filter { $0 != "codex" })
        }
    }

    private func decide(_ decision: String) {
        Task {
            guard let client = model.client else { return }
            do {
                try await client.send(.machineDecide(.with {
                    $0.machine = machine.id
                    $0.decision = decision
                    $0.env = decision == "approve" ? env : ""
                    $0.harnesses = decision == "approve" ? offered.filter { on.contains($0) } : []
                }))
                if decision == "approve" {
                    model.show("\(machine.name) is ready")
                    onApproved?()
                }
            } catch {
                self.error = error.localizedDescription
            }
        }
    }
}

/// The one command (with its code) that pairs a computer, for Mac, Linux or Windows.
struct PairCommand: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @State private var os = 0
    @State private var code: Protocol_V1_SetupCode?
    @State private var error = ""
    @State private var copied = false


    /// The command in l2 with its pairing code in semibold white.
    private func highlighted(_ cmd: String, code: String) -> AttributedString {
        var a = AttributedString(cmd)
        a.foregroundColor = Theme.text2
        if !code.isEmpty, let r = a.range(of: code) {
            a[r].foregroundColor = Theme.text
            a[r].font = Theme.F.code.weight(.semibold)
        }
        return a
    }

    var body: some View {
        let cmd = code.map { os == 2 ? $0.windowsCommand : $0.command } ?? ""
        VStack(alignment: .leading, spacing: Theme.S.section) {
            Picker("System", selection: $os) {
                ForEach(Array(PairOS.allCases.enumerated()), id: \.offset) { i, o in Text(o.rawValue).tag(i) }
            }
            .pickerStyle(.segmented)
            .labelsHidden()
            .accessibilityIdentifier("pair-os")
            VStack(alignment: .leading, spacing: 14) {
                Text(highlighted(cmd, code: code?.code ?? ""))
                    .font(Theme.F.code)
                    .lineSpacing(6)
                    .textSelection(.enabled)
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .accessibilityIdentifier("command")
                Button {
                    Clipboard.copy(cmd)
                    model.haptic(.success)
                    copied = true
                    Task {
                        try? await Task.sleep(for: .seconds(1.5))
                        copied = false
                    }
                } label: {
                    Label(copied ? "Copied" : "Copy Command", systemImage: "checkmark")
                        .labelStyle(CopyLabel(check: copied))
                }
                .contentTransition(.opacity)
                .animation(.easeOut(duration: 0.15), value: copied)
                .font(.scaled(size: Theme.mac ? 13 : 15, weight: .medium))
                .foregroundStyle(Theme.text)
                .buttonStyle(.plain)
            }
            .padding(.horizontal, 18)
            .padding(.vertical, 16)
            .background(RoundedRectangle(cornerRadius: Theme.R.code, style: .continuous).fill(Theme.group))
            if !error.isEmpty { Text(error).font(Theme.F.footnote).foregroundStyle(Theme.danger).padding(.horizontal, 16) }
        }
        .region("pair-command")
        .task {
            while !Task.isCancelled {
                if code == nil || (code?.expiresMs ?? 0) < Fmt.nowMs() {
                    do {
                        code = try await client.call(.setupCodeCreate(.with { $0.role = "computer"; $0.env = "dev" }),
                                                     { if case .setupCode(let x) = $0 { x } else { nil } })
                    } catch {
                        self.error = error.localizedDescription
                    }
                }
                try? await Task.sleep(for: .seconds(15))
            }
        }
    }
}

enum PairOS: String, CaseIterable {
    case mac = "Mac", linux = "Linux", windows = "Windows"
}

/// Add a Machine: the command, then approve the computer that shows up.
struct AddMachineSheet: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(\.dismiss) private var dismiss
    @State private var known: Set<String>?

    var body: some View {
        let fleet = client.fleet()
        let fresh = fleet.machines.first { m in m.status == "pending" || !(known?.contains(m.id) ?? true) }
        NavigationStack {
            ScrollView {
                VStack(alignment: .leading, spacing: 16) {
                    StepDots(count: 4, current: fresh?.status == "pending" ? 2 : 0)
                    if let fresh, fresh.status == "pending" {
                        ApproveMachine(machine: fresh) { dismiss() }
                    } else {
                        PairCommand()
                        HStack(spacing: 10) {
                            ProgressView().controlSize(.small)
                            Text("Waiting…").font(Theme.F.sub).foregroundStyle(Theme.text2)
                        }
                        .frame(maxWidth: .infinity)
                    }
                }
                .padding(.horizontal, Theme.S.edge)
                .padding(.vertical, 8)
            }
            .scrollContentBackground(.hidden)
            .background(Theme.bg2.ignoresSafeArea())
            .navigationTitle("Add a Machine")
            .inlineTitle()
            .toolbar {
                ToolbarItem(placement: .cancellationAction) { Button("Cancel") { dismiss() } }
            }
        }
        .presentationDetents([.large])
        .sheetStyle()
        .sheetSize(520, 460)
        .onAppear { known = Set(fleet.machines.map(\.id)) }
        .onChange(of: fresh?.status) { _, s in
            if s == "approved" {
                model.haptic(.success)
                dismiss()
            }
        }
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
    }
}

struct StepDots: View {
    let count: Int
    let current: Int

    var body: some View {
        HStack(spacing: 6) {
            ForEach(0..<count, id: \.self) { i in
                Capsule().fill(i == current ? Color.white : Theme.fill).frame(width: 24, height: 4)
            }
        }
        .frame(maxWidth: .infinity)
    }
}

enum Clipboard {
    static func copy(_ s: String) {
        #if os(iOS)
        UIPasteboard.general.string = s
        #else
        NSPasteboard.general.clearContents()
        NSPasteboard.general.setString(s, forType: .string)
        #endif
    }
}

/// "Copy Command", or "Copied" with a check for 1.5 s after a tap.
struct CopyLabel: LabelStyle {
    let check: Bool

    func makeBody(configuration: Configuration) -> some View {
        HStack(spacing: 6) {
            if check { configuration.icon.font(.scaled(size: 13, weight: .semibold)) }
            configuration.title
        }
    }
}

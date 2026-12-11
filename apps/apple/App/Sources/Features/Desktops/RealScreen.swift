import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// The computer's real screen: off until you turn it on with your passkey; computer threads use it only once you
/// also let agents use it.
struct RealScreenGroup: View {
    enum Ask: Identifiable {
        case screen, agents
        var id: Self { self }
    }

    @Environment(AppModel.self) private var model
    let machine: MachineVm
    @State private var asking: Ask?

    var body: some View {
        Group2(head: "Real screen") {
            ToggleCell(
                label: "Show Real Screen",
                isOn: Binding(
                    get: { machine.hostOn },
                    set: { on in
                        if on { asking = .screen } else { Task { await RealScreen.set(machine, screen: false, model: model) } }
                    }), id: "host-screen")
            Sep()
            ToggleCell(
                label: "Let Agents Use It",
                isOn: Binding(
                    get: { machine.agentsOnHost },
                    set: { on in
                        if on { asking = .agents } else { Task { await RealScreen.set(machine, agents: false, model: model) } }
                    }), id: "agents-on-host"
            )
            .disabled(!machine.hostOn)
            .opacity(machine.hostOn ? 1 : 0.4)
        }
        .region("real-screen")
        .sheet(item: $asking) { ask in RealScreenSheet(machine: machine, ask: ask) }
    }
}

/// Turning on the real screen, or agents on it, confirms with your passkey.
struct RealScreenSheet: View {
    @Environment(AppModel.self) private var model
    @Environment(\.dismiss) private var dismiss
    let machine: MachineVm
    let ask: RealScreenGroup.Ask
    @State private var busy = false

    var body: some View {
        VStack(spacing: 20) {
            Image(systemName: ask == .screen ? "display" : "cursorarrow.motionlines")
                .font(.scaled(size: 40, weight: .regular))
                .foregroundStyle(Theme.text2)
                .padding(.top, 28)
                .accessibilityHidden(true)
            Text(ask == .screen ? "Turn on the real screen of \(machine.name)?" : "Let agents use the real screen of \(machine.name)?")
                .font(Theme.F.title3)
                .foregroundStyle(Theme.text)
                .multilineTextAlignment(.center)
                .accessibilityIdentifier("host-sheet-title")
            Spacer(minLength: 0)
            VStack(spacing: 10) {
                Button {
                    Task { await go() }
                } label: {
                    Label("Continue with Face ID", systemImage: "faceid").frame(maxWidth: .infinity)
                }
                .buttonStyle(.pillPrimaryLarge)
                .disabled(busy)
                .accessibilityIdentifier("host-continue")
                Button {
                    dismiss()
                } label: {
                    Text("Cancel").frame(maxWidth: .infinity)
                }
                .buttonStyle(.pillLarge)
                .accessibilityIdentifier("host-cancel")
            }
        }
        .padding(.horizontal, Theme.S.edge)
        .padding(.bottom, 12)
        .frame(maxWidth: .infinity)
        .background(Theme.bg2.ignoresSafeArea())
        .presentationDetents([.medium])
        .sheetStyle()
    }

    private func go() async {
        busy = true
        defer { busy = false }
        let ok = await RealScreen.set(machine, screen: ask == .screen ? true : nil, agents: ask == .agents ? true : nil, model: model)
        if ok {
            model.haptic(.success)
            dismiss()
        }
    }
}

@MainActor
enum RealScreen {
    /// Flips a computer's real-screen switches.
    @discardableResult
    static func set(_ m: MachineVm, screen: Bool? = nil, agents: Bool? = nil, model: AppModel) async -> Bool {
        await stepped(
            .machineDecide(
                .with {
                    $0.machine = m.id
                    $0.decision = "update"
                    if let screen { $0.hostScreen = screen }
                    if let agents { $0.agentsOnHost = agents }
                }), model: model) != nil
    }

    /// Sends a request; when the broker wants your passkey first, confirms with it and sends again.
    static func stepped(_ req: Params, model: AppModel) async -> Response? {
        guard let client = model.client else { return nil }
        do {
            return try await client.send(req)
        } catch let error where BrokerError.needsPasskey(error) {
            do {
                try await Passkeys.stepUp(model: model)
                return try await client.send(req)
            } catch {
                model.show(error.localizedDescription)
                return nil
            }
        } catch {
            model.show(error.localizedDescription)
            return nil
        }
    }
}

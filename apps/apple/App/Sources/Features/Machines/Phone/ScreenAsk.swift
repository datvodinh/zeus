#if os(iOS)
    import ClientKit
    import CoreFFI
    import DesignSystem
    import SwiftUI

    /// The card on a machine's page about pictures of its own screen: Turn On while they are off, or why they cannot be.
    struct ScreenAsk: View {
        @Environment(AppModel.self) private var model
        let machine: MachineVm
        let card: ScreenCard
        @State private var busy = false

        var body: some View {
            switch card {
            case .none:
                EmptyView()
            case .ask(let owner):
                VStack(spacing: 0) {
                    Text(ScreenCard.title(owner: owner)).font(.scaled(size: 18, weight: .semibold)).foregroundStyle(Theme.text)
                    Text(ScreenCard.keptLine(device: PhoneMachines.device))
                        .font(.scaled(size: 16, weight: .medium)).foregroundStyle(Theme.text2)
                        .padding(.top, 5).padding(.bottom, 17)
                    Button {
                        busy = true
                        Task {
                            await MachineSnapshots.set(machine.id, on: true, model: model)
                            busy = false
                        }
                    } label: {
                        Text("Turn On").frame(maxWidth: .infinity)
                    }
                    .buttonStyle(.pillPrimaryLarge)
                    .disabled(busy)
                    .accessibilityIdentifier("screen-turn-on")
                }
                .multilineTextAlignment(.center)
                .padding(.top, 20).padding(.horizontal, 18).padding(.bottom, 18)
                .frame(maxWidth: .infinity)
                .background(RoundedRectangle(cornerRadius: 22, style: .continuous).fill(Theme.card))
                .accessibilityElement(children: .contain)
                .accessibilityIdentifier("screen-ask")
            case .why(let words, let hint):
                VStack(spacing: 5) {
                    Text(words).font(.scaled(size: 16, weight: .semibold)).foregroundStyle(Theme.text)
                    if !hint.isEmpty { Text(hint).font(.scaled(size: 15, weight: .medium)).foregroundStyle(Theme.text2) }
                }
                .multilineTextAlignment(.center)
                .padding(.vertical, 16).padding(.horizontal, 18)
                .frame(maxWidth: .infinity)
                .background(RoundedRectangle(cornerRadius: 22, style: .continuous).fill(Theme.card))
                .accessibilityElement(children: .combine)
                .accessibilityIdentifier("screen-why")
            }
        }
    }
#endif

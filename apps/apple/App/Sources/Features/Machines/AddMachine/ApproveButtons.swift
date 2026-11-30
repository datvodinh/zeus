import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// Reject and Approve and Add: they sit under whatever scrolls and never scroll with it.
struct ApproveButtons: View {
    @Environment(AppModel.self) private var model
    let machine: MachineVm
    let draft: ApproveDraft
    var done: (() -> Void)?

    var body: some View {
        #if os(macOS)
            HStack(spacing: 10) {
                reject.buttonStyle(.pillDestructive)
                Spacer()
                approve.buttonStyle(.pillPrimary)
            }
        #else
            Theme.pair {
                reject.buttonStyle(.pillDestructiveLarge).frame(maxWidth: TextScale.shared.roomy ? .infinity : 120)
                approve.buttonStyle(.pillPrimaryLarge)
            }
        #endif
    }

    private var reject: some View {
        Button("Reject") { draft.decide(machine, approve: false, model: model, done: nil) }
            .accessibilityIdentifier("reject")
    }

    private var approve: some View {
        Button("Approve and Add") { draft.decide(machine, approve: true, model: model, done: done) }
            .accessibilityIdentifier("approve-add")
    }
}

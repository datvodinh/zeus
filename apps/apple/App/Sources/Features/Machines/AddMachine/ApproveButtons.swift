import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// Reject and Approve and Add (Approve with Passkey for an owner with one): they sit under whatever scrolls and never
/// scroll with it.
struct ApproveButtons: View {
    @Environment(AppModel.self) private var model
    let machine: MachineVm
    let draft: ApproveDraft
    /// The Mac's dialog: the two stand together at its trailing edge, at the dialog's button size.
    var dialog = false
    var done: (() -> Void)?

    var body: some View {
        #if os(macOS)
            HStack(spacing: dialog ? 8 : 10) {
                reject.buttonStyle(dialog ? PillButtonStyle.pillDestructiveLarge : PillButtonStyle.pillDestructive)
                if !dialog { Spacer() }
                approve.buttonStyle(dialog ? PillButtonStyle.pillPrimaryLarge : PillButtonStyle.pillPrimary)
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
        // An owner with no passkey passes step-up, so only an owner with one is asked for it.
        let title = (model.authState?.passkeys ?? 0) > 0 ? "Approve with Passkey" : "Approve and Add"
        return Button(title) { draft.decide(machine, approve: true, model: model, done: done) }
            .accessibilityIdentifier("approve-add")
    }
}

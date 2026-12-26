import DesignSystem
import SwiftUI

struct ConfirmSheet: View {
    @Environment(\.dismiss) private var dismiss
    let ask: String
    var words = ""
    let act: String
    var id = "confirm"
    var actId = "confirm-yes"
    let go: () -> Void

    var body: some View {
        Group {
            if Kit.wide {
                SheetPage(ask, width: 360) {
                    if !words.isEmpty { Lead(words) }
                } foot: {
                    yes
                }
            } else {
                SheetPage("") {
                    SheetQuestion(ask)
                    if !words.isEmpty { Lead(words) }
                } foot: {
                    HStack(spacing: 8) {
                        Button("Cancel") { dismiss() }.buttonStyle(.quiet.wide)
                        yes
                    }
                }
            }
        }
        .region(id)
    }

    private var yes: some View {
        Button(act) {
            dismiss()
            go()
        }
        .buttonStyle(.main.wide)
        .accessibilityIdentifier(actId)
    }
}

import ClientKit
import DesignSystem
import SwiftUI

struct CommandBox: View {
    @Environment(AppModel.self) private var model
    let text: String
    var copies = false
    var tall = false
    var id = "command"

    var body: some View {
        HStack(alignment: .top, spacing: 12) {
            Text(verbatim: text)
                .words(.code)
                .foregroundStyle(Theme.text)
                .textSelection(.enabled)
                .frame(maxWidth: .infinity, alignment: .leading)
            if copies {
                Button("Copy") {
                    Clipboard.copy(text)
                    model.show("Copied")
                }
                .buttonStyle(.quiet.small)
                .padding(.vertical, Kit.pick(-6, pad: -6, mac: -3))
                .accessibilityIdentifier("copy")
            }
        }
        .padding(.leading, Kit.pick(15, pad: 15, mac: 14))
        .padding(.trailing, copies ? 10 : Kit.pick(15, pad: 15, mac: 14))
        .padding(.vertical, Kit.pick(11, pad: 11, mac: 8))
        .frame(minHeight: tall ? 74 : nil, alignment: .topLeading)
        .well()
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier(id)
    }
}

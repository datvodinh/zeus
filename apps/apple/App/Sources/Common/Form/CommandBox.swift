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
                .accessibilityIdentifier(id)
                .modifier(StandsStill(cuts: true))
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
        .padding(.leading, side)
        .padding(.trailing, copies ? 10 : side)
        .padding(.vertical, tall ? Kit.pick(16, pad: 12, mac: 12) : Kit.pick(11, pad: 11, mac: 8))
        .frame(minHeight: tall ? Kit.pick(74, pad: 62, mac: 62) : nil, alignment: .topLeading)
        .well()
    }

    private var side: CGFloat { tall ? Kit.pick(18, pad: 16, mac: 16) : Kit.pick(15, pad: 15, mac: 14) }
}

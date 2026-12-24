import AppRules
import ClientKit
import DesignSystem
import SwiftUI

struct FileDiff: View {
    let file: Protocol_V1_ChangedFile
    let name: String
    let open: Bool
    let split: Bool
    let fold: () -> Void

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            Button(action: fold) { head }
                .buttonStyle(.row)
                .help(file.path)
                .accessibilityElement(children: .combine)
                .accessibilityValue(open ? "Shown" : "Hidden")
                .accessibilityIdentifier("file-head")
            if open { DiffLines(file: file, split: split).padding(.bottom, 8).transition(.opacity) }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .card()
        .region("file")
    }

    private var head: some View {
        let low: CGFloat = open ? Kit.pick(9, pad: 7, mac: 7) : Kit.pick(13, pad: 12, mac: 10)
        return HStack(alignment: .firstTextBaseline, spacing: 12) {
            Text(name).words(.body, .semibold).foregroundStyle(Theme.text).truncationMode(.middle).layoutPriority(1)
            Text(GitWords.folder(file.path))
                .words(.body)
                .foregroundStyle(Theme.text3)
                .truncationMode(.head)
                .frame(maxWidth: .infinity, alignment: .leading)
            Text(GitWords.counts(file.additions, file.deletions)).words(.body).monospacedDigit().foregroundStyle(Theme.text2).fixedSize()
        }
        .lineLimit(1)
        .padding(EdgeInsets(top: Kit.pick(13, pad: 12, mac: 10), leading: Kit.now.rowSide, bottom: low, trailing: Kit.now.rowSide))
    }
}

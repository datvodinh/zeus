import ClientKit
import DesignSystem
import SwiftUI

/// The files a change touches: each one's name, folder and counts.
struct FileRows: View {
    let files: [Protocol_V1_ChangedFile]
    var expand: ((String) -> Void)?
    let open: (String) -> Void

    var body: some View {
        LazyVStack(spacing: 0) {
            ForEach(Array(files.enumerated()), id: \.element.path) { i, f in
                if i > 0 { Sep() }
                row(f)
            }
        }
        .background(Theme.bg2)
        .clipShape(RoundedRectangle(cornerRadius: 22, style: .continuous))
    }

    private func row(_ f: Protocol_V1_ChangedFile) -> some View {
        let folder = GitWords.folder(f.path)
        return Button {
            open(f.path)
        } label: {
            HStack(spacing: 12) {
                VStack(alignment: .leading, spacing: 0) {
                    Text(GitWords.name(f.path)).font(.scaled(size: 19)).foregroundStyle(Theme.text).truncationMode(.middle)
                    if !folder.isEmpty { Text(folder).font(.scaled(size: 15)).foregroundStyle(Theme.text2).truncationMode(.head) }
                }
                .lineLimit(1)
                Spacer(minLength: 8)
                Text(verbatim: GitWords.counts(f.additions, f.deletions)).font(Theme.mono(14)).foregroundStyle(Theme.text2).fixedSize()
            }
            .padding(.horizontal, 16)
            .padding(.vertical, 8)
            .frame(minHeight: CGFloat(64).grown)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .simultaneousGesture(TapGesture(count: 2).onEnded { expand?(f.path) }, isEnabled: expand != nil)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("changed-file")
    }
}

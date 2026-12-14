import ClientKit
import DesignSystem
import SwiftUI

/// Connections on the Mac (mac-spec v1.1.1, Machines): one group in the reading column, as Agents draws its groups,
/// rows split by hairlines, the name in Geist Mono, then what it is for and where it is allowed.
struct ConnectionList: View {
    @Environment(Nav.self) private var nav
    let conns: [Credential]
    let reload: () async -> Void

    var body: some View {
        ScrollView {
            Group2 {
                ForEach(Array(conns.enumerated()), id: \.element.key) { i, c in
                    if i > 0 { Sep() }
                    row(c)
                }
            }
            .padding(.top, 4)
            .padding(.horizontal, Theme.S.edge)
            .padding(.bottom, 120)
        }
        .screen()
        .refreshable { await reload() }
        .accessibilityIdentifier("credential-list")
    }

    private func row(_ c: Credential) -> some View {
        let about = ConnectionWords.firstLine(c.description_p)
        return Button {
            nav.open(.credential(c.key))
        } label: {
            HStack(spacing: 14) {
                VStack(alignment: .leading, spacing: 1) {
                    HStack(spacing: 0) {
                        // Nothing to see: it gives the mono name the body line's height, so a row is as tall as an Agents row.
                        Text(verbatim: "\u{200B}").font(Theme.F.body).accessibilityHidden(true)
                        Text(c.name).font(Theme.mono(17)).foregroundStyle(Theme.text).lineLimit(1)
                    }
                    if !about.isEmpty {
                        Text(about).font(Theme.F.sub).foregroundStyle(Theme.text2).lineLimit(1)
                    }
                    Text(c.allowedWords).font(Theme.F.sub).foregroundStyle(Theme.text2).lineLimit(1)
                }
                .padding(.vertical, 10)
                Spacer(minLength: 8)
                Image(systemName: "chevron.right").font(.scaled(size: 14, weight: .semibold)).foregroundStyle(Theme.text3).accessibilityHidden(true)
            }
            .padding(.horizontal, Theme.S.cell)
            .frame(maxWidth: .infinity, minHeight: Theme.S.cellHeight, alignment: .leading)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("credential-row")
    }
}

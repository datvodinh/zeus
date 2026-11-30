import ClientKit
import DesignSystem
import SwiftUI

/// Credentials on the Mac (mac-spec v1.1.1, Machines): the same grouped list as Agents, in the reading column. One
/// group per environment under its label, rows split by hairlines, the name in Geist Mono.
struct CredentialGroups: View {
    @Environment(Nav.self) private var nav
    let groups: [(String, [Credential])]
    let reload: () async -> Void

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: Theme.S.section) {
                ForEach(groups, id: \.0) { g in
                    Group2(head: g.0) {
                        ForEach(Array(g.1.enumerated()), id: \.element.key) { i, c in
                            if i > 0 { Sep() }
                            row(c)
                        }
                    }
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
        let live = c.liveLeases()
        let left = live.map(\.expiresMs).max().map { Fmt.minutesLeft($0) } ?? ""
        let use = c.env == "prod" ? "Asks every use" : live.isEmpty ? "Not in use" : left.isEmpty ? "Leased to \(live.count)" : left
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
                    Text("\(kindName[c.kind] ?? c.kind) \u{00B7} \(use)").font(Theme.F.sub).foregroundStyle(Theme.text2).lineLimit(1)
                }
                .padding(.vertical, 10)
                Spacer(minLength: 8)
                if c.env == "prod" {
                    Image(systemName: "lock.fill").font(.scaled(size: 13)).foregroundStyle(Theme.text2).accessibilityLabel("Locked")
                }
                Image(systemName: "chevron.right").font(.scaled(size: 14, weight: .semibold)).foregroundStyle(Theme.text3)
            }
            .padding(.horizontal, Theme.S.cell)
            .frame(maxWidth: .infinity, minHeight: Theme.S.cellHeight, alignment: .leading)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("credential-row")
    }
}

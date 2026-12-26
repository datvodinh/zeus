import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct FailedCard: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    let id: String
    let tv: ThreadView

    var body: some View {
        let reason = tv.thread?.reason ?? ""
        let fix = tv.thread?.fix ?? ""
        VStack(alignment: .leading, spacing: 0) {
            Text(verbatim: reason.isEmpty ? "It failed" : Fmt.nice(reason)).words(.name).foregroundStyle(Theme.text)
            if !tv.stepWords.isEmpty { Text(verbatim: "At \(tv.stepWords)").words(.sub).foregroundStyle(Theme.text2).padding(.top, 2) }
            if !fix.isEmpty { Text(verbatim: Fmt.nice(fix)).words(.sub).foregroundStyle(Theme.text2).padding(.top, 6) }
            HStack(spacing: 8) {
                if Kit.wide { Spacer(minLength: 0) }
                Button("Details") { nav.threadDetails = id }.buttonStyle(.quiet.wide).accessibilityIdentifier("failed-details")
                Button("Run Again") { Task { await model.act(id, "retry") } }.buttonStyle(.main.wide).accessibilityIdentifier("retry")
            }
            .environment(\.asksInRow, Kit.wide)
            .padding(.horizontal, Kit.pick(-8, pad: -6, mac: -4))
            .padding(.top, Kit.pick(16, pad: 14, mac: 10))
        }
        .fixedSize(horizontal: false, vertical: true)
        .padding(.horizontal, Kit.pick(18, pad: 18, mac: 16))
        .padding(.top, Kit.pick(16, pad: 14, mac: 12))
        .padding(.bottom, Kit.pick(10, pad: 12, mac: 12))
        .frame(maxWidth: .infinity, alignment: .leading)
        .environment(\.ground, .card)
        .card(Kit.now.radius.ask)
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("thread-failed")
    }
}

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
                Button("Details") { nav.threadDetails = id }.buttonStyle(.quiet.wide).accessibilityIdentifier("failed-details")
                Button("Run Again") { Task { await model.act(id, "retry") } }.buttonStyle(.main.wide).accessibilityIdentifier("retry")
            }
            .padding(.horizontal, -8)
            .padding(.top, 16)
        }
        .fixedSize(horizontal: false, vertical: true)
        .padding(.horizontal, 18)
        .padding(.top, 16)
        .padding(.bottom, 10)
        .frame(maxWidth: .infinity, alignment: .leading)
        .environment(\.ground, .card)
        .card(Kit.now.radius.ask)
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("thread-failed")
    }
}

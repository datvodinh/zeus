import AppRules
import ClientKit
import DesignSystem
import SwiftUI

struct ThreadsButton: View {
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let project: String

    var body: some View {
        let busy = client.threads(project).count { $0.phase() == .busy }
        Button {
            nav.openOverview(project, .threads)
        } label: {
            ThreadsMark(busy: busy)
        }
        .accessibilityLabel(busy > 0 ? "Threads, \(busy) at work" : "Threads")
        .accessibilityIdentifier("open-threads")
    }
}

struct ThreadsMark: View {
    let busy: Int

    var body: some View {
        let side: CGFloat = Kit.pick(17, pad: 17, mac: 15)
        ZStack {
            RoundedRectangle(cornerRadius: side * 0.32, style: .continuous).strokeBorder(Theme.text, lineWidth: 1.7)
            if busy > 0 {
                Text("\(busy)")
                    .font(.system(size: side * 0.64, weight: .bold))
                    .monospacedDigit()
                    .foregroundStyle(Theme.text)
                    .contentTransition(.numericText(value: Double(busy)))
            } else {
                VStack(alignment: .leading, spacing: side * 0.17) {
                    Capsule().frame(width: side * 0.46, height: 1.6)
                    Capsule().frame(width: side * 0.29, height: 1.6)
                }
                .foregroundStyle(Theme.text)
            }
        }
        .frame(width: side, height: side)
        .animation(.settle, value: busy)
        .accessibilityHidden(true)
    }
}

import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// An Inbox row (design system 65), as a mail list reads: the avatar, then the project and the age, the ask in up to
/// two lines, and where it comes from. A hairline above every row but the first starts at the text.
struct InboxRowView: View {
    let item: InboxItem
    var first = false

    private var avatar: CGFloat { Theme.mac ? 40 : 44 }

    var body: some View {
        let w = item.words
        HStack(alignment: .top, spacing: 12) {
            ItemAvatar(project: w.projectID, size: avatar)
            VStack(alignment: .leading, spacing: 2) {
                HStack(alignment: .firstTextBaseline, spacing: 8) {
                    Text(w.project)
                        .font(.scaled(size: Theme.mac ? 15 : 17, weight: .semibold))
                        .foregroundStyle(Theme.text)
                        .lineLimit(1)
                    Spacer(minLength: 8)
                    TimelineView(.periodic(from: .now, by: 30)) { _ in
                        Text(Fmt.age(item.createdMs)).monospacedDigit()
                    }
                    .font(.scaled(size: Theme.mac ? 13 : 15))
                    .foregroundStyle(Theme.text3)
                }
                Text(w.ask)
                    .font(.scaled(size: Theme.mac ? 15 : 17))
                    .foregroundStyle(Theme.text)
                    .lineLimit(2)
                    .frame(maxWidth: .infinity, alignment: .leading)
                if !w.from.isEmpty {
                    Text(w.from)
                        .font(w.fromMono ? Theme.mono(Theme.mac ? 12 : 14) : .scaled(size: Theme.mac ? 13 : 15))
                        .foregroundStyle(Theme.text2)
                        .lineLimit(1)
                }
            }
        }
        .padding(.horizontal, Theme.mac ? 12 : Theme.S.edge)
        .padding(.vertical, Theme.mac ? 10 : 12)
        .frame(maxWidth: .infinity, alignment: .leading)
        .overlay(alignment: .top) {
            if !first {
                Rectangle().fill(Theme.mac ? Theme.macLine : Theme.sep).frame(height: 0.5)
                    .padding(.leading, (Theme.mac ? 12 : Theme.S.edge) + avatar + 12)
                    .padding(.trailing, Theme.mac ? 12 : 0)
            }
        }
        .contentShape(Rectangle())
    }
}

/// Pressed rows take the fill, as a list row does.
struct InboxPress: ButtonStyle {
    func makeBody(configuration: Configuration) -> some View {
        configuration.label.background(configuration.isPressed ? Theme.fill : .clear)
    }
}

/// A row's or a page's avatar: the project's Mochi, or a computer for what has no project.
struct ItemAvatar: View {
    @Environment(AppModel.self) private var model
    let project: String
    let size: CGFloat

    var body: some View {
        if let p = model.project(project) {
            MochiAvatar(project: p, size: size)
        } else {
            Image(systemName: "desktopcomputer")
                .font(.system(size: size * 0.4, weight: .regular))
                .foregroundStyle(Theme.text2)
                .frame(width: size, height: size)
                .background(Circle().fill(Theme.bg3))
                .accessibilityHidden(true)
        }
    }
}

/// The top of an item's page: the avatar, the project and where it comes from, the age, then the ask in 28.
struct ItemHead: View {
    let project: String
    let projectName: String
    let from: String
    let createdMs: Int64
    let title: String
    var amount = false

    var body: some View {
        VStack(alignment: .leading, spacing: 14) {
            HStack(spacing: 10) {
                ItemAvatar(project: project, size: 36)
                VStack(alignment: .leading, spacing: 1) {
                    Text(projectName).font(.scaled(size: 15, weight: .semibold)).foregroundStyle(Theme.text)
                    if !from.isEmpty { Text(from).font(.scaled(size: 13)).foregroundStyle(Theme.text2) }
                }
                .lineLimit(1)
                Spacer(minLength: 8)
                Text(Fmt.age(createdMs)).font(.scaled(size: 13)).monospacedDigit().foregroundStyle(Theme.text3)
            }
            .accessibilityElement(children: .combine)
            .accessibilityIdentifier("item-head")
            Text(title)
                .font(amount ? Theme.F.amount : .scaled(size: 28, weight: .semibold))
                .tracking(amount ? -2.2 : 0)
                .monospacedDigit()
                .fixedSize(horizontal: false, vertical: true)
                .textSelection(.enabled)
                .accessibilityIdentifier("approval-action")
        }
    }
}

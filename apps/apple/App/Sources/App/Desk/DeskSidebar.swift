import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// The desk's sidebar on the Mac and the iPad (design system 03, The sidebar), in the system's glass panel: New Project at
/// the top, the search field, Inbox, Schedules and Machines, the projects, and the account pinned to the bottom. The
/// Mac's rows are a pointer's, under a Projects label; the iPad's are touch rows with no label.
struct DeskSidebar: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    /// The project whose chat is in the main column.
    let project: String?

    var body: some View {
        let inbox = client.inbox()
        let mac = DeskLook.pointer
        VStack(spacing: 0) {
            search.padding(.top, mac ? 6 : 11)
            VStack(spacing: mac ? 1 : 0) {
                DeskSideRow(icon: "tray", label: "Inbox", selected: nav.tab == .inbox, count: inbox.needsYou) { nav.select(.inbox) }
                    .accessibilityIdentifier("side-inbox")
                DeskSideRow(icon: "calendar", label: "Schedules", selected: nav.tab == .schedules) { nav.select(.schedules("")) }
                    .accessibilityIdentifier("side-schedules")
                DeskSideRow(icon: "desktopcomputer", label: "Machines", selected: nav.tab == .machines) { nav.select(.machines) }
                    .accessibilityIdentifier("side-machines")
            }
            .padding(.top, mac ? 8 : 11)
            if mac {
                Text("Projects")
                    .font(.mac(size: DeskLook.small, weight: .semibold))
                    .foregroundStyle(Theme.text3)
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .padding(EdgeInsets(top: 14, leading: 8, bottom: 4, trailing: 8))
                    .accessibilityAddTraits(.isHeader)
            }
            ScrollView {
                LazyVStack(spacing: mac ? 1 : 0) {
                    ForEach(model.projects, id: \.id) { p in
                        DeskProjectRow(project: p, selected: project == p.id)
                    }
                    if !model.archived.isEmpty {
                        DeskSideRow(icon: "archivebox", label: "Archived", selected: nav.archived, count: model.archived.count) { nav.archived = true }
                            .accessibilityIdentifier("side-archived")
                    }
                }
            }
            .scrollIndicators(mac ? .automatic : .never)
            .padding(.top, mac ? 0 : 7)
            .region("projects")
            DeskAccountRow().padding(.bottom, mac ? 8 : 9)
        }
        .padding(.horizontal, mac ? 8 : 9)
        .frame(maxHeight: .infinity, alignment: .top)
        .toolbar {
            ToolbarItem(placement: .primaryAction) {
                Button {
                    nav.newProject = true
                } label: {
                    Image(systemName: "plus")
                }
                .help("New Project (\u{2318}N)")
                .accessibilityLabel("New Project")
                .accessibilityIdentifier("new-project")
            }
        }
        .modifier(DeskSidebarKeys(project: project))
        .region("sidebar")
        .task(id: "side") { await client.watching([Streams.inbox, Streams.fleet]) }
        .task(id: model.projects.map(\.id)) { await client.watching(model.projects.map { Streams.chat($0.id) }) }
    }

    /// The search field, which opens the palette (Command K): a 28 field on the Mac, a capsule on the iPad.
    private var search: some View {
        let mac = DeskLook.pointer
        let shape = RoundedRectangle(cornerRadius: mac ? 7 : 20.5, style: .continuous)
        return Button {
            nav.select(.search)
        } label: {
            HStack(spacing: mac ? 6 : 9) {
                Image(systemName: "magnifyingglass").font(.mac(size: mac ? 12 : 15, weight: .medium)).foregroundStyle(Theme.text2)
                    .accessibilityHidden(true)
                Text("Search").font(.mac(size: mac ? DeskLook.text : 16)).foregroundStyle(Theme.text2)
                Spacer(minLength: 0)
                Text("\u{2318}K").font(.mac(size: mac ? DeskLook.small : 14)).foregroundStyle(Theme.text3)
            }
            .padding(.leading, mac ? 8 : 13)
            .padding(.trailing, mac ? 8 : 14)
            .frame(height: mac ? DeskLook.control : 41)
            .background(shape.fill(Theme.overlay(0.07)))
            .contentShape(shape)
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("side-search")
    }
}

/// Inbox, Schedules or Machines in the sidebar. The Mac's row is 32 tall, a 16 glyph then the label; the iPad's is 49
/// with the glyph in a 38 round mark on the avatars' axis. Inbox carries the needs-you count, white with ink digits.
struct DeskSideRow: View {
    let icon: String
    let label: String
    let selected: Bool
    var count = 0
    let action: () -> Void

    var body: some View {
        let mac = DeskLook.pointer
        Button(action: action) {
            HStack(spacing: mac ? 8 : 11) {
                mark
                Text(label).font(.mac(size: mac ? DeskLook.text : 16, weight: .medium)).foregroundStyle(Theme.text).lineLimit(1)
                Spacer(minLength: 4)
                if count > 0 {
                    Text("\(count)")
                        .font(.mac(size: mac ? DeskLook.small : 13, weight: .semibold))
                        .monospacedDigit()
                        .foregroundStyle(Theme.onAccent)
                        .padding(.horizontal, count > 9 ? 5 : 0)
                        .frame(minWidth: mac ? 18 : 22, minHeight: mac ? 18 : 22)
                        .background(Capsule().fill(Theme.accent))
                        .contentTransition(.numericText(value: Double(count)))
                        .accessibilityIdentifier("inbox-badge")
                }
            }
            .padding(.leading, mac ? 8 : 9)
            .padding(.trailing, mac ? 8 : 12)
            .frame(height: mac ? DeskLook.row : 49)
            .deskRowFill(selected: selected, radius: mac ? DeskLook.rowRadius : 16)
        }
        .buttonStyle(.plain)
        .accessibilityAddTraits(selected ? .isSelected : [])
    }

    @ViewBuilder private var mark: some View {
        if DeskLook.pointer {
            Image(systemName: icon)
                .font(.mac(size: 14, weight: .medium))
                .foregroundStyle(Theme.text)
                .frame(width: 20)
                .accessibilityHidden(true)
        } else {
            Image(systemName: icon)
                .font(.mac(size: 17, weight: .medium))
                .foregroundStyle(Theme.text)
                .frame(width: 38, height: 38)
                .background(Circle().fill(Theme.overlay(selected ? 0.14 : 0.08)))
                .frame(width: 47)
                .accessibilityHidden(true)
        }
    }
}

/// A project in the sidebar, white 10% when its chat is open: the Mac's two lines at 44, the iPhone's row (components
/// 1, 32 and 33) at the sidebar's sizes on the iPad. Right-click (a hold on the iPad) pins, mutes or archives it.
struct DeskProjectRow: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    let project: Project
    let selected: Bool

    var body: some View {
        Button {
            nav.select(.chat(project.id))
        } label: {
            ProjectRowView(project: project, side: true, line: DeskLook.pointer)
                .padding(.leading, DeskLook.pick(8, pad: 9))
                .padding(.trailing, DeskLook.pick(8, pad: 12))
                .deskRowFill(selected: selected, radius: DeskLook.pick(DeskLook.rowRadius, pad: 16))
        }
        .buttonStyle(.plain)
        .accessibilityAddTraits(selected ? .isSelected : [])
        .contextMenu {
            Button {
                flag(pinned: !project.pinned)
            } label: {
                Label(project.pinned ? "Unpin" : "Pin", systemImage: project.pinned ? "pin.slash" : "pin")
            }
            .accessibilityIdentifier("pin-project")
            Button {
                flag(muted: !project.muted)
            } label: {
                Label(project.muted ? "Unmute" : "Mute", systemImage: project.muted ? "bell" : "bell.slash")
            }
            .accessibilityIdentifier("mute-project")
            Button {
                flag(archived: true)
            } label: {
                Label("Archive", systemImage: "archivebox")
            }
            .accessibilityIdentifier("archive-project")
        }
    }

    private func flag(pinned: Bool? = nil, muted: Bool? = nil, archived: Bool? = nil) {
        Task { await model.setFlags(project.id, pinned: pinned, muted: muted, archived: archived) }
    }
}

/// The account, pinned to the bottom of the sidebar: the initial, the name, and a menu with Settings and Sign Out.
/// Settings is the Settings window on the Mac and the Account sheet on the iPad (`nav.account`).
struct DeskAccountRow: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav

    var body: some View {
        let name = model.authState?.name ?? ""
        let mac = DeskLook.pointer
        Menu {
            Button("Settings\u{2026}") { nav.account = true }
                .accessibilityIdentifier("side-settings")
            Divider()
            Button("Sign Out") { Task { await model.signOut() } }
                .accessibilityIdentifier("side-sign-out")
        } label: {
            HStack(spacing: mac ? 8 : 11) {
                Text(String(name.trimmingCharacters(in: .whitespaces).prefix(1)).uppercased())
                    .font(.mac(size: mac ? DeskLook.small : 15, weight: .semibold))
                    .foregroundStyle(Theme.text)
                    .frame(width: mac ? 24 : 38, height: mac ? 24 : 38)
                    .background(Circle().fill(Theme.overlay(0.08)))
                    .frame(width: mac ? 24 : 47)
                Text(name).font(.mac(size: mac ? DeskLook.text : 16, weight: .medium)).foregroundStyle(Theme.text).lineLimit(1)
                Spacer(minLength: 4)
                Image(systemName: "chevron.up.chevron.down").font(.mac(size: mac ? 10 : 12, weight: .medium)).foregroundStyle(Theme.text3)
                    .accessibilityHidden(true)
            }
            .padding(.leading, mac ? 6 : 9)
            .padding(.trailing, mac ? 8 : 12)
            .frame(height: mac ? 36 : 49)
            .deskRowFill(radius: mac ? DeskLook.rowRadius : 16)
        }
        .menuStyle(.button)
        .buttonStyle(.plain)
        .menuIndicator(.hidden)
        .accessibilityIdentifier("account-menu")
    }
}

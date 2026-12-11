#if os(macOS)
    import ClientKit
    import CoreFFI
    import DesignSystem
    import SwiftUI

    /// The Mac's sidebar (mac-spec, Sidebar), in the system's glass panel: New Project beside the traffic lights, the
    /// search field, Inbox, Schedules and Machines, the projects as a chat list, and the account pinned to the bottom. No
    /// headers, no dividers.
    struct MacSidebar: View {
        @Environment(AppModel.self) private var model
        @Environment(Client.self) private var client
        @Environment(Nav.self) private var nav
        /// The project whose chat is in the main column.
        let project: String?

        var body: some View {
            let inbox = client.inbox()
            VStack(spacing: 0) {
                search.padding(.top, 11)
                VStack(spacing: 0) {
                    MacSideRow(icon: "tray", label: "Inbox", selected: nav.tab == .inbox, count: inbox.needsYou) { nav.select(.inbox) }
                        .accessibilityIdentifier("side-inbox")
                    MacSideRow(icon: "calendar", label: "Schedules", selected: nav.tab == .schedules) { nav.select(.schedules("")) }
                        .accessibilityIdentifier("side-schedules")
                    MacSideRow(icon: "desktopcomputer", label: "Machines", selected: nav.tab == .machines) { nav.select(.machines) }
                        .accessibilityIdentifier("side-machines")
                }
                .padding(.top, 11)
                ScrollView {
                    LazyVStack(spacing: 0) {
                        ForEach(model.projects, id: \.id) { p in
                            MacProjectRow(project: p, selected: project == p.id)
                        }
                        if !model.archived.isEmpty {
                            MacSideRow(icon: "archivebox", label: "Archived", selected: nav.archived, count: model.archived.count) { nav.archived = true }
                                .accessibilityIdentifier("side-archived")
                        }
                    }
                }
                .scrollIndicators(.never)
                .padding(.top, 7)
                .region("projects")
                MacAccountRow().padding(.bottom, 9)
            }
            .padding(.horizontal, 9)
            .frame(maxHeight: .infinity, alignment: .top)
            .toolbar {
                ToolbarItem(placement: .primaryAction) {
                    Button {
                        nav.newProject = true
                    } label: {
                        Image(systemName: "plus")
                    }
                    .accessibilityLabel("New Project")
                    .accessibilityIdentifier("new-project")
                }
            }
            .region("sidebar")
            .task(id: "side") { await client.watching([Streams.inbox, Streams.fleet]) }
            .task(id: model.projects.map(\.id)) { await client.watching(model.projects.map { Streams.chat($0.id) }) }
        }

        /// The search field: a capsule that opens the palette (Command K).
        private var search: some View {
            Button {
                nav.select(.search)
            } label: {
                HStack(spacing: 9) {
                    Image(systemName: "magnifyingglass").font(.mac(size: 15, weight: .medium)).foregroundStyle(Theme.text2)
                    Text("Search").font(.mac(size: 16)).foregroundStyle(Theme.text2)
                    Spacer(minLength: 0)
                    Text("\u{2318}K").font(.mac(size: 14)).foregroundStyle(Theme.text3)
                }
                .padding(.leading, 13)
                .padding(.trailing, 14)
                .frame(height: 41)
                .background(Capsule().fill(Theme.overlay(0.07)))
                .contentShape(Capsule())
            }
            .buttonStyle(.plain)
            .accessibilityIdentifier("side-search")
        }
    }

    /// Inbox, Schedules or Machines in the sidebar: a 38 round mark with a 21 icon, on the avatars' axis, then the label.
    /// Inbox carries the needs-you count, white with ink digits.
    struct MacSideRow: View {
        let icon: String
        let label: String
        let selected: Bool
        var count = 0
        let action: () -> Void

        var body: some View {
            Button(action: action) {
                HStack(spacing: 11) {
                    Image(systemName: icon)
                        .font(.mac(size: 17, weight: .medium))
                        .foregroundStyle(Theme.text)
                        .frame(width: 38, height: 38)
                        .background(Circle().fill(Theme.overlay(selected ? 0.14 : 0.08)))
                        .frame(width: 47)
                    Text(label).font(.mac(size: 16, weight: .medium)).foregroundStyle(Theme.text).lineLimit(1)
                    Spacer(minLength: 4)
                    if count > 0 {
                        Text("\(count)")
                            .font(.mac(size: 13, weight: .semibold))
                            .monospacedDigit()
                            .foregroundStyle(Theme.onAccent)
                            .padding(.horizontal, count > 9 ? 6 : 0)
                            .frame(minWidth: 22, minHeight: 22)
                            .background(Capsule().fill(Theme.accent))
                            .contentTransition(.numericText(value: Double(count)))
                            .accessibilityIdentifier("inbox-badge")
                    }
                }
                .padding(.leading, 9)
                .padding(.trailing, 12)
                .frame(height: 49)
                .background(RoundedRectangle(cornerRadius: 16, style: .continuous).fill(Theme.overlay(selected ? 0.1 : 0)))
                .contentShape(RoundedRectangle(cornerRadius: 16, style: .continuous))
            }
            .buttonStyle(.plain)
            .accessibilityAddTraits(selected ? .isSelected : [])
        }
    }

    /// A project in the sidebar: the iPhone's row (components 1, 32 and 33) at the sidebar's sizes, white 10% when its
    /// chat is open. Right-click pins, mutes or archives it.
    struct MacProjectRow: View {
        @Environment(AppModel.self) private var model
        @Environment(Nav.self) private var nav
        let project: Project
        let selected: Bool

        var body: some View {
            Button {
                nav.select(.chat(project.id))
            } label: {
                ProjectRowView(project: project, side: true)
                    .padding(.leading, 9)
                    .padding(.trailing, 12)
                    .background(RoundedRectangle(cornerRadius: 16, style: .continuous).fill(Theme.overlay(selected ? 0.1 : 0)))
                    .contentShape(RoundedRectangle(cornerRadius: 16, style: .continuous))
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
    struct MacAccountRow: View {
        @Environment(AppModel.self) private var model
        @Environment(\.openSettings) private var openSettings

        var body: some View {
            let name = model.authState?.name ?? ""
            Menu {
                Button("Settings\u{2026}") { openSettings() }
                    .accessibilityIdentifier("side-settings")
                Divider()
                Button("Sign Out") { Task { await model.signOut() } }
                    .accessibilityIdentifier("side-sign-out")
            } label: {
                HStack(spacing: 11) {
                    Text(String(name.trimmingCharacters(in: .whitespaces).prefix(1)).uppercased())
                        .font(.mac(size: 15, weight: .semibold))
                        .foregroundStyle(Theme.text)
                        .frame(width: 38, height: 38)
                        .background(Circle().fill(Theme.overlay(0.08)))
                        .frame(width: 47)
                    Text(name).font(.mac(size: 16, weight: .medium)).foregroundStyle(Theme.text).lineLimit(1)
                    Spacer(minLength: 4)
                    Image(systemName: "chevron.up.chevron.down").font(.mac(size: 12, weight: .medium)).foregroundStyle(Theme.text3)
                }
                .padding(.leading, 9)
                .padding(.trailing, 12)
                .frame(height: 49)
                .contentShape(RoundedRectangle(cornerRadius: 16, style: .continuous))
            }
            .menuStyle(.button)
            .buttonStyle(.plain)
            .menuIndicator(.hidden)
            .accessibilityIdentifier("account-menu")
        }
    }
#endif

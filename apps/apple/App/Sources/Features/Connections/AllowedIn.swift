import ClientKit
import DesignSystem
import SwiftUI

/// Where a connection is allowed (connectors D24): each thread that has it, with Revoke, then each schedule saved
/// naming it, which opens that schedule and has no Revoke (D28).
struct AllowedIn: View {
    @Environment(Nav.self) private var nav
    let c: Credential
    let revoke: (Protocol_V1_ConnectionUse) -> Void

    var body: some View {
        let threads = c.threads
        let schedules = c.schedules
        Section {
            if threads.isEmpty, schedules.isEmpty {
                Text(ConnectionWords.noThread).font(Theme.F.sub).foregroundStyle(Theme.text2)
            }
            ForEach(threads, id: \.thread) { u in thread(u) }
            ForEach(schedules, id: \.schedule) { u in schedule(u) }
        } header: {
            Text("Allowed In").font(Theme.F.header).foregroundStyle(Theme.text2).textCase(nil)
        } footer: {
            if !threads.isEmpty || !schedules.isEmpty {
                Text(ConnectionWords.keeps).font(Theme.F.caption).foregroundStyle(Theme.text3)
            }
        }
        .listRowBackground(Theme.group)
        .accessibilityIdentifier("allowed-in")
    }

    private func thread(_ u: Protocol_V1_ConnectionUse) -> some View {
        HStack(spacing: 10) {
            words(u.title, ConnectionWords.thread(project: u.projectName, sinceMs: u.sinceMs))
            if u.running {
                Text("Running")
                    .font(Theme.F.caption.weight(.semibold))
                    .foregroundStyle(Theme.onAccent)
                    .padding(.horizontal, 8)
                    .padding(.vertical, 2)
                    .background(Capsule().fill(Theme.accent))
                    .accessibilityIdentifier("allowed-running")
            }
            Spacer(minLength: 8)
            Button("Revoke", role: .destructive) { revoke(u) }
                .buttonStyle(.pill)
                .accessibilityIdentifier("allowed-revoke")
        }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("allowed-thread")
    }

    private func schedule(_ u: Protocol_V1_ConnectionUse) -> some View {
        Button {
            nav.open(.schedule(u.project, u.schedule))
        } label: {
            HStack(spacing: 10) {
                words(u.title, ConnectionWords.schedule(project: u.projectName, sinceMs: u.sinceMs))
                Spacer(minLength: 8)
                Image(systemName: "chevron.right").font(.scaled(size: 14, weight: .semibold)).foregroundStyle(Theme.text3).accessibilityHidden(true)
            }
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .foregroundStyle(Theme.text)
        .accessibilityIdentifier("allowed-schedule")
    }

    private func words(_ title: String, _ sub: String) -> some View {
        VStack(alignment: .leading, spacing: 2) {
            Text(title).font(Theme.F.body).lineLimit(1)
            Text(sub).font(Theme.F.sub).foregroundStyle(Theme.text2).lineLimit(1)
        }
    }
}

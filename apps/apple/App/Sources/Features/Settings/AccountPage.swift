import ClientKit
import DesignSystem
import SwiftUI

#if os(iOS)
    /// The Account sheet on iPhone and iPad: your Mochi and name over your accounts, the Look card, a card of the rest
    /// of Settings, each row with its glyph drawn plain, and Sign Out on its own.
    struct AccountPage: View {
        @Environment(AppModel.self) private var model
        @Environment(Client.self) private var client
        @State private var backupOn = false
        @State private var mochi = false

        var body: some View {
            ScrollView {
                VStack(spacing: Theme.S.section) {
                    hero
                    AccountLook()
                    if let s = model.settings { rows(s) }
                    signOut
                }
                .padding(.horizontal, Theme.S.edge)
                .padding(.bottom, 40)
            }
            .scrollContentBackground(.hidden)
            .background(Theme.bg.ignoresSafeArea())
            .navigationTitle("Account")
            .inlineTitle()
            .sheet(isPresented: $mochi) { AccountMochiSheet() }
            .task {
                let list = try? await client.call(.backupList(.init()), { if case .backups(let x) = $0 { x } else { nil } })
                backupOn = !(list?.publicKey.isEmpty ?? true)
            }
            .region("settings-phone")
        }

        private var hero: some View {
            let st = model.authState
            let machines = client.fleet().machines.filter { $0.status == "approved" }.count
            let projects = model.projects.count
            let line = [
                st?.github ?? "", machines == 1 ? "1 machine" : "\(machines) machines", projects == 1 ? "1 project" : "\(projects) projects"
            ].filter { !$0.isEmpty }.joined(separator: " \u{00B7} ")
            return VStack(spacing: 0) {
                AccountMochi(size: CGFloat(96).grown)
                Text(st?.name ?? st?.email ?? "")
                    .font(.scaled(size: 24, weight: .bold))
                    .foregroundStyle(Theme.text)
                    .lineLimit(1)
                    .padding(.top, 12)
                Text(line).font(Theme.F.status).foregroundStyle(Theme.text2).lineLimit(1).padding(.top, 3)
                HStack(spacing: 8) {
                    SmallChip(title: "Change Mochi", fill: Theme.card) { mochi = true }
                        .accessibilityIdentifier("change-mochi")
                    NavigationLink {
                        Form { AccountsSettings() }.boardForm().navigationTitle("Accounts")
                    } label: {
                        Text("Accounts")
                            .font(.scaled(size: 14, weight: .medium))
                            .foregroundStyle(Theme.text)
                            .padding(.horizontal, 12)
                            .frame(height: CGFloat(32).grown)
                            .background(Capsule().fill(Theme.card))
                            .contentShape(Capsule())
                    }
                    .buttonStyle(.plain)
                    .accessibilityIdentifier("profile")
                }
                .padding(.top, 14)
            }
            .frame(maxWidth: .infinity)
            .padding(.top, 8)
        }

        private func rows(_ s: AppSettings) -> some View {
            VStack(spacing: 0) {
                row("bell", "Notifications", value: s.quietHours.isEmpty ? "" : "Quiet \(quietLabel(s.quietHours))", id: "notifications") {
                    NotificationsPage()
                }
                Sep().padding(.leading, 50)
                row("network", "Network", id: "go-network") {
                    Form { NetworkSettings() }.boardForm().navigationTitle("Network")
                }
                Sep().padding(.leading, 50)
                row("externaldrive", "Backup", value: backupOn ? "On" : "Off", id: "backup") {
                    BackupPage().environment(client)
                }
                Sep().padding(.leading, 50)
                row("gearshape", "General", id: "settings-general") {
                    Form { GeneralSettings() }.boardForm().navigationTitle("General")
                }
                Sep().padding(.leading, 50)
                row("slider.horizontal.3", "Advanced", id: "settings-advanced") {
                    Form { AdvancedSettings() }.boardForm().navigationTitle("Advanced")
                }
            }
            .background(RoundedRectangle(cornerRadius: Theme.R.card, style: .continuous).fill(Theme.card))
            .clipShape(RoundedRectangle(cornerRadius: Theme.R.card, style: .continuous))
        }

        private func row<Page: View>(
            _ glyph: String, _ title: String, value: String = "", id: String, @ViewBuilder page: @escaping () -> Page
        ) -> some View {
            NavigationLink {
                page()
            } label: {
                HStack(spacing: 14) {
                    Image(systemName: glyph)
                        .font(.scaled(size: 17, weight: .regular))
                        .foregroundStyle(Theme.text)
                        .frame(width: 22)
                        .accessibilityHidden(true)
                    Text(title).font(Theme.F.body).foregroundStyle(Theme.text).lineLimit(1)
                    Spacer(minLength: 8)
                    if !value.isEmpty { Text(value).font(Theme.F.body).foregroundStyle(Theme.text2).lineLimit(1) }
                    Image(systemName: "chevron.right").font(.scaled(size: 14, weight: .semibold)).foregroundStyle(Theme.text3).accessibilityHidden(true)
                }
                .padding(.horizontal, Theme.S.cell)
                .frame(maxWidth: .infinity, minHeight: CGFloat(52).grown, alignment: .leading)
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityIdentifier(id)
        }

        private var signOut: some View {
            Button {
                Task { await model.signOut() }
            } label: {
                Text("Sign Out")
                    .font(Theme.F.body)
                    .foregroundStyle(Theme.danger)
                    .frame(maxWidth: .infinity)
                    .frame(minHeight: CGFloat(52).grown)
                    .background(RoundedRectangle(cornerRadius: Theme.R.card, style: .continuous).fill(Theme.card))
                    .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityIdentifier("sign-out")
        }
    }
#endif

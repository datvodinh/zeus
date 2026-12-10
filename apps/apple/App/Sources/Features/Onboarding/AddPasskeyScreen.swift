import ClientKit
import DesignSystem
import SwiftUI

/// Onboarding's passkey step, for an owner who claimed with email, GitHub or Apple: until a passkey exists every
/// step-up passes. Not on This Device gives the recovery codes instead, and Getting started keeps the passkey item.
struct AddPasskeyScreen: View {
    @Environment(AppModel.self) private var model
    let next: () -> Void
    @State private var codes: [String] = []
    @State private var err = ""
    @State private var busy = false

    var body: some View {
        if !codes.isEmpty {
            RecoveryCodesScreen(codes: codes, next: next)
        } else {
            OnboardingPage(title: "Add a Passkey", id: "add-passkey-step") {
                Text("Approving a computer, opening an editor and other sensitive actions ask for it. It stays on this device or in your password manager.")
                    .font(Theme.F.body)
                    .foregroundStyle(Theme.text2)
                    .padding(.horizontal, 4)
                if !err.isEmpty {
                    Text(err).font(Theme.F.footnote).foregroundStyle(Theme.danger).padding(.horizontal, 16).accessibilityIdentifier("error")
                }
            } foot: {
                Button("Add Passkey") { run { try await Passkeys.register(model: model, setupToken: nil) } }
                    .buttonStyle(.pillPrimaryLarge)
                    .disabled(busy)
                    .accessibilityIdentifier("add-passkey")
                Button("Not on This Device") { run { try await model.auth?.newRecoveryCodes() ?? [] } }
                    .buttonStyle(.pillLarge)
                    .disabled(busy)
                    .accessibilityIdentifier("not-on-device")
            }
        }
    }

    private func run(_ f: @escaping () async throws -> [String]) {
        busy = true
        err = ""
        Task {
            do {
                let got = try await f()
                await model.refresh()
                if got.isEmpty { next() } else { codes = got }
            } catch {
                err = error.localizedDescription
            }
            busy = false
        }
    }
}

/// The owner's recovery codes, shown once: after a passkey claim, Add Passkey, or Not on This Device.
struct RecoveryCodesScreen: View {
    @Environment(AppModel.self) private var model
    let codes: [String]
    let next: () -> Void

    var body: some View {
        OnboardingPage(title: "Save Your Recovery Codes", id: "recovery") {
            Text("Each code signs you in once if you lose your passkey or this device. They are shown only now: keep them in your password manager.")
                .font(Theme.F.body)
                .foregroundStyle(Theme.text2)
                .padding(.horizontal, 4)
            Group2 {
                ForEach(codes, id: \.self) { c in
                    Text(verbatim: c).font(Theme.F.monoBody).textSelection(.enabled)
                        .frame(maxWidth: .infinity, alignment: .leading)
                        .padding(.horizontal, Theme.S.cell)
                        .frame(minHeight: 36)
                }
            }
            .accessibilityElement(children: .contain)
            .accessibilityIdentifier("recovery-codes")
        } foot: {
            Button("Continue", action: next)
                .buttonStyle(.pillPrimaryLarge)
                .accessibilityIdentifier("codes-continue")
            Button("Copy") {
                Clipboard.copy(codes.joined(separator: "\n"))
                model.show("Copied")
            }
            .buttonStyle(.pillLarge)
        }
    }
}

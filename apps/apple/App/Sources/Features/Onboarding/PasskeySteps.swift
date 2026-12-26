import ClientKit
import DesignSystem
import SwiftUI

struct PasskeyStepScreen: View {
    @Environment(AppModel.self) private var model
    @State private var tries = Tries()
    @State private var recovering = false

    var body: some View {
        Intro(
            id: "passkey", title: "Confirm it\u{2019}s you", words: "Your passkey finishes the sign-in.", error: tries.error,
            back: { Task { await model.signOut() } }
        ) {
            Button("Continue with a Passkey", action: go).buttonStyle(Capsules.main.first).accessibilityIdentifier("passkey-go")
            Button("Use a Recovery Code") { recovering = true }.buttonStyle(Capsules.bare.first).accessibilityIdentifier("use-recovery-code")
        }
        .disabled(tries.busy)
        .sheet(isPresented: $recovering) { RecoverySheet() }
    }

    private func go() {
        tries.run {
            try await Passkeys.signIn(model: model)
            await model.refresh()
        }
    }
}

struct RecoverySheet: View {
    @Environment(AppModel.self) private var model
    @Environment(\.dismiss) private var dismiss
    @State private var tries = Tries()
    @State private var code = ""

    private var typed: String { code.trimmingCharacters(in: .whitespacesAndNewlines) }

    var body: some View {
        SheetPage("Recovery Code") {
            TextField("Recovery code", text: $code, prompt: Text("Recovery code").font(.role(.body)).foregroundStyle(Theme.text3))
                #if os(iOS)
                    .textInputAutocapitalization(.never)
                #endif
                .font(.role(.code))
                .modifier(Typed(id: "recovery-code", go: go))
            Refused(tries.error).accessibilityIdentifier("recovery-error")
        } foot: {
            Button("Sign In", action: go)
                .buttonStyle(.main.wide)
                .disabled(typed.isEmpty || tries.busy)
                .accessibilityIdentifier("recovery-go")
        }
        .region("recovery-sheet")
    }

    private func go() {
        guard !typed.isEmpty else { return }
        tries.run {
            try await model.auth?.recover(typed)
            dismiss()
            await model.refresh()
        }
    }
}

struct AddPasskeyStep: View {
    @Environment(AppModel.self) private var model
    let done: () -> Void
    @State private var tries = Tries()
    @State private var codes: [String] = []

    var body: some View {
        if codes.isEmpty {
            Intro(
                id: "add-passkey-step", title: "Add a passkey", words: "Adding a machine or opening an editor asks for it.", error: tries.error
            ) {
                Button("Add a Passkey") { get { try await Passkeys.register(model: model, setupToken: nil) } }
                    .buttonStyle(Capsules.main.first)
                    .accessibilityIdentifier("add-passkey")
                Button("Not on This Device") { get { try await model.auth?.newRecoveryCodes() ?? [] } }
                    .buttonStyle(Capsules.bare.first)
                    .accessibilityIdentifier("no-passkey")
            }
            .disabled(tries.busy)
        } else {
            CodesPage(codes: codes, done: done)
        }
    }

    private func get(_ send: @escaping @MainActor () async throws -> [String]) {
        tries.run {
            codes = try await send()
            if codes.isEmpty { done() }
        }
    }
}

struct CodesPage: View {
    let codes: [String]
    let done: () -> Void
    @State private var shown = true

    var body: some View {
        Intro(id: "recovery", mood: .done, title: "You\u{2019}re in", words: "Keep these codes for the day you lose your passkey.") {}
            .sheet(isPresented: $shown) {
                CodesSheet(codes: codes) {
                    shown = false
                    done()
                }
            }
    }
}

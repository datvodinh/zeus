import ClientKit
import DesignSystem
import SwiftUI

struct EmailSheet: View {
    @Environment(AppModel.self) private var model
    @Environment(\.dismiss) private var dismiss
    @State private var tries = Tries()
    @State private var email = ""
    @State private var sent = ""
    @State private var code = ""

    private var ready: Bool { !tries.busy && (sent.isEmpty ? email.contains("@") : code.count == 6) }

    var body: some View {
        SheetPage(sent.isEmpty ? "Email" : "Code", back: sent.isEmpty ? nil : { again() }) {
            if sent.isEmpty {
                address
            } else {
                Lead("It went to \(sent).")
                digits
            }
            Refused(tries.error).accessibilityIdentifier("email-error")
        } foot: {
            Button(sent.isEmpty ? "Send Me a Code" : "Sign In") { next() }
                .buttonStyle(.main.wide)
                .disabled(!ready)
                .accessibilityIdentifier(sent.isEmpty ? "email-start" : "email-finish")
        }
        .region("email-sheet")
    }

    private var address: some View {
        TextField("Email address", text: $email, prompt: Text("Email address").foregroundStyle(Theme.text3))
            .textContentType(.emailAddress)
            #if os(iOS)
                .textInputAutocapitalization(.never)
                .keyboardType(.emailAddress)
            #endif
            .modifier(Typed(id: "email", go: next))
    }

    private var digits: some View {
        let size = CGFloat(Kit.pick(22, pad: 20, mac: 17)).grown
        return TextField("Code", text: $code, prompt: Text("Code").foregroundStyle(Theme.text3))
            .textContentType(.oneTimeCode)
            #if os(iOS)
                .keyboardType(.numberPad)
            #endif
            .font(code.isEmpty ? .role(.body) : Theme.code(size))
            .tracking(code.isEmpty ? 0 : size * 0.2)
            .multilineTextAlignment(.center)
            .onChange(of: code) { _, now in code = String(now.filter(\.isNumber).prefix(6)) }
            .modifier(Typed(id: "code", go: next))
    }

    private func again() {
        withAnimation(.settle) { sent = "" }
        code = ""
    }

    private func next() {
        guard ready else { return }
        let address = email.trimmingCharacters(in: .whitespaces)
        tries.run {
            if sent.isEmpty {
                try await model.auth?.emailStart(address, setupToken: model.setupToken)
                withAnimation(.settle) { sent = address }
            } else {
                _ = try await model.auth?.emailFinish(sent, code: code)
                dismiss()
                await model.refresh()
            }
        }
    }
}

struct Typed: ViewModifier {
    let id: String
    let go: () -> Void
    @FocusState private var here: Bool

    func body(content: Content) -> some View {
        content
            .autocorrectionDisabled()
            .focused($here)
            .submitLabel(.go)
            .onSubmit(go)
            .field()
            .onAppear { here = true }
            .accessibilityIdentifier(id)
    }
}

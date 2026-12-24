import AppRules
import ClientKit
import DesignSystem
import SwiftUI

struct ValueSheet: View {
    @Environment(\.dismiss) private var dismiss
    @Environment(AppModel.self) private var model
    let c: Connection
    let name: String
    @State private var key = ""
    @State private var value = ""
    @State private var refused = ""
    @State private var busy = false
    @FocusState private var typing: Bool

    private var called: String { name.isEmpty ? key.trimmingCharacters(in: .whitespaces) : name }
    private var taken: Bool { name.isEmpty && c.keys.contains { $0.key == called } }
    private var fine: Bool { ConnectionForm.keyOK(called) && !taken && !value.trimmingCharacters(in: .whitespaces).isEmpty && !busy }
    private var kept: [ConnectionForm.Value] { c.keys.map(\.key).filter { $0 != name }.map { ConnectionForm.Value(key: $0) } }

    var body: some View {
        SheetPage(name.isEmpty ? "New Value" : name) {
            Rows {
                if name.isEmpty {
                    InputRow(label: "Name", text: $key, prompt: "STRIPE_API_KEY", mono: true, id: "conn-key").modifier(Capitals(text: $key))
                }
                InputRow(label: name.isEmpty ? "Value" : "New value", text: $value, secret: true, id: "conn-secret")
                    .focused($typing)
                    .onSubmit { if fine { save() } }
            }
            if !called.isEmpty, !ConnectionForm.keyOK(called) { Refused(ConnectionWords.badKey) }
            Refused(taken ? "\(called) is here already." : refused)
            if !name.isEmpty, !kept.isEmpty {
                Rows { Cell("Remove", danger: true) { send(kept) }.accessibilityIdentifier("conn-remove-value") }
            }
        } foot: {
            Button("Save", action: save).buttonStyle(.main.wide).disabled(!fine).accessibilityIdentifier("sheet-primary")
        }
        .onAppear { typing = !name.isEmpty }
        .region("value-sheet")
    }

    private func save() { send(kept + [ConnectionForm.Value(key: called, value: value.trimmingCharacters(in: .whitespaces))]) }

    private func send(_ values: [ConnectionForm.Value]) {
        busy = true
        Task {
            defer { busy = false }
            do {
                try await model.save(c, values: values)
                dismiss()
            } catch {
                refused = error.localizedDescription
            }
        }
    }
}

struct Capitals: ViewModifier {
    @Binding var text: String

    func body(content: Content) -> some View {
        content
            #if os(iOS)
                .textInputAutocapitalization(.characters)
            #endif
            .onChange(of: text) { _, now in if now != now.uppercased() { text = now.uppercased() } }
    }
}

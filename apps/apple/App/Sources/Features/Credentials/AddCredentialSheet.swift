import ClientKit
import DesignSystem
import SwiftUI

/// Add a Connection: a name, what it is for, the values and where they are used; then the computers that may use it.
/// A refusal shows the broker's words and saves nothing.
struct AddCredentialSheet: View {
    @Environment(AppModel.self) private var model
    @Environment(\.dismiss) private var dismiss
    let saved: (String) -> Void
    @State private var step = 0
    @State private var form = ConnectionForm()
    @State private var scope = Scope()
    @State private var busy = false
    @State private var err = ""

    var body: some View {
        NavigationStack {
            Form {
                Sec { StepDots(count: 2, current: step) }
                    .listRowBackground(Color.clear)
                if step == 0 {
                    ConnectionFields(form: $form)
                } else {
                    ScopeFields(scope: $scope)
                }
                ConnectionError(err: err)
            }
            .boardForm()
            .region("add-connection")
            .navigationTitle("Add a Connection")
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button(step > 0 ? "Back" : "Cancel") { if step > 0 { step = 0 } else { dismiss() } }
                }
                ToolbarItem(placement: .confirmationAction) {
                    Button(step == 1 ? "Save Connection" : "Continue") {
                        if step == 1 { Task { await save() } } else { step = 1 }
                    }
                    .disabled(busy || !form.ready)
                    .accessibilityIdentifier("sheet-primary")
                }
            }
        }
        .presentationDetents([.large])
        .sheetStyle()
        .sheetSize(520, 520)
    }

    private func save() async {
        busy = true
        err = ""
        defer { busy = false }
        let s = form.sent
        var req = connectionSet(s)
        req.machines = scope.machines
        guard let client = model.client else { return }
        do {
            try await client.send(.credentialSet(req))
            model.show("Connection saved")
            saved("connection:\(s.name)")
        } catch {
            err = error.localizedDescription
        }
    }
}

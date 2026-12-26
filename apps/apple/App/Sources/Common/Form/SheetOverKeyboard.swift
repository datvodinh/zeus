import SwiftUI

extension View {
    /// A sheet on a page with a field you may be writing in. The system only hides the keyboard under a sheet, and a menu
    /// in the sheet brought it back, over the sheet. So the field lets go of it first, and has it again when you close
    /// the sheet.
    func sheetOverKeyboard<Page: View>(isPresented: Binding<Bool>, @ViewBuilder page: @escaping () -> Page) -> some View {
        #if os(iOS)
            modifier(SheetOverKeyboard(open: isPresented, page: page))
        #else
            sheet(isPresented: isPresented, content: page)
        #endif
    }
}

#if os(iOS)
    private struct SheetOverKeyboard<Page: View>: ViewModifier {
        @Binding var open: Bool
        let page: () -> Page
        @State private var shown = false
        @State private var field: UIResponder?

        func body(content: Content) -> some View {
            content
                .onChange(of: open, initial: true) { _, now in
                    let writing = now ? Responder.writing : nil
                    writing?.resignFirstResponder()
                    field = writing
                    shown = now
                }
                .onChange(of: shown) { _, now in if !now { returns() } }
                .sheet(isPresented: $shown, onDismiss: closed, content: page)
        }

        /// Only when you closed the sheet: one that goes because the app opens another page keeps the keyboard away.
        private func returns() {
            guard open, let field, field.becomeFirstResponder() else { return }
            self.field = nil
        }

        /// Open until the field has the keyboard again, so what stays as it is while you write never folds in between.
        private func closed() {
            returns()
            Task {
                try? await Task.sleep(for: .milliseconds(100))
                if !shown, open { open = false }
            }
        }
    }
#endif

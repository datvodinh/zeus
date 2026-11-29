import SwiftUI

/// Rows in rounded groups under their headers: the iPhone's grouped List. A Mac List draws flat rows under a ruled
/// header, so the Mac gets a grouped Form, which draws the groups as the iPhone does.
struct GroupedRows<Content: View>: View {
    let selection: Binding<String?>
    @ViewBuilder var content: Content

    var body: some View {
        #if os(macOS)
        Form { content }
        #else
        List(selection: selection) { content }
        #endif
    }
}

import SwiftUI

/// A page's sections pinned over its scrolling content (the Overview's Threads, Files, Schedules): the native control
/// on an opaque bg2 track, the chosen segment in `Theme.segmentOn`, so nothing scrolling under it shows through.
/// The Mac keeps the system's own control.
public struct PageSegments: View {
    let id: String
    let options: [(value: String, label: String)]
    @Binding var selection: String

    public init(id: String, options: [(value: String, label: String)], selection: Binding<String>) {
        self.id = id
        self.options = options
        self._selection = selection
    }

    public var body: some View {
        #if os(iOS)
            SegmentedControl(id: id, options: options, selection: $selection, font: TextScale.shared.font(16), page: true)
                .frame(height: CGFloat(36).grown)
                .background(Capsule().fill(Theme.bg2))
        #else
            FormSegments(id: id, options: options, selection: $selection)
        #endif
    }
}

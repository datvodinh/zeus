import SwiftUI

/// A native segmented control that is a form's field: 44 tall, as wide as its group, its words following the text size.
public struct FormSegments: View {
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
            SegmentedControl(id: id, options: options, selection: $selection, font: TextScale.shared.font(16))
                .frame(height: CGFloat(44).grown)
        #else
            Picker(id, selection: $selection) {
                ForEach(options, id: \.value) { Text($0.label).tag($0.value) }
            }
            .pickerStyle(.segmented)
            .labelsHidden()
            .wideSegments()
            .accessibilityIdentifier(id)
        #endif
    }
}

#if os(iOS)
    import UIKit

    /// UIKit's control: SwiftUI's segmented picker comes only in fixed heights and one text size. `page` paints a
    /// page's tabs (`PageSegments`): an opaque track and a clear chosen segment instead of the system's glass.
    struct SegmentedControl: UIViewRepresentable {
        let id: String
        let options: [(value: String, label: String)]
        @Binding var selection: String
        let font: CGFloat
        var page = false

        func makeCoordinator() -> Coordinator { Coordinator() }

        func makeUIView(context: Context) -> UISegmentedControl {
            let c = UISegmentedControl(items: options.map(\.label))
            c.accessibilityIdentifier = id
            c.addTarget(context.coordinator, action: #selector(Coordinator.changed(_:)), for: .valueChanged)
            c.setContentHuggingPriority(.defaultLow, for: .horizontal)
            c.setContentHuggingPriority(.defaultLow, for: .vertical)
            c.setContentCompressionResistancePriority(.defaultLow, for: .horizontal)
            c.setContentCompressionResistancePriority(.defaultLow, for: .vertical)
            return c
        }

        func updateUIView(_ c: UISegmentedControl, context: Context) {
            context.coordinator.picked = { selection = options[$0].value }
            let words = UIFont.systemFont(ofSize: font, weight: .semibold)
            c.setTitleTextAttributes([.font: words, .foregroundColor: UIColor(Theme.text2)], for: .normal)
            c.setTitleTextAttributes([.font: words, .foregroundColor: UIColor(Theme.text)], for: .selected)
            if page {
                c.backgroundColor = UIColor(Theme.bg2)
                c.selectedSegmentTintColor = UIColor(Theme.segmentOn)
            }
            let i = options.firstIndex { $0.value == selection } ?? UISegmentedControl.noSegment
            if c.selectedSegmentIndex != i { c.selectedSegmentIndex = i }
        }

        func sizeThatFits(_ proposal: ProposedViewSize, uiView: UISegmentedControl, context: Context) -> CGSize? {
            CGSize(width: proposal.width ?? uiView.intrinsicContentSize.width, height: proposal.height ?? 44)
        }

        @MainActor
        final class Coordinator: NSObject {
            var picked: (Int) -> Void = { _ in }

            @objc func changed(_ c: UISegmentedControl) {
                if c.selectedSegmentIndex >= 0 { picked(c.selectedSegmentIndex) }
            }
        }
    }
#endif

import SwiftUI

#if os(macOS)
    import AppKit

    /// Trial only. Every row in a tree of its own and all of them in one plain view, so that a step of the page touches
    /// none of them.
    struct HostedRows<Row: View>: View {
        @Environment(\.self) private var around
        let ids: [String]
        @ViewBuilder let row: (Int) -> Row

        var body: some View {
            let around = around
            Rows(ids: ids) { AnyView(row($0).environment(\.self, around)) }
        }
    }

    private struct Rows: NSViewRepresentable {
        let ids: [String]
        let make: (Int) -> AnyView

        func makeNSView(context: Context) -> Stack { Stack() }

        func updateNSView(_ stack: Stack, context: Context) { if stack.ids != ids { stack.takes(ids, ids.indices.map(make)) } }

        func sizeThatFits(_ proposal: ProposedViewSize, nsView: Stack, context: Context) -> CGSize? {
            guard let width = proposal.width, width.isFinite, width > 0 else { return nil }
            return CGSize(width: width, height: nsView.height(for: width))
        }

        final class Stack: NSView {
            private(set) var ids: [String] = []
            private var hosts: [NSHostingController<AnyView>] = []
            private var wide: CGFloat = 0
            private var high: CGFloat = 0

            override var isFlipped: Bool { true }

            func takes(_ ids: [String], _ rows: [AnyView]) {
                self.ids = ids
                for host in hosts { host.view.removeFromSuperview() }
                hosts = rows.map {
                    let host = NSHostingController(rootView: $0)
                    host.sizingOptions = []
                    host.safeAreaRegions = []
                    return host
                }
                for host in hosts { addSubview(host.view) }
                wide = 0
            }

            func height(for width: CGFloat) -> CGFloat {
                guard width != wide else { return high }
                wide = width
                high = 0
                for host in hosts {
                    let size = host.sizeThatFits(in: CGSize(width: width, height: .greatestFiniteMagnitude))
                    host.view.frame = CGRect(x: 0, y: high, width: width, height: size.height)
                    high += size.height + FeedStand.gap
                }
                high = max(0, high - FeedStand.gap)
                return high
            }
        }
    }
#else
    struct HostedRows<Row: View>: View {
        let ids: [String]
        @ViewBuilder let row: (Int) -> Row

        var body: some View { EmptyView() }
    }
#endif

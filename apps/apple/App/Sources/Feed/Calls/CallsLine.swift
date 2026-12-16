import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// A run of calls as one gray line (design system 66): what they did, the running one by name with the dots, and
/// failures in red. A tap opens the group's calls: a sheet on the phone, a popover beside the line on the desk.
struct CallsLine: View {
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @Environment(\.callsFocus) private var focus
    @Environment(\.lookBack) private var lookBack
    let id: String
    let entries: [CallEntry]
    let thread: String
    var inTurn = false
    var blocked = false

    var body: some View {
        if let line = CallWords.line(entries.map(\.words), inTurn: inTurn, blocked: blocked) {
            let shown = entries.shown(inTurn: inTurn)
            let open = focus?.group == id
            Button {
                if open { focus?.close() } else { focus?.open(id, shown) }
            } label: {
                words(line, open: open)
                    .popover(isPresented: Binding(get: { nav.desk && open }, set: { if !$0 { focus?.close() } }), arrowEdge: .bottom) {
                        if let focus { popover(shown, focus) }
                    }
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .padding(.horizontal, 10)
                    .frame(minHeight: 44)
                    .background(RoundedRectangle(cornerRadius: 14, style: .continuous).fill(open ? Theme.overlay(0.09) : Color.clear))
                    .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .padding(.horizontal, -10)
            .padding(.vertical, -4)
            .accessibilityElement(children: .combine)
            .accessibilityLabel(line.failed.isEmpty ? line.words : "\(line.words), \(line.failed)")
            .accessibilityAddTraits(.isButton)
            .accessibilityIdentifier("calls-line")
            .onDisappear {
                // On the desk the popover hangs off this line: a line that left the feed takes it along.
                if nav.desk, focus?.group == id { focus?.close() }
            }
            .task(id: entries.count) {
                guard !thread.isEmpty else { return }
                await StepPaging.shared.page(client, thread, first: false)
            }
            .onScrollVisibilityChange { seen in
                // A feed laid out whole draws this line once, off screen or on: coming into view pages the next steps.
                guard seen, !thread.isEmpty else { return }
                Task { await StepPaging.shared.page(client, thread, first: false) }
            }
        }
    }

    private func words(_ line: CallWords.Line, open: Bool) -> some View {
        HStack(spacing: 6) {
            Text(line.words)
                .foregroundStyle(line.running || open ? Theme.text : Theme.text2)
                .lineLimit(1)
            if !line.failed.isEmpty {
                Text(verbatim: "\u{00B7}").foregroundStyle(Theme.text3)
                HStack(spacing: 3) {
                    Image(systemName: "xmark").font(.scaled(size: 11, weight: .bold)).accessibilityHidden(true)
                    Text(line.failed).lineLimit(1).fixedSize()
                }
                .foregroundStyle(Theme.danger)
            }
            if line.running { Dots(size: 4).padding(.horizontal, 2) }
            Image(systemName: "chevron.right")
                .font(.scaled(size: 11, weight: .semibold))
                .foregroundStyle(Theme.text3)
                .accessibilityHidden(true)
        }
        .font(.scaled(size: 17))
    }

    /// The desk's popover: 420 wide on the list, 640 on a page of code, as tall as what it shows up to 560.
    private func popover(_ shown: [CallEntry], _ focus: CallsFocus) -> some View {
        let page = shown.first { $0.id == focus.call }
        let code = page?.call.map { ["execute", "read", "edit", "search"].contains($0.fact.kind) } ?? false
        return CallsPanel(entries: shown, thread: thread, focus: focus, inTurn: inTurn, blocked: blocked, sheet: false, lookBack: lookBack)
            .frame(width: CGFloat(code ? 640 : 420).kit)
            .presentationCompactAdaptation(.popover)
    }
}

import ClientKit
import DesignSystem
import SwiftUI

#if os(iOS)
    import UIKit
#endif

/// One file's changed lines (design system 55), unified or side by side. Hold lines (on the Mac, drag over their
/// numbers) to ask the thread about them or to copy them.
struct DiffWell: View {
    @Environment(AppModel.self) private var model
    let file: Protocol_V1_ChangedFile
    var split = false
    /// The thread to ask; empty when no thread opened it.
    let thread: String
    /// Shows the thread, with the lines in its input bar.
    let show: (String) -> Void
    @State private var held: Held?

    private struct Held: Equatable {
        var column: Int
        var from: Int
        var to: Int
        var done = false
        var range: ClosedRange<Int> { min(from, to)...max(from, to) }
    }

    var body: some View {
        let lines = PatchCache.lines(file.patch)
        if lines.isEmpty {
            Text(file.binary ? "Binary file" : file.truncated ? "Too large to show" : "No changed lines")
                .font(Theme.mono(14))
                .foregroundStyle(Theme.text2)
                .padding(.horizontal, 16)
                .padding(.vertical, 14)
                .frame(maxWidth: .infinity, alignment: .leading)
                .background(well)
                .accessibilityIdentifier("diff-none")
        } else {
            let columns = split ? [Patch.split(lines).left, Patch.split(lines).right] : [Patch.unified(lines)]
            VStack(alignment: .leading, spacing: 0) {
                HStack(alignment: .top, spacing: 0) {
                    ForEach(columns.indices, id: \.self) { c in column(columns[c], c) }
                }
                if file.truncated {
                    Text("The rest is too large to show").font(Theme.mono(14)).foregroundStyle(Theme.text2).padding(.horizontal, 12).padding(.top, 8)
                }
            }
            .padding(.vertical, 8)
            .background(well)
            .clipShape(RoundedRectangle(cornerRadius: 14, style: .continuous))
            .overlay { if held?.done == true { outside } }
            .overlay(alignment: held?.column == 0 && split ? .topLeading : .topTrailing) {
                if let held, held.done {
                    menu(columns[held.column], held).offset(y: 8 + DiffRuler(columns[held.column]).tops[held.range.upperBound + 1] + 8)
                }
            }
            .zIndex(held == nil ? 0 : 1)
            .region("diff")
            #if os(iOS)
                .sensoryFeedback(.impact(weight: .medium), trigger: held != nil) { _, now in now }
            #endif
            .onChange(of: split) { _, _ in held = nil }
        }
    }

    private var well: some View { RoundedRectangle(cornerRadius: 14, style: .continuous).fill(Theme.bg2) }

    private func column(_ rows: [PatchRow], _ c: Int) -> some View {
        DiffColumn(rows: rows, old: split && c == 0, key: file.patch)
            .equatable()
            .overlay(alignment: .topLeading) {
                if let held, held.column == c { mark(DiffRuler(rows), rows, held) }
            }
            .contentShape(Rectangle())
            .modifier(
                HoldLines(
                    began: { y in
                        let i = DiffRuler(rows).row(at: y)
                        guard rows[i].line != nil, !rows[i].hunk else { return }
                        held = Held(column: c, from: i, to: i)
                    },
                    moved: { y in
                        guard let h = held, h.column == c, !h.done else { return }
                        let i = DiffRuler(rows).row(at: y)
                        if i != h.to { held?.to = i }
                    },
                    ended: { if held?.column == c { held?.done = true } }))
    }

    /// The held lines: the bar on their left and the lighter ground, over every row between but a hunk's head.
    private func mark(_ ruler: DiffRuler, _ rows: [PatchRow], _ h: Held) -> some View {
        ForEach(h.range.filter { !rows[$0].hunk && rows[$0].line != nil }, id: \.self) { i in
            Color.white.opacity(0.1)
                .overlay(alignment: .leading) { Theme.text.frame(width: 3) }
                .frame(height: ruler.height(i))
                .offset(y: ruler.tops[i])
        }
        .allowsHitTesting(false)
        .accessibilityHidden(true)
    }

    private var outside: some View {
        Color.clear
            .contentShape(Rectangle().inset(by: -3000))
            .onTapGesture { held = nil }
            .accessibilityHidden(true)
    }

    private func menu(_ rows: [PatchRow], _ h: Held) -> some View {
        let lines = h.range.compactMap { rows[$0].line }.filter { $0.kind != .hunk }
        return VStack(spacing: 0) {
            if !thread.isEmpty {
                item("Ask the Thread", "arrowshape.turn.up.left", "ask-thread") {
                    Quotes.shared.held[thread] = Patch.quote(file.path, lines)
                    show(thread)
                }
            }
            item("Copy", "square.on.square", "copy-lines") {
                Clipboard.copy(lines.map(\.text).joined(separator: "\n"))
                model.show("Copied")
            }
        }
        .frame(width: CGFloat(250).kit)
        .clipShape(RoundedRectangle(cornerRadius: 22, style: .continuous))
        .glassEffect(.regular.interactive(), in: .rect(cornerRadius: 22))
        .padding(.horizontal, 16)
        .transition(.scale(scale: 0.9, anchor: .topTrailing).combined(with: .opacity))
    }

    private func item(_ words: String, _ symbol: String, _ id: String, _ act: @escaping () -> Void) -> some View {
        Button {
            held = nil
            act()
        } label: {
            HStack {
                Text(words).font(.scaled(size: 19)).foregroundStyle(Theme.text)
                Spacer(minLength: 8)
                Image(systemName: symbol).font(.scaled(size: 17)).foregroundStyle(Theme.text2)
            }
            .padding(.horizontal, 16)
            .frame(height: CGFloat(50).kit)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier(id)
    }
}

/// A patch's lines, parsed once: a well asks again each time it is drawn.
@MainActor
enum PatchCache {
    private static var parsed: [String: [PatchLine]] = [:]

    static func lines(_ patch: String) -> [PatchLine] {
        if let l = parsed[patch] { return l }
        let l = Array(Patch.lines(patch).prefix(Patch.most))
        if parsed.count >= 64 { parsed.removeAll(keepingCapacity: true) }
        parsed[patch] = l
        return l
    }
}

/// Holding lines: a long press and a drag on iPhone, which leaves the page's own scrolling alone; on the Mac a drag
/// from a line's number.
private struct HoldLines: ViewModifier {
    let began: (CGFloat) -> Void
    let moved: (CGFloat) -> Void
    let ended: () -> Void
    #if os(macOS)
        @State private var on = false
    #endif

    func body(content: Content) -> some View {
        #if os(iOS)
            content.gesture(LinePress(began: began, moved: moved, ended: ended))
        #else
            content.simultaneousGesture(
                DragGesture(minimumDistance: 0)
                    .onChanged { d in
                        if !on {
                            guard d.startLocation.x < 60 else { return }
                            on = true
                            began(d.startLocation.y)
                        }
                        moved(d.location.y)
                    }
                    .onEnded { _ in
                        if on { ended() }
                        on = false
                    })
        #endif
    }
}

#if os(iOS)
    private struct LinePress: UIGestureRecognizerRepresentable {
        let began: (CGFloat) -> Void
        let moved: (CGFloat) -> Void
        let ended: () -> Void

        func makeUIGestureRecognizer(context: Context) -> UILongPressGestureRecognizer {
            let g = UILongPressGestureRecognizer()
            g.minimumPressDuration = 0.35
            return g
        }

        func handleUIGestureRecognizerAction(_ g: UILongPressGestureRecognizer, context: Context) {
            let y = context.converter.localLocation.y
            switch g.state {
            case .began: began(y)
            case .changed: moved(y)
            case .ended, .cancelled, .failed: ended()
            default: break
            }
        }
    }
#endif

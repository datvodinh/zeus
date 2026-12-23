import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// One row of a step card (design system 66): done with a small check, failed with an x and "Failed", the running
/// one with moving dots and its clock. Open, it says how the step went in the words the step has, and Full Output
/// pushes the step's own page.
struct StepRowView: View {
    @Environment(Nav.self) private var nav
    let row: StepRows.Row
    let calls: [String: ToolCall]
    let steps: [String: StepRowVm]
    let thread: String
    let now: Int64
    let live: CallLive
    let focus: CallsFocus

    private var key: String { row.ids.first ?? "" }
    private var open: Bool { focus.row == key }
    private var running: Bool { row.running && live.inTurn && !live.blocked }

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            Button {
                withAnimation(.settle) { focus.row = open ? nil : key }
            } label: {
                header
            }
            .buttonStyle(.plain)
            .accessibilityElement(children: .combine)
            .accessibilityAddTraits(open ? [.isButton, .isSelected] : .isButton)
            .accessibilityIdentifier(row.group == "computer" ? "step-computer" : "call-row")
            if open {
                detail
                    .padding(.horizontal, 16)
                    .padding(.bottom, 12)
                    .transition(.opacity)
            }
        }
    }

    private var header: some View {
        HStack(spacing: 12) {
            glyph.frame(width: 24, height: 24)
            Text(row.words)
                .font(.scaled(size: 16, weight: .medium))
                .foregroundStyle(Theme.text)
                .lineLimit(2)
                .multilineTextAlignment(.leading)
                .frame(maxWidth: .infinity, alignment: .leading)
            meta
        }
        .padding(.horizontal, 16)
        .padding(.vertical, 8)
        .frame(minHeight: 42)
        .contentShape(.rect)
    }

    @ViewBuilder
    private var glyph: some View {
        if running {
            Dots(size: 4)
        } else if row.failed {
            Image(systemName: "xmark").font(.scaled(size: 14, weight: .bold)).foregroundStyle(Theme.danger).accessibilityHidden(true)
        } else {
            Image(systemName: "checkmark").font(.scaled(size: 13, weight: .semibold)).foregroundStyle(Theme.text3).accessibilityHidden(true)
        }
    }

    @ViewBuilder
    private var meta: some View {
        if running, let c = calls[key] {
            Text(verbatim: CallWords.clock(now - c.tsMs)).font(Theme.mono(14)).foregroundStyle(Theme.text3)
        } else if row.failed {
            Text("Failed").font(.scaled(size: 16, weight: .semibold)).foregroundStyle(Theme.danger)
        } else if !row.stat.isEmpty {
            Text(verbatim: row.stat).font(Theme.mono(14)).foregroundStyle(Theme.text3)
        }
    }

    private func tookMs(_ id: String) -> Int64? {
        guard let c = calls[id], let s = steps[id], s.atMs > c.tsMs else { return nil }
        return s.atMs - c.tsMs
    }

    private func said(_ words: String) -> some View {
        Text(words)
            .font(.scaled(size: 15, weight: .medium))
            .foregroundStyle(Theme.text2)
            .frame(maxWidth: .infinity, alignment: .leading)
    }

    @ViewBuilder
    private var detail: some View {
        VStack(alignment: .leading, spacing: 10) {
            switch row.group {
            case "computer":
                if let step = steps[key] {
                    StepShot(thread: thread, step: step)
                    if !step.why.isEmpty { said(step.why) }
                }
                outcome(key)
            case "edit":
                ForEach(files, id: \.id) { f in file(f) }
            case "read":
                said(StepRows.names(row.files))
            default:
                if row.ids.count == 1 { outcome(key) }
            }
            fullOutput
        }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("step-detail")
    }

    @ViewBuilder
    private func outcome(_ id: String) -> some View {
        if let c = calls[id] {
            let words = StepRows.outcome(c.fact, tookMs: tookMs(id))
            if !words.isEmpty { said(words).accessibilityIdentifier("step-outcome") }
        }
    }

    /// One file an edit changed, with the lines it added and removed; a tap opens the changed lines.
    private struct Changed {
        let id: String
        let call: String
        let path: String
        let stat: String
    }

    private var files: [Changed] {
        row.ids.flatMap { id -> [Changed] in
            guard let c = calls[id] else { return [] }
            let diffs = c.content.filter { $0.type == "diff" }
            if diffs.isEmpty { return [Changed(id: id, call: id, path: c.fact.file, stat: "")] }
            return diffs.map { Changed(id: "\(id)\($0.path)", call: id, path: $0.path, stat: CallWords.diffStat($0.diff)) }
        }
    }

    private func file(_ f: Changed) -> some View {
        Button {
            nav.open(.call(thread, f.call))
        } label: {
            HStack(spacing: 8) {
                Text(f.path.isEmpty ? "A file" : StepRows.names([f.path]))
                    .font(.scaled(size: 15, weight: .medium))
                    .foregroundStyle(Theme.text)
                    .lineLimit(1)
                    .truncationMode(.middle)
                Spacer(minLength: 8)
                if !f.stat.isEmpty { Text(verbatim: f.stat).font(Theme.mono(14)).foregroundStyle(Theme.text3) }
                Image(systemName: "chevron.right")
                    .font(.small(12, weight: .semibold))
                    .foregroundStyle(Theme.text3)
                    .accessibilityHidden(true)
            }
            .frame(minHeight: 32)
            .contentShape(.rect)
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("step-file")
    }

    private var fullOutput: some View {
        Button {
            nav.open(.call(thread, key))
        } label: {
            HStack(spacing: 4) {
                Text("Full Output")
                Image(systemName: "chevron.right").font(.small(12, weight: .semibold)).accessibilityHidden(true)
            }
            .font(.small(14, weight: .semibold))
            .foregroundStyle(Theme.text2)
            .frame(minHeight: 32)
            .contentShape(.rect)
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("step-full-output")
    }
}

/// A computer step's screen as it was after the step, 150 tall in rounded corners.
private struct StepShot: View {
    @Environment(Client.self) private var client
    let thread: String
    let step: StepRowVm

    var body: some View {
        let pics = StepPictures.shared
        let key = StepPictures.key(thread, step.index)
        Group {
            if let img = pics.images[key] {
                Image(platform: img)
                    .resizable()
                    .scaledToFill()
                    .frame(maxWidth: .infinity, minHeight: 150, maxHeight: 150)
                    .clipped()
                    // Clipping hides what the picture has past its 150 but still takes touches there, over the row above.
                    .allowsHitTesting(false)
                    .background(Theme.bg3)
                    .accessibilityLabel(step.label)
                    .accessibilityIdentifier("step-picture")
            } else if step.hasPicture, !pics.gone.contains(key) {
                PictureShimmer().frame(height: 150)
            }
        }
        .clipShape(RoundedRectangle(cornerRadius: 13, style: .continuous))
        .task(id: key) {
            guard step.hasPicture else { return }
            await pics.load(client.stepPicture(thread, index: step.index), key: key, base: client.base)
        }
    }
}

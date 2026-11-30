import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// The first lines of a pull request (its title, state and branches), or of a thread's work before it is one.
struct ChangeHead: View {
    @Environment(Client.self) private var client
    let change: ChangeModel

    var body: some View {
        let pull = change.pull(client)
        let id = change.thread(client)
        let thread = id.isEmpty ? nil : client.thread(id).thread
        VStack(alignment: .leading, spacing: 8) {
            Text(pull?.title ?? thread?.title ?? "")
                .font(.scaled(size: 24, weight: .semibold))
                .foregroundStyle(Theme.text)
                .lineLimit(3)
                .accessibilityAddTraits(.isHeader)
                .accessibilityIdentifier("change-title")
            if let pull {
                HStack(spacing: 8) {
                    GitMark(state: pull.state, size: 18)
                    Text(GitMark.word(pull.state)).fontWeight(.semibold).foregroundStyle(GitMark.color(pull.state))
                        .accessibilityIdentifier("change-state")
                    dot
                    Text(verbatim: "#\(pull.number)").font(Theme.mono(17)).foregroundStyle(Theme.text2).fixedSize()
                    if !pull.thread.isEmpty {
                        dot
                        ThreadTag(id: pull.thread, title: pull.threadTitle, thread: thread)
                    }
                }
                .font(.scaled(size: 17))
                .frame(minHeight: CGFloat(26).grown)
                Text("\(pull.head) \(Text(verbatim: "\u{2192}").foregroundStyle(Theme.text3)) \(pull.base)")
                    .font(Theme.mono(15))
                    .foregroundStyle(Theme.text2)
                    .accessibilityLabel("\(pull.head) into \(pull.base)")
                    .accessibilityIdentifier("change-branch")
            } else if let work = change.work {
                WorkLines(work: work, thread: thread)
            }
        }
        .padding(.horizontal, 4)
        .frame(maxWidth: .infinity, alignment: .leading)
        .region("change-head")
    }

    private var dot: some View { Text(verbatim: "\u{00B7}").foregroundStyle(Theme.text3) }
}

/// Where a thread's work is: what the thread does, or the computer that is off and when it was saved; then its branch.
private struct WorkLines: View {
    let work: Protocol_V1_ChangedFiles
    let thread: ThreadVm?

    var body: some View {
        let off = !work.machineOnline && !work.machineName.isEmpty
        Group {
            if off {
                StatusWords(.offline, Text("\(work.machineName) is offline").font(.scaled(size: 17)))
            } else if let thread {
                HStack(spacing: 8) {
                    let mark: Mark = thread.state == "working" ? .running : thread.mark
                    if mark != .none { MarkGlyph(mark: mark) }
                    state(thread).font(.scaled(size: 17)).foregroundStyle(Theme.text2)
                }
            }
        }
        .frame(minHeight: CGFloat(26).grown)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("change-state")
        branch(off)
            .font(.scaled(size: 15))
            .foregroundStyle(Theme.text2)
            .accessibilityIdentifier("change-branch")
    }

    private func state(_ t: ThreadVm) -> Text {
        let word =
            switch t.state {
            case "needs_you": "Needs you"
            case "review_ready": "Ready for review"
            case "done": "Done"
            case "failed": "Failed"
            case "paused": "Paused"
            default: "Working"
            }
        return work.asOfMs > 0 ? Theme.timed("\(word) \u{00B7} \(Fmt.clock(work.asOfMs))", 17) : Text(word)
    }

    private func branch(_ off: Bool) -> Text {
        let name = Text(verbatim: work.branch).font(Theme.mono(15))
        if off, work.asOfMs > 0 { return Text("\(name) \(Theme.timed("\u{00B7} as of \(Fmt.clock(work.asOfMs))", 15))") }
        return work.pushed ? name : Text("\(name) \u{00B7} not pushed yet")
    }
}

/// A thread's tag outside a sentence: its glyph and name in the 26 tall capsule. Opens the thread.
struct ThreadTag: View {
    @Environment(Nav.self) private var nav
    let id: String
    let title: String
    let thread: ThreadVm?

    var body: some View {
        Button {
            nav.returnToThread(id)
        } label: {
            HStack(spacing: 4) {
                if let thread, thread.mark != .none { MarkGlyph(mark: thread.mark) }
                Text(title).font(.scaled(size: 17, weight: .semibold)).foregroundStyle(Theme.text).lineLimit(1)
            }
            .opacity(["done", "review_ready"].contains(thread?.state ?? "") ? 0.62 : 1)
            .padding(.leading, 7)
            .padding(.trailing, 10)
            .frame(height: CGFloat(26).grown)
            .background(Capsule().fill(Theme.bg3))
            .contentShape(Capsule())
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("change-thread")
    }
}

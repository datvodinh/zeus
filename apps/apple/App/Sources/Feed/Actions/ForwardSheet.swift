import ClientKit
import CoreFFI
import DesignSystem
import Observation
import SwiftUI

/// Forward to (design system 48): New thread, the project's open threads, then the done ones behind "N more".
struct ForwardSheet: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(\.dismiss) private var dismiss
    let ref: MessageRef
    let project: String
    @State private var more = false
    @State private var sent = false

    var body: some View {
        let ts = client.threads(project).sorted { $0.updatedMs > $1.updatedMs }
        let open = ts.filter { $0.state != "done" }
        let done = ts.filter { $0.state == "done" }
        ScrollView {
            VStack(spacing: 12) {
                ZStack {
                    Text("Forward to").font(.scaled(size: 17, weight: .semibold))
                    HStack {
                        Spacer()
                        RoundGlass(action: { dismiss() }) { Image(systemName: "xmark") }
                            .accessibilityLabel("Close")
                            .accessibilityIdentifier("forward-close")
                    }
                }
                .frame(height: 44)
                well {
                    Button {
                        Task { await forward(thread: "", new: true) }
                    } label: {
                        HStack {
                            Text("New thread").font(.scaled(size: 19))
                            Spacer()
                            Image(systemName: "plus").font(.scaled(size: 18)).foregroundStyle(Theme.text2).accessibilityHidden(true)
                        }
                        .padding(.horizontal, 16)
                        .frame(height: 56)
                        .contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                    .accessibilityIdentifier("forward-new")
                }
                if !open.isEmpty {
                    well {
                        ForEach(Array(open.enumerated()), id: \.element.id) { i, t in
                            if i > 0 { Sep() }
                            row(t)
                        }
                    }
                }
                if let first = done.first {
                    well {
                        row(first)
                        if done.count > 1 {
                            Sep()
                            if more {
                                ForEach(Array(done.dropFirst().enumerated()), id: \.element.id) { i, t in
                                    if i > 0 { Sep() }
                                    row(t)
                                }
                            } else {
                                Button {
                                    withAnimation(.easeOut(duration: 0.2)) { more = true }
                                } label: {
                                    Text("\(done.count - 1) more \u{203A}").font(.scaled(size: 17)).foregroundStyle(Theme.text2)
                                        .frame(maxWidth: .infinity, alignment: .leading).padding(.horizontal, 16).frame(height: 56)
                                        .contentShape(Rectangle())
                                }
                                .buttonStyle(.plain)
                            }
                        }
                    }
                }
            }
            .padding(.horizontal, 16)
            .padding(.top, 14)
            .padding(.bottom, 24)
        }
        .scrollBounceBehavior(.basedOnSize)
        .presentationDetents([.medium, .large])
        .presentationDragIndicator(.visible)
        #if os(iOS)
            .sensoryFeedback(.success, trigger: sent)
        #endif
        .region("forward-sheet")
    }

    private func well(@ViewBuilder _ content: () -> some View) -> some View {
        VStack(spacing: 0, content: content)
            .background(RoundedRectangle(cornerRadius: 22, style: .continuous).fill(Theme.overlay(0.07)))
    }

    private func row(_ t: ThreadVm) -> some View {
        let asks = t.state == "needs_you"
        return Button {
            Task { await forward(thread: t.id, new: false) }
        } label: {
            HStack(spacing: 12) {
                MarkGlyph(mark: t.mark == .none ? .running : t.mark)
                VStack(alignment: .leading, spacing: 2) {
                    Text(t.title).font(.scaled(size: 19, weight: asks ? .semibold : .regular)).foregroundStyle(Theme.text).lineLimit(1)
                    Text(ThreadWords.sub(t)).font(.scaled(size: 16)).foregroundStyle(asks ? Theme.text : Theme.text2).lineLimit(1)
                }
                Spacer(minLength: 0)
            }
            .padding(.horizontal, 16)
            .frame(height: 72)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("forward-thread")
    }

    private func forward(thread: String, new: Bool) async {
        let ok =
            await model.run(
                .messageForward(
                    .with {
                        $0.stream = ref.stream
                        $0.message = ref.id
                        $0.thread = thread
                        $0.new = new
                    })) != nil
        if ok {
            sent.toggle()
            dismiss()
        }
    }
}

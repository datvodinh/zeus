import ClientKit
import Components
import CoreFFI
import DesignSystem
import SwiftUI
import UniformTypeIdentifiers

/// Threads tab: the project's artifacts, Needs you, Working, Recent files, then the latest five of Done and "N more".
struct OverviewThreads: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @Environment(\.coverZoom) private var zoom
    let project: String
    let files: [Protocol_V1_FileEntry]
    @State private var moreDone = false

    var body: some View {
        let chat = client.chat(project)
        let ts = client.threads(project).sorted { $0.updatedMs > $1.updatedMs }
        let questions = chat.items.compactMap { if case .question(_, _, let q) = $0, q.state == "open" { q } else { nil } }
        let asking = ts.filter { t in t.state == "needs_you" || t.state == "failed" || questions.contains { $0.thread == t.id } }
        let done = ts.filter { $0.rested && !asking.contains($0) }
        let working = ts.filter { !asking.contains($0) && !done.contains($0) }
        let made = chat.artifacts
        Loading(ready: chat.loaded, failed: client.loadFailure("threads", loaded: chat.loaded, model: model)) {
            if ts.isEmpty {
                StateView(scene: .threads, title: "No threads yet").frame(maxHeight: .infinity).region("threads-empty")
            } else {
                ScrollView {
                    VStack(alignment: .leading, spacing: 0) {
                        if !made.isEmpty { ArtifactsRow(project: project, artifacts: made) }
                        if !asking.isEmpty {
                            OverviewLabel(title: "Needs you", count: asking.count, top: made.isEmpty ? 22 : 28)
                            rows(asking) { t in (Self.asks(t, questions.first { $0.thread == t.id }), Theme.text) }
                        }
                        if !working.isEmpty {
                            OverviewLabel(title: "Working", count: working.count, top: asking.isEmpty && made.isEmpty ? 22 : 28)
                            rows(working) { (ThreadWords.sub($0), Theme.text2) }
                        }
                        if !files.isEmpty {
                            OverviewLabel(title: "Recent files", top: asking.isEmpty && working.isEmpty && made.isEmpty ? 22 : 28)
                            ScrollView(.horizontal, showsIndicators: false) {
                                HStack(spacing: 12) {
                                    ForEach(files.prefix(8), id: \.path) { FileCard(project: project, file: $0).frame(width: 148) }
                                }
                                .padding(.horizontal, 16)
                            }
                            .padding(.horizontal, -16)
                            .region("recent-files")
                        }
                        if !done.isEmpty {
                            OverviewLabel(
                                title: "Done", count: done.count,
                                top: asking.isEmpty && working.isEmpty && files.isEmpty && made.isEmpty ? 22 : 28)
                            rows(moreDone || done.count <= 5 ? done : Array(done.prefix(5))) { t in
                                (t.latest.isEmpty ? t.stateLine : t.latest, Theme.text2)
                            }
                            if done.count > 5, !moreDone {
                                Button {
                                    withAnimation(.easeOut(duration: 0.2)) { moreDone = true }
                                } label: {
                                    Text("\(done.count - 5) more").font(.scaled(size: 17)).foregroundStyle(Theme.text2)
                                        .padding(.leading, 34)
                                        .frame(maxWidth: .infinity, minHeight: 44, alignment: .leading)
                                        .contentShape(Rectangle())
                                }
                                .buttonStyle(.plain)
                                .padding(.top, 12)
                                .accessibilityIdentifier("overview-more-done")
                            }
                        }
                    }
                    .animation(.easeOut(duration: 0.3), value: ts.map { "\($0.id):\($0.state)" })
                    .padding(.horizontal, 16)
                    .padding(.bottom, 32)
                }
                .refreshable { await client.refresh([Streams.chat(project)]) }
            }
        } skeleton: {
            CellsSkeleton(groups: [3, 2])
        }
        .region("threads-grid")
        .task(id: project) { await client.watching([Streams.chat(project)]) }
    }

    /// What a Needs you row says: the question as asked (a confirmation with what it runs), else why it stopped.
    static func asks(_ t: ThreadVm, _ q: QuestionVm?) -> String {
        guard let q, let prompt = q.items.first?.prompt, !prompt.isEmpty else { return t.stateLine }
        return q.from == "policy" ? "Allow \u{201C}\(prompt)\u{201D}?" : prompt
    }

    private func rows(_ list: [ThreadVm], line: @escaping (ThreadVm) -> (String, Color)) -> some View {
        let made = client.chat(project).artifacts
        return VStack(alignment: .leading, spacing: 22) {
            ForEach(list) { t in
                let l = line(t)
                OverviewThreadRow(
                    thread: t, line: l.0, lineColor: l.1,
                    files: files.filter { $0.by.threadID == t.id },
                    artifacts: made.filter { $0.thread == t.id }
                )
                .modifier(ZoomSource(id: "thread-\(t.id)", ns: zoom))
                .transition(.opacity)
            }
        }
    }
}

/// One thread on the Overview: its state glyph, the title and the time of its last activity, the latest line, then
/// the live picture, the artifacts it published and the files it made, joined to the glyph by the chat's connector
/// curve.
struct OverviewThreadRow: View {
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @Environment(\.openFile) private var openFile
    let thread: ThreadVm
    let line: String
    let lineColor: Color
    let files: [Protocol_V1_FileEntry]
    var artifacts: [ArtifactVm] = []
    @State private var chipsMid: CGFloat = 0

    var body: some View {
        let t = thread
        let picture =
            ["working", "paused"].contains(t.state) && !t.rested
            && (t.needsKind == "computer" || client.thread(t.id).screen != nil)
        let chips = picture || !files.isEmpty || !artifacts.isEmpty
        HStack(alignment: .top, spacing: 12) {
            MarkGlyph(mark: glyph(t))
                .frame(width: 22, height: 24)
            VStack(alignment: .leading, spacing: 0) {
                HStack(alignment: .firstTextBaseline, spacing: 10) {
                    Text(t.title).font(.scaled(size: 19, weight: .semibold)).foregroundStyle(Theme.text).lineLimit(1)
                    Spacer(minLength: 0)
                    OverviewTime(ms: t.updatedMs)
                }
                .frame(minHeight: 24)
                if !line.isEmpty {
                    lineText(line)
                        .font(.scaled(size: 17))
                        .foregroundStyle(lineColor)
                        .lineSpacing(2)
                        .lineLimit(2)
                        .padding(.top, 2)
                        .accessibilityIdentifier("overview-line")
                }
                if chips {
                    chipRow(t, picture: picture)
                        .padding(.top, 10)
                        .onGeometryChange(for: CGFloat.self) {
                            $0.frame(in: .named("overview-row")).midY
                        } action: {
                            chipsMid = $0
                        }
                }
            }
        }
        .background(alignment: .topLeading) {
            if chips, chipsMid > 0 {
                RowConnector(mid: chipsMid)
                    .stroke(Theme.bg4, style: StrokeStyle(lineWidth: 2, lineCap: .round))
                    .frame(width: 34, height: chipsMid + 1, alignment: .topLeading)
            }
        }
        .coordinateSpace(.named("overview-row"))
        .contentShape(Rectangle())
        .onTapGesture { open() }
        .accessibilityElement(children: .combine)
        .accessibilityAddTraits(.isButton)
        .accessibilityAction { open() }
        .accessibilityIdentifier(id(t))
    }

    /// The latest line, with a leading plan count ("2/5") and clock times in Geist Mono.
    private func lineText(_ s: String) -> Text {
        guard let r = s.range(of: #"^\d+/\d+"#, options: .regularExpression) else { return Theme.timed(s, 17) }
        return Text("\(Text(verbatim: String(s[r])).font(Theme.mono(16)))\(Theme.timed(String(s[r.upperBound...]), 17))")
    }

    private func open() {
        nav.zoomThread = thread.id
        nav.open(.thread(thread.id))
    }

    private func glyph(_ t: ThreadVm) -> Mark {
        if t.rested { return .done }
        return switch t.state {
        case "working": .running
        case "done", "review_ready": .done
        default: t.mark
        }
    }

    private func id(_ t: ThreadVm) -> String {
        if ["needs_you", "failed"].contains(t.state) { return "overview-asking" }
        return t.rested ? "overview-done-thread" : "overview-working"
    }

    private func chipRow(_ t: ThreadVm, picture: Bool) -> some View {
        let total = artifacts.count + files.count
        return ViewThatFits(in: .horizontal) {
            ForEach((0...total).reversed(), id: \.self) { n in
                HStack(spacing: 8) {
                    if picture { livePicture(t) }
                    ForEach(artifacts.prefix(n), id: \.name) { ArtifactChip(a: $0) }
                    ForEach(files.prefix(max(0, n - artifacts.count)), id: \.path) { chip($0) }
                    if n < total {
                        Text(verbatim: "+\(total - n)")
                            .font(.scaled(size: 17, weight: .medium))
                            .foregroundStyle(Theme.text2)
                            .padding(.horizontal, 12)
                            .frame(height: 40)
                            .background(RoundedRectangle(cornerRadius: 14, style: .continuous).fill(Theme.bg2))
                            .accessibilityIdentifier("overview-more-chips")
                    }
                }
                .fixedSize()
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .frame(height: 40)
    }

    @ViewBuilder
    private func livePicture(_ t: ThreadVm) -> some View {
        if client.thread(t.id).screen != nil {
            ThreadFace(thread: t, radius: 10)
                .frame(width: 64, height: 40)
                .clipShape(RoundedRectangle(cornerRadius: 10, style: .continuous))
                .allowsHitTesting(false)
                .accessibilityIdentifier("overview-picture")
        } else {
            RoundedRectangle(cornerRadius: 10, style: .continuous).fill(Theme.bg3).frame(width: 64, height: 40)
                .accessibilityIdentifier("overview-picture")
        }
    }

    private func chip(_ f: Protocol_V1_FileEntry) -> some View {
        Button {
            openFile?(FileOpen(project: thread.project, path: f.path, entry: f))
        } label: {
            HStack(spacing: 8) {
                Image(systemName: FileWords.icon(f)).font(.scaled(size: 16)).foregroundStyle(Theme.text2).accessibilityHidden(true)
                Text(f.name).font(.scaled(size: 17, weight: .medium)).foregroundStyle(Theme.text).lineLimit(1)
            }
            .padding(.leading, 10)
            .padding(.trailing, 14)
            .frame(height: 40)
            .background(RoundedRectangle(cornerRadius: 14, style: .continuous).fill(Theme.bg2))
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("file-chip")
    }
}

/// The time on the right of an Overview row: "now" and weekdays in SF 15, clock times in Geist Mono 14, all text3.
struct OverviewTime: View {
    let ms: Int64

    var body: some View {
        let s = max(0, (Fmt.nowMs() - ms) / 1000)
        let cal = Calendar.current
        let d = Fmt.date(ms)
        Group {
            if ms <= 0 {
                EmptyView()
            } else if s < 60 {
                Text("now").font(.scaled(size: 15))
            } else if cal.isDateInToday(d) {
                Text(verbatim: Fmt.clock(ms)).font(Theme.mono(14))
            } else if s < 6 * 86_400 {
                Text(d, format: .dateTime.weekday(.abbreviated)).font(.scaled(size: 15))
            } else {
                Text(d, format: .dateTime.month(.abbreviated).day()).font(.scaled(size: 15))
            }
        }
        .foregroundStyle(Theme.text3)
        .lineLimit(1)
        .fixedSize()
    }
}

/// The connector from a row's glyph to its chip row: down from 6 under the glyph, then right with a 10 radius into the
/// middle of the chip row, ending 6 before the first chip.
private struct RowConnector: Shape {
    let mid: CGFloat

    func path(in r: CGRect) -> Path {
        var p = Path()
        p.move(to: CGPoint(x: 11, y: 25))
        p.addArc(tangent1End: CGPoint(x: 11, y: mid), tangent2End: CGPoint(x: 28, y: mid), radius: 10)
        p.addLine(to: CGPoint(x: 28, y: mid))
        return p
    }
}

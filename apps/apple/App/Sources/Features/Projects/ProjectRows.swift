import ClientKit
import Components
import CoreFFI
import DesignSystem
import SwiftUI

/// A project's Mochi (design system 31): the bust on one of three gray circles, static at every size.
struct MochiAvatar: View {
    let project: Project
    var size: CGFloat = 60

    var body: some View {
        let a = ProjectLook.avatar(id: project.id, avatar: project.avatar)
        MochiBust(look: a.look, tone: a.tone, size: size)
    }
}

struct MochiBust: View {
    let look: String
    let tone: String
    var size: CGFloat = 60

    static func fill(_ tone: String) -> Color {
        switch tone {
        case "2": Theme.bg3
        case "3": Theme.bg4
        default: Theme.bg2
        }
    }

    var body: some View {
        Image("mochi-\(look)")
            .resizable()
            .scaledToFill()
            .frame(width: size, height: size)
            .background(Self.fill(tone))
            .clipShape(Circle())
            .accessibilityHidden(true)
    }
}

/// The count on a project row (design system 32): white with ink digits for open questions, raised for unread
/// messages, nothing otherwise. The 30 × 24 slot is always kept.
struct CountBadge: View {
    let questions: Int
    let unread: Int

    var body: some View {
        let n = questions > 0 ? questions : unread
        ZStack {
            if n > 0 {
                Text("\(n)")
                    .font(.scaled(size: 14, weight: .semibold))
                    .monospacedDigit()
                    .contentTransition(.numericText())
                    .foregroundStyle(questions > 0 ? Theme.onAccent : Theme.text)
                    .padding(.horizontal, n > 9 ? 6 : 0)
                    .frame(minWidth: CGFloat(24).kit, minHeight: CGFloat(24).kit)
                    .background(Capsule().fill(questions > 0 ? Theme.accent : Theme.bg4))
                    .accessibilityLabel(questions > 0 ? "\(n) question\(n == 1 ? "" : "s")" : "\(n) unread")
                    .accessibilityIdentifier(questions > 0 ? "question-count" : "unread-count")
            }
        }
        .frame(width: CGFloat(30).kit, height: CGFloat(24).kit, alignment: .trailing)
        .animation(.snappy(duration: 0.2), value: n)
    }
}

/// The working dot on an avatar's bottom-right: an 18 pt circle in the page color holding a pulsing 12 pt white dot.
struct WorkingDot: View {
    @Environment(\.accessibilityReduceMotion) private var still
    @State private var dim = false

    var body: some View {
        Circle().fill(Theme.text).frame(width: 12, height: 12)
            .opacity(dim ? 0.45 : 1)
            .frame(width: 18, height: 18)
            .background(Circle().fill(Theme.bg))
            .onAppear {
                guard !still else { return }
                withAnimation(.easeInOut(duration: 0.8).repeatForever(autoreverses: true)) { dim = true }
            }
            .accessibilityIdentifier("working-dot")
    }
}

/// One row of Projects (design system 1): the Mochi, the name and time, then two lines of the last message and the
/// count. 88 tall in every state. In the Mac's sidebar (mac-spec, Sidebar 4) it is 76 tall with a 47 avatar, the name
/// 16 and the preview 14 / 19, and the sidebar pads its sides.
struct ProjectRowView: View {
    let project: Project
    var side = false

    var body: some View {
        let last = project.hasLastMessage ? project.lastMessage : nil
        let asks = project.openQuestions > 0
        HStack(alignment: .center, spacing: side ? 11 : 14) {
            MochiAvatar(project: project, size: side ? 47 : 60)
                .overlay(alignment: .bottomTrailing) {
                    if project.activeThreads > 0 { WorkingDot().scaleEffect(side ? 0.9 : 1).offset(x: 1, y: 1) }
                }
            VStack(alignment: .leading, spacing: 2) {
                HStack(alignment: .firstTextBaseline, spacing: 6) {
                    Text(project.name)
                        .font(.scaled(size: side ? 18 : 19, weight: .semibold))
                        .foregroundStyle(Theme.text)
                        .lineLimit(1)
                    if project.muted {
                        Image(systemName: "bell.slash.fill")
                            .font(.scaled(size: 13))
                            .foregroundStyle(Theme.text3)
                            .accessibilityLabel("Muted")
                    }
                    Spacer(minLength: 8)
                    time(last?.atMs ?? project.createdMs)
                }
                HStack(alignment: .top, spacing: 8) {
                    preview(last, asks: asks)
                        .font(.scaled(size: side ? 16 : 17))
                        .lineSpacing(side ? 2 : 3)
                        .lineLimit(2, reservesSpace: true)
                        .frame(maxWidth: .infinity, alignment: .leading)
                    CountBadge(questions: Int(project.openQuestions), unread: Int(project.unread))
                        .padding(.top, 1)
                }
            }
        }
        .padding(.horizontal, side ? 0 : Theme.S.edge)
        .frame(minHeight: side ? 76 : 88)
        .contentShape(Rectangle())
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("project-row")
    }

    @ViewBuilder
    private func time(_ ms: Int64) -> some View {
        if ms > 0, Calendar.current.isDateInToday(Fmt.date(ms)) {
            Text(Fmt.clock(ms)).font(Theme.mono(14)).foregroundStyle(Theme.text3)
        } else {
            Text(Self.day(ms)).font(.scaled(size: 15)).foregroundStyle(Theme.text3)
        }
    }

    /// "Mon" within a week, "Nov 12" before.
    static func day(_ ms: Int64) -> String {
        guard ms > 0 else { return "" }
        let d = Fmt.date(ms)
        let f = DateFormatter()
        f.setLocalizedDateFormatFromTemplate(Date().timeIntervalSince(d) < 6 * 86_400 ? "EEE" : "MMM d")
        return f.string(from: d)
    }

    /// The last message: yours start with "You:", a thread's with its title, a thread that asks with "<title> asks:".
    /// Until there is one, the project's repositories.
    private func preview(_ m: Protocol_V1_LastMessage?, asks: Bool) -> Text {
        let tone = asks ? Theme.text : Theme.text2
        guard let m else { return Text(verbatim: RepoName.line(project.repos)).foregroundStyle(Theme.text2) }
        let body = Text(verbatim: m.text).foregroundStyle(tone)
        switch m.from {
        case "user":
            return Text("\(Text("You: ").foregroundStyle(tone))\(body)")
        case "thread" where !m.threadTitle.isEmpty:
            let lead = asks ? "\(m.threadTitle) asks: " : "\(m.threadTitle): "
            return Text("\(Text(verbatim: lead).fontWeight(.medium).foregroundStyle(Theme.text))\(body)")
        default:
            return body
        }
    }
}

/// Projects while the list loads: a 60 circle and three bars in the same 88 pt row.
struct ProjectRowSkeleton: View {
    let i: Int

    var body: some View {
        HStack(spacing: 14) {
            Circle().fill(Theme.bg2).frame(width: 60, height: 60)
            VStack(alignment: .leading, spacing: 8) {
                SkeletonBar(size: .custom(16), width: [120, 150, 104, 136, 92, 128][i % 6])
                SkeletonBar(size: .custom(13), width: 250)
                SkeletonBar(size: .custom(13), width: [150, 190, 170, 210, 140, 180][i % 6])
            }
            Spacer(minLength: 0)
        }
        .padding(.horizontal, Theme.S.edge)
        .frame(height: 88)
    }
}

/// Project Settings › Mascot (design system 31): the twelve busts at 72 with their names in four
/// columns, then the three circle fills.
struct MascotPicker: View {
    @Binding var look: String
    @Binding var tone: String

    var body: some View {
        VStack(spacing: 16) {
            LazyVGrid(columns: Array(repeating: GridItem(.flexible(), spacing: 8), count: 4), spacing: 14) {
                ForEach(ProjectLook.avatarLooks, id: \.key) { l in
                    Button {
                        look = l.key
                    } label: {
                        VStack(spacing: 6) {
                            MochiBust(look: l.key, tone: tone, size: 72)
                                .overlay(Circle().stroke(Theme.text, lineWidth: look == l.key ? 2.5 : 0).padding(-4))
                            Text(l.name).font(.scaled(size: 13)).foregroundStyle(look == l.key ? Theme.text : Theme.text2).lineLimit(1)
                        }
                    }
                    .buttonStyle(.plain)
                    .accessibilityLabel(l.name)
                    .accessibilityAddTraits(look == l.key ? .isSelected : [])
                    .accessibilityIdentifier("mascot-\(l.key)")
                }
            }
            HStack(spacing: 18) {
                ForEach(["1", "2", "3"], id: \.self) { t in
                    Button {
                        tone = t
                    } label: {
                        MochiBust(look: look, tone: t, size: 44)
                            .overlay(Circle().stroke(Theme.text, lineWidth: tone == t ? 2.5 : 0).padding(-4))
                    }
                    .buttonStyle(.plain)
                    .accessibilityLabel("Fill \(t)")
                    .accessibilityAddTraits(tone == t ? .isSelected : [])
                    .accessibilityIdentifier("mascot-fill-\(t)")
                }
            }
        }
        .padding(.vertical, 16)
        .padding(.horizontal, 8)
    }
}

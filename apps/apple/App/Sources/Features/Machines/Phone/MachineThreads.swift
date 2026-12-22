#if os(iOS)
    import ClientKit
    import CoreFFI
    import DesignSystem
    import SwiftUI

    /// A machine's threads on its page: the step each one is on while it works, else the last threads with their age.
    struct MachineThreads: View {
        @Environment(Nav.self) private var nav
        let threads: [ThreadVm]
        let working: Bool

        var body: some View {
            if !threads.isEmpty {
                VStack(spacing: 0) {
                    ForEach(Array(threads.enumerated()), id: \.element.id) { i, t in
                        if i > 0 { Rectangle().fill(Theme.sep).frame(height: 0.5).padding(.leading, 18) }
                        row(t)
                    }
                }
                .background(RoundedRectangle(cornerRadius: 22, style: .continuous).fill(Theme.card))
                .clipShape(RoundedRectangle(cornerRadius: 22, style: .continuous))
                .region("machine-threads-list")
            }
        }

        private func row(_ t: ThreadVm) -> some View {
            Button {
                nav.open(.thread(t.id))
            } label: {
                HStack(alignment: .center, spacing: 14) {
                    VStack(alignment: .leading, spacing: 1) {
                        Text(t.title).font(.scaled(size: 17, weight: .semibold)).foregroundStyle(Theme.text).lineLimit(1)
                        Text(sub(t)).font(.scaled(size: 15, weight: .medium)).foregroundStyle(Theme.text2).lineLimit(1)
                    }
                    Spacer(minLength: 8)
                    if !working {
                        Text(Fmt.age(t.updatedMs))
                            .font(.scaled(size: 15, weight: .medium)).monospacedDigit().foregroundStyle(Theme.text2)
                    }
                }
                .padding(.vertical, 13)
                .padding(.horizontal, 18)
                .frame(maxWidth: .infinity, alignment: .leading)
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityIdentifier("machine-thread")
        }

        private func sub(_ t: ThreadVm) -> String {
            if working { return t.latest.isEmpty ? "Working" : t.latest }
            return t.stateLine
        }
    }

    /// CPU, memory and free disk as three numbers.
    struct MachineLoadRow: View {
        let load: Protocol_V1_MachineLoad?

        var body: some View {
            HStack(alignment: .top, spacing: 18) {
                number("CPU", LoadWords.percent(load?.cpu ?? -1), "%", id: "machine-cpu")
                number("Memory", LoadWords.percent(load?.memory ?? -1), "%", id: "machine-memory")
                number("Free", load.flatMap { LoadWords.freeGB($0.diskFreeBytes) }, " GB", id: "machine-free")
            }
            .padding(.horizontal, 18)
            .padding(.vertical, 16)
            .frame(maxWidth: .infinity, alignment: .leading)
            .background(RoundedRectangle(cornerRadius: 22, style: .continuous).fill(Theme.card))
            .region("machine-load")
        }

        private func number(_ label: String, _ value: String?, _ unit: String, id: String) -> some View {
            VStack(alignment: .leading, spacing: 0) {
                HStack(alignment: .firstTextBaseline, spacing: 1) {
                    Text(value ?? "\u{2013}").font(.scaled(size: 24, weight: .bold, design: .rounded)).monospacedDigit()
                    if value != nil { Text(unit).font(.scaled(size: 15, weight: .bold, design: .rounded)) }
                }
                .foregroundStyle(Theme.text)
                .lineLimit(1)
                .minimumScaleFactor(0.7)
                Text(label).font(.scaled(size: 15, weight: .medium)).foregroundStyle(Theme.text2).lineLimit(1)
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .accessibilityElement(children: .ignore)
            .accessibilityLabel("\(label) \(value.map { $0 + unit } ?? "unknown")")
            .accessibilityIdentifier(id)
        }
    }

    /// The agents installed on a machine, two across.
    struct MachineAgents: View {
        @Environment(Nav.self) private var nav
        let harnesses: [String]

        var body: some View {
            if !harnesses.isEmpty {
                LazyVGrid(columns: [GridItem(.flexible(), spacing: 12), GridItem(.flexible())], spacing: 12) {
                    ForEach(harnesses, id: \.self) { h in
                        Button {
                            nav.open(.harness(h))
                        } label: {
                            HStack(spacing: 11) {
                                AgentLogo(harness: h, size: 21).foregroundStyle(Theme.text)
                                Text(Fmt.harness(h)).font(.scaled(size: 17, weight: .semibold)).foregroundStyle(Theme.text).lineLimit(1).minimumScaleFactor(0.8)
                                Spacer(minLength: 0)
                            }
                            .padding(.horizontal, 18)
                            .frame(maxWidth: .infinity, minHeight: 60, alignment: .leading)
                            .background(RoundedRectangle(cornerRadius: 22, style: .continuous).fill(Theme.card))
                            .contentShape(Rectangle())
                        }
                        .buttonStyle(.plain)
                        .accessibilityIdentifier("machine-agent")
                    }
                }
                .region("machine-agents")
            }
        }
    }
#endif

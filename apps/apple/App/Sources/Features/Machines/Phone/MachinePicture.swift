#if os(iOS)
    import ClientKit
    import CoreFFI
    import DesignSystem
    import SwiftUI

    /// A machine's whole desktop as last seen, 16:10: your own screen or the desk an agent last used, whichever is newer;
    /// else Mochi. A capsule says Live or how long ago. Offline it goes gray and faded.
    struct MachinePicture: View {
        @Environment(AppModel.self) private var model
        @Environment(Client.self) private var client
        let machine: MachineVm
        let working: Int
        var big = false

        var body: some View {
            let store = ScreenPictureStore.shared
            let person = store.picture(machine.id)
            let agent = PhoneMachines.agentThread(model, client, machine: machine.id)
            let cover = agent.flatMap { Covers.shared.images[$0.id] }
            let agentMs = agent.map { Covers.shared.takenMs[$0.id] ?? $0.updatedMs }
            let source = PictureRules.newest(person: person?.takenMs, agent: cover == nil ? nil : agentMs)
            let facts = PhoneMachines.facts(client, machine.id)
            let radius: CGFloat = big ? 26 : 18
            ZStack(alignment: .bottomLeading) {
                Theme.bg3
                switch source {
                case .person:
                    if let person { fill(person.image) }
                case .agent:
                    if let cover { fill(cover) }
                case nil:
                    art
                }
                TimelineView(.periodic(from: .now, by: 15)) { ctx in
                    if let tag = tag(source, person: person?.takenMs, agent: agentMs, at: ctx.date) {
                        PictureTag(text: tag, live: tag == "Live", big: big).padding(big ? 12 : 7)
                    }
                }
            }
            .aspectRatio(16 / 10, contentMode: .fit)
            .clipShape(RoundedRectangle(cornerRadius: radius, style: .continuous))
            .saturation(machine.online ? 1 : 0)
            .opacity(machine.online ? 1 : 0.45)
            .task(id: facts) { MachineSnapshots.reconcile(machine.id, client: client) }
            .task(id: facts?.state == "on" ? machine.id : "") {
                guard facts?.state == "on" else { return }
                await MachineSnapshots.keep(machine.id, client: client)
            }
            .task(id: agent?.id ?? "") {
                guard let t = agent?.id else { return }
                while !Task.isCancelled {
                    await Covers.shared.load(t, base: client.base)
                    try? await Task.sleep(for: .seconds(30))
                }
            }
        }

        private func fill(_ image: PlatformImage) -> some View {
            Color.clear.overlay { Image(platform: image).resizable().scaledToFill() }
                .clipped()
                .allowsHitTesting(false)
                .accessibilityHidden(true)
        }

        private var art: some View {
            GeometryReader { g in
                Mochi(state: mood, size: g.size.height * 0.89)
                    .frame(width: g.size.width, height: g.size.height, alignment: .bottom)
            }
        }

        private var mood: MochiState {
            switch PictureRules.mochi(online: machine.online, working: working) {
            case "offline": .offline
            case "working": .working
            default: .idle
            }
        }

        private func tag(_ source: PictureSource?, person: Int64?, agent: Int64?, at date: Date) -> String? {
            guard let source else { return nil }
            let now = Int64(date.timeIntervalSince1970 * 1000)
            return PictureRules.tag(takenMs: (source == .person ? person : agent) ?? 0, now: now, online: machine.online)
        }
    }

    /// The small dark capsule at a picture's lower left.
    struct PictureTag: View {
        let text: String
        var live = false
        var big = false

        var body: some View {
            HStack(spacing: 5) {
                if live { Circle().fill(Theme.onPicture).frame(width: 6, height: 6) }
                Text(text).font(.scaled(size: big ? 15 : 13, weight: .semibold)).lineLimit(1)
            }
            .foregroundStyle(Theme.onPicture)
            .padding(.horizontal, big ? 12 : 9)
            .frame(minHeight: big ? 28 : 23)
            .background(Capsule().fill(Theme.alwaysBg.opacity(0.78)))
            .accessibilityLabel(text)
            .accessibilityIdentifier("picture-tag")
        }
    }
#endif

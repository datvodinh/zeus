import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import Mochi
import SwiftUI

struct MachinePicture: View {
    private enum Source: Hashable { case none, run(String), still, desktop(String) }

    @Environment(Client.self) private var client
    let m: MachineVm
    var threads: [ThreadVm] = []
    var radius: CGFloat?
    var open: (() -> Void)?
    @State private var image: PlatformImage?

    var body: some View {
        let source = source
        let facts = client.info(m.id)?.snapshots
        ZStack {
            if let open, source != .none, image != nil {
                Button(action: open) { drawn(source).contentShape(.rect) }.buttonStyle(.press).accessibilityLabel("Open Screen").accessibilityIdentifier("machine-live")
            } else {
                drawn(source)
            }
        }
        .task(id: source) { await watch(source) }
        .task(id: facts) { if source == .still { Snapshots.keep(client.lastDesktopFrame(Snapshots.stream(m.id))?.jpeg, of: m.id, facts) } }
    }

    private func drawn(_ source: Source) -> some View {
        Color.clear
            .aspectRatio(16 / 10, contentMode: .fit)
            .overlay {
                if source != .none, let image {
                    Image(platform: image).resizable().scaledToFill().allowsHitTesting(false).accessibilityHidden(true).transition(.opacity)
                } else {
                    MachineSeat(m: m)
                }
            }
            .card(radius ?? Kit.now.radius.inner)
            .animation(.fade, value: image == nil)
    }

    private var source: Source {
        guard m.online else { return .none }
        if let live = threads.lazy.compactMap({ client.thread($0.id).screen }).first(where: \.live) { return .run(live.run) }
        if client.info(m.id)?.snapshots?.state == "on" { return .still }
        if m.hostOn, let real = client.fleet().desktops.real(on: m.id), real.state == "ready" { return .desktop(real.id) }
        return .none
    }

    private func watch(_ source: Source) async {
        switch source {
        case .none: image = nil
        case .run(let run):
            show(client.lastFrame(run)?.jpeg, first: true)
            for await frame in client.screenFrames(run) { show(frame.jpeg) }
        case .still:
            let stream = Snapshots.stream(m.id)
            show(client.lastDesktopFrame(stream)?.jpeg, first: true)
            if image == nil { image = Snapshots.kept(m.id) }
            for await frame in client.desktopFrames(stream, thumb: true) {
                show(frame.jpeg)
                Snapshots.keep(frame.jpeg, of: m.id, client.info(m.id)?.snapshots)
            }
        case .desktop(let id):
            show(client.lastDesktopFrame(id)?.jpeg, first: true)
            for await frame in client.desktopFrames(id, thumb: true) { show(frame.jpeg) }
        }
    }

    private func show(_ jpeg: Data?, first: Bool = false) {
        let next = jpeg.flatMap { PlatformImage(data: $0) }
        if next != nil || first { image = next }
    }
}

struct MachineSeat: View {
    let m: MachineVm

    var body: some View {
        GeometryReader { box in
            Face(mood: mood, size: box.size.height * 0.88, seat: .large)
                .opacity(mood == .offline ? 0.85 : 1)
                .frame(width: box.size.width, height: box.size.height)
        }
        .accessibilityHidden(true)
    }

    private var mood: Mood? { m.status == "pending" ? .ask : m.online ? nil : .offline }
}

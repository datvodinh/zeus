import QuartzCore
import SwiftUI

struct Act: Equatable, Sendable {
    var shot: Shot
    var moves: Bool
    var calm: Bool
    var follows: Bool

    func dresses(like other: Self) -> Bool { shot.look.hat == other.shot.look.hat && shot.look.item == other.shot.look.item }

    func sized(like other: Self) -> Bool {
        var same = self
        same.shot.paper.pixels = other.shot.paper.pixels
        return same == other && shot.paper.pixels != other.shot.paper.pixels
    }
}

@MainActor
final class Stage {
    let plate = CALayer()
    var frame = CGRect.zero
    private let layers = Part.allCases.map { _ in CALayer() }
    private var act: Act?
    private var take: Take?
    private var drawn = 0
    private var making: Task<Void, Never>?

    init() {
        plate.anchorPoint = .zero
        for layer in layers {
            layer.anchorPoint = .zero
            layer.bounds = CGRect(x: 0, y: 0, width: 1, height: 1)
            layer.opacity = 0
            plate.addSublayer(layer)
        }
    }

    func show(_ next: Act) {
        guard next != act else { return }
        let was = act
        act = next
        if next.follows, was == nil { Pointer.shared.join(self) }
        let still = next.calm || !next.moves && (was.map { !$0.moves && $0.dresses(like: next) } ?? true)
        if still { take = nil }
        let grows = was.map { $0.sized(like: next) } ?? false
        if grows, drawn > 0 {
            let scale = Double(next.shot.paper.pixels) / Double(drawn)
            quietly { plate.setAffineTransform(CGAffineTransform(scaleX: scale, y: scale)) }
        }
        play(next, still: still, later: grows)
    }

    func again() {
        guard let take, !take.rests, layers.allSatisfy({ ($0.animationKeys() ?? []).isEmpty }) else { return }
        quietly { put(take) }
    }

    func look(at point: CGPoint) {
        guard let act, act.follows, !act.calm, act.shot.look.mood == .ready, making == nil, frame.width > 0 else { return }
        if let take, take.follows, CACurrentMediaTime() - take.begin < 0.03 { return }
        let x = (point.x - frame.midX) / frame.width
        let z = (frame.midY - point.y) / frame.height
        let far = max(0.001, hypot(x, z))
        let k = min(1, far * 1.7)
        play(act, still: false, toward: (x / far * k * 0.55, z / far * k * 0.5))
    }

    private func play(_ act: Act, still: Bool, later: Bool = false, toward: (x: Double, z: Double)? = nil) {
        making?.cancel()
        making = nil
        let after = take
        let stands = after == nil ? Still.sprites(act.shot) : []
        let kept = !later && stands.allSatisfy { $0.map { Pictures.shared.kept($0.art) != nil } ?? true }
        if after == nil, kept { stand(Still.stills(stands, act.shot.paper), act.shot) }
        if still, kept { return }
        making = Task { [weak self] in
            if later { try? await Task.sleep(for: .milliseconds(150)) }
            if after == nil, !kept, !Task.isCancelled {
                let stills = await Task.detached(priority: .userInitiated) { Still.stills(stands, act.shot.paper) }.value
                guard !Task.isCancelled, let self else { return }
                stand(stills, act.shot)
            }
            let made = still || Task.isCancelled ? nil : await Take.make(act, after: after, toward: toward)
            guard !Task.isCancelled, let self else { return }
            making = nil
            guard let made else { return }
            take = made
            quietly {
                sizes(to: made.shot)
                put(made)
            }
        }
    }

    private func sizes(to shot: Shot) {
        drawn = shot.paper.pixels
        plate.setAffineTransform(.identity)
    }

    private func stand(_ stills: [Still?], _ shot: Shot) {
        quietly {
            sizes(to: shot)
            for (layer, still) in zip(layers, stills) {
                layer.removeAllAnimations()
                pose(layer, still)
            }
        }
    }

    private func put(_ take: Take) {
        for (i, layer) in layers.enumerated() {
            layer.removeAllAnimations()
            pose(layer, take.film.last[i])
            for strip in take.loop?.film.strips[i] ?? [] { run(strip, on: layer, from: take.joins, forever: true) }
            if i == Part.hat.rawValue, let spin = take.loop?.spin { run(spin, on: layer, from: take.spinsFrom, forever: true) }
            for strip in take.film.strips[i] { run(strip, on: layer, from: take.begin, forever: false) }
        }
    }

    private func pose(_ layer: CALayer, _ still: Still?) {
        layer.opacity = still?.strength ?? 0
        layer.contents = still?.image
        if let still { layer.transform = still.at }
    }

    private func run(_ strip: CAKeyframeAnimation, on layer: CALayer, from: Double, forever: Bool) {
        guard let strip = strip.copy() as? CAKeyframeAnimation else { return }
        strip.beginTime = layer.convertTime(from, from: nil)
        strip.repeatCount = forever ? .infinity : 0
        strip.isRemovedOnCompletion = !forever
        layer.add(strip, forKey: "\(forever ? "loop" : "once")-\(strip.keyPath ?? "")")
    }

    private func quietly(_ change: () -> Void) {
        CATransaction.begin()
        CATransaction.setDisableActions(true)
        change()
        CATransaction.commit()
    }
}

#if os(macOS)
    struct StageView: NSViewRepresentable {
        final class Host: NSView {
            let stage = Stage()

            override init(frame: CGRect) {
                super.init(frame: frame)
                wantsLayer = true
                layer?.addSublayer(stage.plate)
            }

            @available(*, unavailable) required init?(coder: NSCoder) { nil }

            override func hitTest(_ point: NSPoint) -> NSView? { nil }

            override func viewDidMoveToWindow() {
                super.viewDidMoveToWindow()
                if window != nil { stage.again() }
            }
        }

        let act: Act
        let frame: CGRect

        func makeNSView(context: Context) -> Host { Host(frame: .zero) }

        func updateNSView(_ view: Host, context: Context) {
            view.stage.frame = frame
            view.stage.show(act)
        }
    }
#else
    struct StageView: UIViewRepresentable {
        final class Host: UIView {
            let stage = Stage()

            override init(frame: CGRect) {
                super.init(frame: frame)
                isUserInteractionEnabled = false
                layer.addSublayer(stage.plate)
            }

            @available(*, unavailable) required init?(coder: NSCoder) { nil }

            override func didMoveToWindow() {
                super.didMoveToWindow()
                if window != nil { stage.again() }
            }
        }

        let act: Act
        let frame: CGRect

        func makeUIView(context: Context) -> Host { Host(frame: .zero) }

        func updateUIView(_ view: Host, context: Context) {
            view.stage.frame = frame
            view.stage.show(act)
        }
    }
#endif

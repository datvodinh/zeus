import CoreGraphics
import SwiftUI

struct Dress {
    var body: CGImage?
    var asleep: CGImage?
    var hat: CGImage?
    var item: CGImage?
    var leaving: CGImage?
}

struct Painter {
    let head: Head
    let dress: Dress
    let dark: Bool
    let pixels: Int
    let dots: Double

    private static let middle = 224.0
    private static let eyeWide = 128.0
    private static let eyeTall = 134.0
    private static let cell = 0.036

    private var k: Double { Double(pixels) / Places.view.size }
    private var faded: Double { 1 - 0.35 * head.dim }

    func paint(_ context: GraphicsContext) {
        guard let glass = dress.body else { return }
        var sheet = context
        sheet.scaleBy(x: 1 / dots, y: 1 / dots)
        let page = CGAffineTransform(a: k, b: 0, c: 0, d: k, tx: -(Places.view.x + head.aside) * k, ty: -Places.view.y * k)
        let tall = 1 + head.body.sy.value
        let wide = 1 - head.body.sy.value * 0.55
        pool(sheet, page, wide)
        let stands = CGAffineTransform(a: 1, b: 0, c: -head.body.lean.value, d: 1, tx: 0, ty: 0)
            .concatenating(
                page.translatedBy(x: Self.middle, y: Places.floor - head.lift * 116).rotated(by: head.body.roll.value * (1 - head.flat))
            )
            .scaledBy(x: wide, y: tall)
            .translatedBy(x: -Self.middle, y: -Places.floor)
        body(sheet, stands, glass)
        eyes(sheet, stands)
        let fit = Places.worn[head.look.hat]
        if let hat = dress.hat {
            if let fit { wear(sheet, stands, hat, fit) } else { top(sheet, page, hat, tall) }
        }
        if let going = head.leaving, let image = dress.leaving {
            hold(sheet, page, Held(name: going.item, image: image, grown: going.grown, y: going.y, roll: going.roll))
        }
        if let item = dress.item {
            hold(sheet, page, Held(name: head.look.item, image: item, grown: head.tool.grown.value, y: head.tool.y, roll: head.tool.roll))
        }
    }

    private func draw(_ context: GraphicsContext, _ at: CGAffineTransform, _ image: CGImage, _ box: CGRect, _ strength: Double) {
        var sheet = context
        sheet.concatenate(at)
        sheet.opacity = max(0, min(1, strength))
        sheet.draw(Image(decorative: image, scale: 1).interpolation(.high), in: box)
    }

    private func shade(_ context: GraphicsContext, _ at: CGAffineTransform, _ reach: Double, _ tint: Tint, _ stops: [(Double, Double)]) {
        var sheet = context
        sheet.concatenate(at)
        let color = Color(red: tint.red, green: tint.green, blue: tint.blue)
        sheet.fill(
            Path(CGRect(x: -reach, y: -reach, width: reach * 2, height: reach * 2)),
            with: .radialGradient(
                Gradient(stops: stops.map { Gradient.Stop(color: color.opacity($0.1), location: $0.0) }),
                center: .zero, startRadius: 0, endRadius: reach))
    }

    private func pool(_ context: GraphicsContext, _ page: CGAffineTransform, _ wide: Double) {
        let high = 1 - min(0.55, head.lift * 1.5)
        let reach = mix(104, 138, head.flat) * wide * (0.72 + 0.28 * high)
        guard let pair = Places.pools[head.look.color] ?? Places.pools["clear"] else { return }
        let strong = (dark ? 0.3 : 0.34) * high * (1 - 0.5 * head.dim)
        shade(
            context, page.translatedBy(x: Self.middle, y: Places.floor + 1).scaledBy(x: 1, y: 0.085), reach, dark ? pair.dark : pair.light,
            [(0, strong), (0.62, strong * 0.55), (1, 0)])
    }

    private func body(_ context: GraphicsContext, _ stands: CGAffineTransform, _ glass: CGImage) {
        let flat = head.flat
        let box = CGRect(x: Places.body.x, y: Places.body.y, width: Places.body.size, height: Places.body.size)
        func around(_ x: Double, _ y: Double, lift: Double = 0) -> CGAffineTransform {
            stands.translatedBy(x: Self.middle, y: Places.floor).scaledBy(x: x, y: y).translatedBy(x: -Self.middle, y: -Places.floor - lift)
        }
        if flat < 1 { draw(context, around(1 + 0.28 * flat, 1 - 0.42 * flat), glass, box, (1 - 0.5 * head.dim) * pow(1 - flat, 0.6)) }
        if flat > 0, let asleep = dress.asleep {
            draw(context, around(1 - 0.2 * (1 - flat), 1 + 0.6 * (1 - flat), lift: 6.4), asleep, box, pow(flat, 0.6))
        }
    }

    private func eyes(_ context: GraphicsContext, _ stands: CGAffineTransform) {
        let close = clamp((170 - Double(pixels) / dots) / 66, 0, 1)
        let gap = 0.94 * mix(1, 1.06, close) * mix(1.02, 1.1, close)
        let smaller = (head.look.hat == "glasses" ? 0.86 : 1) * mix(1, 1.24, close)
        let ink = dark ? Places.ink.dark : Places.ink.light
        for (i, eye) in head.pose.eyes.enumerated() {
            let right = i == 1
            let size = (eye.plain == nil ? 0.76 : mix(0.76, 1, 0.3)) * smaller
            let side = max(dots, whole(Self.cell * Self.eyeTall * size * k))
            let cell = side / k
            let cells = Cells(eye.outline, open: right ? head.open.1 : head.open.0, cell: cell / (Self.eyeTall * size))
            let looks = eye.looks ? 1.0 : 0
            let x = whole((eye.x - (right ? 1 : -1) * Eye.spread + 0.13 * eye.gaze.x * looks) * Self.eyeWide / cell)
            let y = whole((eye.z - 1.02 + 0.09 * eye.gaze.z * looks) * 125 / cell)
            let out = Eye.spread * Self.eyeWide * gap / cell
            let start = right ? max(1, whole(out + cells.left)) : -max(1, whole(out - cells.right)) - Double(cells.wide)
            let place = CGPoint(x: Self.middle + start * cell + head.body.lean.value * 30, y: 303 + (eye.plain == .shut ? 0 : 5))
            var at = stands.translatedBy(x: place.x, y: place.y)
            if abs(at.b) < 0.004, abs(at.c) < 0.004 { at = CGAffineTransform(a: k, b: 0, c: 0, d: k, tx: whole(at.tx), ty: whole(at.ty)) }
            var path = Path()
            for run in cells.runs {
                path.addRect(CGRect(x: (Double(run.x) + x) * cell, y: (Double(run.y) - y) * cell, width: Double(run.wide) * cell, height: cell))
            }
            var sheet = context
            sheet.concatenate(at)
            sheet.opacity = faded
            sheet.fill(path, with: .color(Color(red: ink.red, green: ink.green, blue: ink.blue)))
        }
    }

    private static let sheetBox = CGRect(x: 0, y: 0, width: 448, height: 448)

    private func wear(_ context: GraphicsContext, _ stands: CGAffineTransform, _ image: CGImage, _ fit: Fit) {
        let on = head.hat.on.value
        func now(_ pair: (awake: Double, flat: Double)) -> Double { pair.awake + pair.flat * head.flat }
        let at = stands.translatedBy(x: Self.middle, y: fit.at + now(fit.dy) - 46 * (1 - on))
            .scaledBy(x: now(fit.wide), y: now(fit.high))
            .translatedBy(x: -Self.middle, y: -fit.at)
        draw(context, at, image, Self.sheetBox, faded * clamp(on * 1.6, 0, 1))
    }

    private func top(_ context: GraphicsContext, _ page: CGAffineTransform, _ image: CGImage, _ tall: Double) {
        let hat = head.hat
        let flat = head.flat
        let on = hat.on.value
        let high = mix(222.6 * tall, 117, flat)
        let tilt = head.body.roll.value * (1 - flat)
        let hovers = head.look.hat == "halo" ? 3 * sin(head.t * 2.1) : 0
        let drops = clamp((hat.y.value - head.lift - head.body.sy.value * 0.8) * 70, -3, 16)
        let x = Self.middle + high * (sin(tilt) + head.body.lean.value) + (head.look.hat == "flower" ? 26 * flat : 0)
        let y = Places.floor - 52 * (1 - on) - head.lift * 116 - high * cos(tilt) - drops + hovers
        let at = page.translatedBy(x: x, y: y).rotated(by: hat.roll + head.body.lean.value * 0.6).translatedBy(x: -Self.middle, y: -195)
        draw(context, at, image, Self.sheetBox, faded * clamp(on * 1.6, 0, 1))
    }

    private struct Held {
        let name: String
        let image: CGImage
        let grown: Double
        let y: Double
        let roll: Double
    }

    private func hold(_ context: GraphicsContext, _ page: CGAffineTransform, _ it: Held) {
        guard let spot = Places.spots[it.name], it.grown >= 0.01 else { return }
        let size = 176 * spot.scale * it.grown
        let x = spot.x + (spot.x > 300 ? 16 : 146) * head.flat
        let rise = spot.floats ? it.y + (it.name == "balloon" ? 34 : 48) * head.flat : 0
        let strength = faded * min(1, it.grown * 1.5)
        if !spot.floats {
            let under = dark ? Places.shades.dark : Places.shades.light
            shade(
                context, page.translatedBy(x: x, y: spot.y - 3).scaledBy(x: 1, y: 0.12), size * 0.44, under.tint,
                [(0, under.strength.0 * strength), (0.6, under.strength.1 * strength), (1, 0)])
        }
        var at = page.translatedBy(x: x, y: spot.y + rise)
        if spot.floats { at = at.rotated(by: it.roll) }
        draw(context, at, it.image, CGRect(x: -spot.hold.x * size, y: -spot.hold.y * size, width: size, height: size), strength)
    }
}
